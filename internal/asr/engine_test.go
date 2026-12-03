package asr

import (
	"os"
	"strings"
	"testing"
	"time"
)

// TestMain makes the test binary the speech child when the Engine starts it as `<exe> asr <libDir>`. With
// OMNI_ASR_TEST_CRASH set, the child dies at once, as a crash in a graphics driver would kill it.
func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == Command {
		if os.Getenv("OMNI_ASR_TEST_CRASH") != "" {
			os.Stderr.WriteString("driver exploded\n")
			os.Exit(3)
		}
		if err := Serve(os.Stdin, os.Stdout, os.Args[2]); err != nil {
			os.Stderr.WriteString(err.Error())
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestACrashedChildIsReportedWithItsLastWordsAndStartedAgainNextTime(t *testing.T) {
	t.Setenv("OMNI_ASR_TEST_CRASH", "1")
	e := &Engine{Exe: os.Args[0], LibDir: func() string { return t.TempDir() }}
	defer e.Stop()
	for range 2 { // the second call must start a new child, not reuse the dead one
		err := e.Load("model.gguf", Auto)
		if err == nil || !strings.Contains(err.Error(), "driver exploded") {
			t.Fatalf("got %v, want the child's crash with its output", err)
		}
	}
}

func TestAModelThatCannotLoadIsAnErrorAndTheChildStaysUsable(t *testing.T) {
	e := &Engine{Exe: os.Args[0], LibDir: func() string { return t.TempDir() }}
	defer e.Stop()
	if err := e.Load("missing.gguf", CPU); err == nil {
		t.Fatal("want an error for a library and model that are not there")
	}
	if e.c == nil {
		t.Fatal("a failed load must not end the child")
	}
	if e.Device() != "" {
		t.Errorf("device %q after a failed load, want none", e.Device())
	}
}

func TestAnIdleEngineStopsItsChild(t *testing.T) {
	e := &Engine{Exe: os.Args[0], LibDir: func() string { return t.TempDir() }, Idle: func() time.Duration { return 50 * time.Millisecond }}
	e.Load("missing.gguf", CPU)
	time.Sleep(300 * time.Millisecond)
	e.mu.Lock()
	alive := e.c != nil
	e.mu.Unlock()
	if alive {
		t.Fatal("the child is still running after the idle time")
	}
}

// The real library through the child: a load on the default device, then a transcription of silence.
func TestTheRealModelTranscribesThroughTheChild(t *testing.T) {
	dir, path := os.Getenv("OMNI_TRANSCRIBE_LIB"), os.Getenv("OMNI_ASR_MODEL")
	if dir == "" || path == "" {
		t.Skip("set OMNI_TRANSCRIBE_LIB and OMNI_ASR_MODEL to run against the real library")
	}
	e := &Engine{Exe: os.Args[0], LibDir: func() string { return dir }, Logf: t.Logf}
	defer e.Stop()
	text, err := e.Transcribe(path, Auto, make([]float32, 2*SampleRate))
	if err != nil || text != "" {
		t.Fatalf("got %q, %v; want no text", text, err)
	}
	if e.Device() == "" {
		t.Error("no device reported for the loaded model")
	}
}

// An idle timer that fires while a call holds the engine waits for it, and by then the call has armed a new one: the old
// timer must not end the child that was just used.
func TestAnIdleTimerThatFiredDuringACallDoesNotStopTheChildAfterIt(t *testing.T) {
	idle := 30 * time.Millisecond
	e := &Engine{Exe: os.Args[0], LibDir: func() string { return t.TempDir() }, Idle: func() time.Duration { return idle }}
	defer e.Stop()
	e.Load("missing.gguf", CPU)
	e.mu.Lock() // a transcription under way
	time.Sleep(100 * time.Millisecond)
	idle = time.Hour
	e.armIdle() // what the call does as it ends
	e.mu.Unlock()
	time.Sleep(100 * time.Millisecond)
	e.mu.Lock()
	alive := e.c != nil
	e.mu.Unlock()
	if !alive {
		t.Fatal("the timer that fired during the call stopped the child right after it")
	}
}
