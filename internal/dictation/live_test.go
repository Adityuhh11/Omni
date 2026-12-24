package dictation

import (
	"slices"
	"sync"
	"testing"
	"time"

	"omni/internal/asr"
	"omni/internal/holdkey"
)

// tone is ms milliseconds of a square wave this loud.
func tone(ms int, amplitude float32) []float32 {
	pcm := make([]float32, asr.SampleRate*ms/1000)
	for i := range pcm {
		pcm[i] = amplitude * float32(1-2*(i%2))
	}
	return pcm
}

func TestLiveWordsAreAsLoudAsTheirOwnPartOfTheRecording(t *testing.T) {
	r := newRig(t, func([]float32) (string, error) { return "hush HEY", nil })
	var hear func([]float32)
	r.Record = func(onAudio func([]float32)) (func() ([]float32, error), error) {
		hear = onAudio
		return func() ([]float32, error) { return tone(1000, 0.1), nil }, nil
	}
	r.Live = func() *Live {
		return &Live{Start: func() error { return nil }, Feed: func([]float32) ([]asr.Word, error) {
			return []asr.Word{{Text: "hush", End: 400 * time.Millisecond}, {Text: "HEY", Start: 480 * time.Millisecond, End: 880 * time.Millisecond}}, nil
		}}
	}
	words := make(chan Status, 16)
	was := r.OnStatus
	r.OnStatus = func(st Status) {
		if len(st.Words) > 0 {
			words <- st
			return
		}
		was(st)
	}
	r.Handle(holdkey.Start)
	hear(tone(440, 0.05)) // quiet, then loud, in packets that do not line up with the steps
	hear(tone(560, 0.2))
	select {
	case st := <-words:
		if st.Phase != Listening || st.Heard != 2 || len(st.Words) != 2 || st.Words[0].Text != "hush" {
			t.Fatalf("got %+v", st)
		}
		if quiet, loud := st.Words[0].Loud, st.Words[1].Loud; quiet < 0.19 || quiet > 0.21 || loud < 0.79 || loud > 0.81 {
			t.Errorf("loudness %v and %v, want 0.2 and 0.8", quiet, loud)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no live words")
	}
	time.Sleep(300 * time.Millisecond) // past the shortest dictation
	r.Handle(holdkey.Stop)
	if st := <-r.final; st.Phase != Done || st.Text != "hush HEY" {
		t.Errorf("the whole recording's text is what is pasted, got %+v", st)
	}
}

// A word that the model finishes after the key was let go must not put the pill back to listening.
func TestNoLiveWordsAfterTheKeyIsLetGo(t *testing.T) {
	r := newRig(t, func([]float32) (string, error) { return "done", nil })
	var hear func([]float32)
	r.Record = func(onAudio func([]float32)) (func() ([]float32, error), error) {
		hear = onAudio
		return func() ([]float32, error) { return tone(1000, 0.1), nil }, nil
	}
	feeding, release, fed := make(chan struct{}), make(chan struct{}), make(chan struct{})
	r.Live = func() *Live {
		return &Live{Start: func() error { return nil }, Feed: func([]float32) ([]asr.Word, error) {
			defer close(fed)
			close(feeding)
			<-release
			return []asr.Word{{Text: "late", End: time.Second}}, nil
		}}
	}
	var mu sync.Mutex
	var late []Said
	was := r.OnStatus
	r.OnStatus = func(st Status) {
		if len(st.Words) > 0 {
			mu.Lock()
			late = slices.Clone(st.Words)
			mu.Unlock()
			return
		}
		was(st)
	}
	r.Handle(holdkey.Start)
	hear(tone(600, 0.1))
	<-feeding
	time.Sleep(300 * time.Millisecond)
	r.Handle(holdkey.Stop)
	close(release)
	<-fed
	<-r.final
	time.Sleep(20 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if late != nil {
		t.Errorf("got %v after the key was let go", late)
	}
}
