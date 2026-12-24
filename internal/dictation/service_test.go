package dictation

import (
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"omni/internal/focus"
	"omni/internal/holdkey"
)

// rig is a Service with a fake microphone, model and paste, recording what happened.
type rig struct {
	*Service
	mu      sync.Mutex
	pasted  []string
	phases  []Phase
	final   chan Status
	history *History
}

func newRig(t *testing.T, transcribe func(pcm []float32) (string, error)) *rig {
	r := &rig{final: make(chan Status, 16), history: openTest(t)}
	r.Service = &Service{
		Record: func(onAudio func([]float32)) (func() ([]float32, error), error) {
			onAudio([]float32{0.1, -0.1})
			return func() ([]float32, error) { return make([]float32, 16000), nil }, nil
		},
		Warm: func() error { return nil },
		Transcribe: func(pcm []float32) (string, string, error) {
			text, err := transcribe(pcm)
			return text, "Vulkan1", err
		},
		Paste: func(text string) error {
			r.mu.Lock()
			defer r.mu.Unlock()
			r.pasted = append(r.pasted, text)
			return nil
		},
		Look:    func() (focus.Where, error) { return focus.Where{App: "whatsapp.exe"}, nil },
		History: func() *History { return r.history },
		Model:   func() string { return "parakeet-light" },
		OnStatus: func(st Status) {
			if st.Level != 0 {
				return
			}
			r.mu.Lock()
			r.phases = append(r.phases, st.Phase)
			r.mu.Unlock()
			if st.Phase == Done || st.Phase == Failed || st.Phase == Idle {
				r.final <- st
			}
		},
	}
	return r
}

// dictate holds the key for long enough to count, then lets go, and waits for the end.
func (r *rig) dictate(t *testing.T) Status {
	t.Helper()
	r.Handle(holdkey.Start)
	time.Sleep(minSpeech + 20*time.Millisecond)
	r.Handle(holdkey.Stop)
	select {
	case st := <-r.final:
		return st
	case <-time.After(5 * time.Second):
		t.Fatal("the dictation never finished")
		return Status{}
	}
}

func TestADictationIsPastedAndKeptWithWhereItWent(t *testing.T) {
	r := newRig(t, func([]float32) (string, error) { return "  Hello there.  ", nil })
	if st := r.dictate(t); st.Phase != Done || st.Text != "Hello there." {
		t.Fatalf("final status %+v", st)
	}
	if !slices.Equal(r.pasted, []string{"Hello there."}) {
		t.Errorf("pasted %q", r.pasted)
	}
	if !slices.Equal(r.phases, []Phase{Listening, Transcribing, Done}) {
		t.Errorf("phases %v", r.phases)
	}
	got, _ := r.history.Search("", 10)
	if len(got) != 1 || got[0].App != "whatsapp.exe" || got[0].Model != "parakeet-light" || got[0].Device != "Vulkan1" || got[0].Spoken != time.Second {
		t.Errorf("kept %+v", got)
	}
}

func TestACancelledOrTooShortDictationIsNeitherTranscribedNorPasted(t *testing.T) {
	r := newRig(t, func([]float32) (string, error) { t.Error("transcribed"); return "", nil })
	r.Handle(holdkey.Start)
	r.Handle(holdkey.Cancel)
	if st := <-r.final; st.Phase != Idle {
		t.Errorf("after cancel: %+v", st)
	}
	r.Handle(holdkey.Start)
	r.Handle(holdkey.Stop) // at once: shorter than minSpeech
	if st := <-r.final; st.Phase != Idle {
		t.Errorf("after a slip of the key: %+v", st)
	}
	if len(r.pasted) != 0 {
		t.Errorf("pasted %q", r.pasted)
	}
}

func TestATextThatCannotBePastedIsStillKeptAndTheMessageSaysWhere(t *testing.T) {
	r := newRig(t, func([]float32) (string, error) { return "important words", nil })
	r.Paste = func(string) error { return errors.New("the window runs as administrator") }
	st := r.dictate(t)
	if st.Phase != Failed || !strings.Contains(st.Message, "administrator") || !strings.Contains(st.Message, "history") {
		t.Errorf("final status %+v", st)
	}
	if got, _ := r.history.Search("important", 10); len(got) != 1 {
		t.Errorf("kept %d entries, want the one that was not pasted", len(got))
	}
}

