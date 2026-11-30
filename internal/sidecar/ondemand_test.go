package sidecar

import (
	"testing"
	"time"
)

type fakeRunner struct {
	up, failing bool // failing: On leaves it down, as an engine that gives up again does
	ons, offs   int  // starts, as Switch.On only starts what does not run
}

func (f *fakeRunner) On() {
	if !f.up {
		f.ons++
		f.up = !f.failing
	}
}
func (f *fakeRunner) Off() { f.up = false; f.offs++ }

func tenMinutes() time.Duration { return 10 * time.Minute }

func never() bool { return false }

func TestOnDemandFollowsTheChosenIdleTimeAndZeroKeepsTheEngine(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	run := &fakeRunner{}
	idle := time.Duration(0)
	d := NewOnDemand(run, func() bool { return true }, func() bool { return run.up }, never, func() bool { return false }, func() time.Duration { return idle })
	d.now = func() time.Time { return now }
	d.Use()
	now = now.Add(24 * time.Hour)
	d.Check()
	if !run.up {
		t.Fatal("with 0 the engine must stay up")
	}
	idle = time.Minute // changed in Settings while it runs
	d.Check()
	if run.up {
		t.Fatal("a shorter idle time chosen later must apply at the next check")
	}
}

func TestOnDemandStartsOnUseAndStopsWhenIdle(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	run := &fakeRunner{}
	active, busy := true, false
	d := NewOnDemand(run, func() bool { return active }, func() bool { return run.up }, never, func() bool { return busy }, tenMinutes)
	d.now = func() time.Time { return now }

	if !d.Use() || run.ons != 1 {
		t.Fatalf("the first use must start the engine (started %d times)", run.ons)
	}
	if d.Use() || run.ons != 1 {
		t.Fatal("a use while the engine runs must not start it again")
	}

	now = now.Add(9 * time.Minute)
	d.Check()
	if !run.up {
		t.Fatal("the engine stopped before the idle time")
	}

	now = now.Add(2 * time.Minute)
	busy = true
	d.Check()
	if !run.up {
		t.Fatal("the engine stopped while it was indexing")
	}

	busy = false
	d.Check()
	if run.up || run.offs != 1 {
		t.Fatal("the engine kept running after the idle time")
	}

	active = false
	if d.Use() || run.ons != 1 {
		t.Fatal("with on-demand off, Use must leave the engine to the launcher")
	}
}

func TestOnDemandUseKeepsTheEngineAlive(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	run := &fakeRunner{}
	d := NewOnDemand(run, func() bool { return true }, func() bool { return run.up }, never, func() bool { return false }, tenMinutes)
	d.now = func() time.Time { return now }
	d.Use()
	for range 5 { // a search every 8 minutes, for 40 minutes
		now = now.Add(8 * time.Minute)
		d.Use()
		d.Check()
	}
	if !run.up || run.offs != 0 {
		t.Fatal("the engine stopped while it was in use")
	}
}

// The idle check's Off is still ending the engine, which reads as running: a search meanwhile must still turn it on (the
// switch waits for the Off), or it waits for an engine nobody starts.
func TestOnDemandUseDuringAnOffStillTurnsTheEngineOn(t *testing.T) {
	run := &fakeRunner{}
	d := NewOnDemand(run, func() bool { return true }, func() bool { return true }, never, never, tenMinutes)
	d.Use()
	if !run.up {
		t.Fatal("the engine was left off")
	}
}

// An engine that gave up is started again by a search, but not at every keystroke.
func TestOnDemandRetriesAFailedEngineOnceAMinute(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	run := &fakeRunner{failing: true}
	failed := func() bool { return run.ons > 0 && !run.up }
	d := NewOnDemand(run, func() bool { return true }, func() bool { return run.ons > 0 }, failed, never, tenMinutes)
	d.now = func() time.Time { return now }
	d.Use() // the first start, which fails
	for _, tc := range []struct {
		after time.Duration
		ons   int
	}{{time.Second, 2}, {10 * time.Second, 2}, {time.Minute, 3}} {
		now = now.Add(tc.after)
		d.Use()
		if run.ons != tc.ons {
			t.Fatalf("after %v more: %d starts, want %d", tc.after, run.ons, tc.ons)
		}
	}
}
