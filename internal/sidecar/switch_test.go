package sidecar

import (
	"context"
	"io"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func newSwitch(t *testing.T, scripts ...script) (*Switch, *fakeEngine, *Supervisor) {
	t.Helper()
	engine := &fakeEngine{scripts: scripts}
	sup, err := New(Options{
		Dir:            filepath.Join("C:", "engine", "app"),
		Python:         filepath.Join("C:", "engine", "venv", "Scripts", "python.exe"),
		Start:          engine.start,
		Backoff:        func(int) time.Duration { return 2 * time.Millisecond },
		Poll:           5 * time.Millisecond,
		StartupTimeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	w := NewSwitch(ctx, sup)
	t.Cleanup(func() { cancel(); w.Wait() })
	return w, engine, sup
}

func waitFor(t *testing.T, sup *Supervisor, want State) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(2 * time.Millisecond) {
		if sup.Status().State == want {
			return
		}
	}
	t.Fatalf("never reached %q, now %+v", want, sup.Status())
}

func TestNothingRunsUntilTheSwitchIsTurnedOn(t *testing.T) {
	w, engine, sup := newSwitch(t, script{})
	w.Off()
	if got := sup.Status().State; got != StateOff || engine.starts() != 0 {
		t.Fatalf("state %q after %d starts, want off after none", got, engine.starts())
	}
}

func TestOnStartsTheEngineAndOffStopsItAndItCanComeBack(t *testing.T) {
	w, engine, sup := newSwitch(t, script{})
	w.On()
	w.On() // asking again changes nothing
	waitFor(t, sup, StateReady)
	w.Off()
	if sup.Status().State != StateOff || engine.killed() != 1 || engine.starts() != 1 {
		t.Fatalf("after Off: %+v, %d kills, %d starts", sup.Status(), engine.killed(), engine.starts())
	}
	w.On()
	waitFor(t, sup, StateReady)
	if engine.starts() != 2 {
		t.Fatalf("started %d times, want 2", engine.starts())
	}
}

func TestAnEngineThatGaveUpIsStartedAgainByOn(t *testing.T) {
	w, engine, sup := newSwitch(t,
		script{output: "omni_memory: bad\n", exitAfter: 5 * time.Millisecond, exitCode: 2}, script{})
	w.On()
	waitFor(t, sup, StateFailed)
	w.On()
	waitFor(t, sup, StateReady)
	if engine.starts() != 2 {
		t.Fatalf("started %d times, want 2", engine.starts())
	}
}

// slowKill holds every Kill until released, as a process tree that takes a while to end does, and counts the processes alive.
type slowKill struct {
	inner          Starter
	killing        chan struct{} // receives when a Kill begins
	release        chan struct{}
	mu             sync.Mutex
	alive, maxLive int
}

type slowProc struct {
	Process
	s *slowKill
}

func (s *slowKill) start(ctx context.Context, spec Spec, out io.Writer) (Process, error) {
	p, err := s.inner(ctx, spec, out)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.alive++
	s.maxLive = max(s.maxLive, s.alive)
	s.mu.Unlock()
	return slowProc{p, s}, nil
}

func (p slowProc) Kill() error {
	p.s.killing <- struct{}{}
	<-p.s.release
	p.s.mu.Lock()
	p.s.alive--
	p.s.mu.Unlock()
	return p.Process.Kill()
}

// On while Off is still ending the engine (the on-demand idle check against a search, an install finishing against the
// setting): the old process ends before a new one starts, and the switch ends up on.
func TestOnWhileOffIsStoppingTheEngineStartsItAfterwards(t *testing.T) {
	engine := &fakeEngine{scripts: []script{{}}}
	slow := &slowKill{inner: engine.start, killing: make(chan struct{}), release: make(chan struct{})}
	sup, err := New(Options{
		Python: "python", Start: slow.start,
		Backoff: func(int) time.Duration { return 2 * time.Millisecond }, Poll: 5 * time.Millisecond, StartupTimeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	w := NewSwitch(ctx, sup)
	t.Cleanup(func() {
		cancel()
		go func() {
			for range slow.killing {
			}
		}()
		close(slow.release)
		w.Wait()
	})
	w.On()
	waitFor(t, sup, StateReady)

	offDone := make(chan struct{})
	go func() { w.Off(); close(offDone) }()
	<-slow.killing
	onDone := make(chan struct{})
	go func() { w.On(); close(onDone) }()
	time.Sleep(50 * time.Millisecond) // time for a second run to start, if On does not wait for Off
	slow.release <- struct{}{}
	<-offDone
	<-onDone

	waitFor(t, sup, StateReady)
	slow.mu.Lock()
	defer slow.mu.Unlock()
	if slow.maxLive > 1 {
		t.Fatalf("%d engines ran at once on one port and one index", slow.maxLive)
	}
}