func TestSilencePastesNothingAndKeepsNothing(t *testing.T) {
	r := newRig(t, func([]float32) (string, error) { return " ", nil })
	if st := r.dictate(t); st.Phase != Idle || st.Message == "" {
		t.Errorf("final status %+v", st)
	}
	if got, _ := r.history.Search("", 10); len(r.pasted) != 0 || len(got) != 0 {
		t.Errorf("pasted %q, kept %d", r.pasted, len(got))
	}
}

func TestWithHistoryOffNothingIsKept(t *testing.T) {
	r := newRig(t, func([]float32) (string, error) { return "private", nil })
	r.History = func() *History { return nil }
	if st := r.dictate(t); st.Phase != Done {
		t.Fatalf("final status %+v", st)
	}
	if got, _ := r.history.Search("", 10); len(got) != 0 {
		t.Errorf("kept %d with history off", len(got))
	}
}

func TestAMicrophoneThatWillNotStartIsReported(t *testing.T) {
	r := newRig(t, func([]float32) (string, error) { return "x", nil })
	r.Record = func(func([]float32)) (func() ([]float32, error), error) { return nil, errors.New("no microphone") }
	r.Handle(holdkey.Start)
	if st := <-r.final; st.Phase != Failed || !strings.Contains(st.Message, "microphone could not be started") {
		t.Errorf("final status %+v", st)
	}
	r.Handle(holdkey.Stop) // nothing to stop: must not hang or panic
}

func TestTwoQuickDictationsArePastedInTheOrderTheyWereSpoken(t *testing.T) {
	n := 0
	var mu sync.Mutex
	r := newRig(t, func([]float32) (string, error) {
		mu.Lock()
		n++
		mine := n
		mu.Unlock()
		if mine == 1 {
			time.Sleep(200 * time.Millisecond) // the first is slower to transcribe
		}
		return map[int]string{1: "first", 2: "second"}[mine], nil
	})
	for range 2 {
		r.Handle(holdkey.Start)
		time.Sleep(minSpeech + 20*time.Millisecond)
		r.Handle(holdkey.Stop)
	}
	for range 2 {
		<-r.final
	}
	if !slices.Equal(r.pasted, []string{"first", "second"}) {
		t.Errorf("pasted %q", r.pasted)
	}
}

// Handle runs on the loop that empties the key's events; if it waits, the hook drops events, a Stop among them, and a
// recording runs on. However far behind the model is, the end of a dictation is queued at once.
func TestTheEndOfADictationNeverWaitsForTheModel(t *testing.T) {
	release := make(chan struct{})
	r := newRig(t, func([]float32) (string, error) { <-release; return "hi", nil })
	defer close(release)
	for i := range 10 { // one in the model and more than the old queue of 8 waiting
		r.Handle(holdkey.Start)
		time.Sleep(minSpeech + 10*time.Millisecond)
		t0 := time.Now()
		r.Handle(holdkey.Stop)
		if took := time.Since(t0); took > 200*time.Millisecond {
			t.Fatalf("dictation %d: Stop waited %v for the model", i+1, took)
		}
	}
}

func TestAScriptCanChangeWhatIsPastedOrTakeItAll(t *testing.T) {
	for _, tc := range []struct {
		name    string
		out, by string
		err     error
		pasted  []string
		phase   Phase
		message string
	}{
		{"changed", "HELLO THERE.", "Shout", nil, []string{"HELLO THERE."}, Done, ""},
		{"taken", "", "Todo", nil, nil, Done, "Sent to Todo"},
		{"no script wants it", "", "", nil, []string{"Hello there."}, Done, ""},
		{"the script failed", "", "Todo", errors.New("Todo failed: no network"), []string{"Hello there."}, Failed, "Todo failed: no network. What you said was pasted as it was."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, func([]float32) (string, error) { return "Hello there.", nil })
			r.Rewrite = func(text string) (string, string, error) {
				if text != "Hello there." {
					t.Errorf("the script was given %q", text)
				}
				return tc.out, tc.by, tc.err
			}
			st := r.dictate(t)
			if st.Phase != tc.phase || st.Message != tc.message || !slices.Equal(r.pasted, tc.pasted) {
				t.Errorf("status %+v, pasted %q; want %s %q, pasted %q", st, r.pasted, tc.phase, tc.message, tc.pasted)
			}
			if kept, _ := r.history.Search("", 5); len(kept) != 1 || kept[0].Text != "Hello there." {
				t.Errorf("the history kept %+v; want what was said", kept)
			}
		})
	}
}
