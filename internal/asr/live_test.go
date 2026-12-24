package asr

import (
	"os"
	"slices"
	"testing"
	"time"
)

func TestPiecesBecomeWordsWithTheirTimes(t *testing.T) {
	ms := func(n int) time.Duration { return time.Duration(n) * time.Millisecond }
	got := words([]piece{{" Thu", ms(0), ms(80)}, {"rs", ms(80), ms(160)}, {"day", ms(160), ms(240)}, {",", ms(240), ms(240)}, {" and", ms(400), ms(480)}, {"▁so", ms(560), ms(640)}})
	want := []Word{{"Thursday,", ms(0), ms(240)}, {"and", ms(400), ms(480)}, {"so", ms(560), ms(640)}}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if words(nil) != nil {
		t.Error("no pieces are no words")
	}
}

func TestFeedingAnEngineThatIsNotRunningIsAnErrorNotACrash(t *testing.T) {
	if _, err := (&Engine{}).FeedLive(make([]float32, LiveSamples)); err == nil {
		t.Fatal("want an error")
	}
}

// The real library through the child: silence is heard live as no words, and a whole recording may interrupt it.
func TestTheRealModelTranscribesLiveThroughTheChild(t *testing.T) {
	dir, path := os.Getenv("OMNI_TRANSCRIBE_LIB"), os.Getenv("OMNI_ASR_MODEL")
	if dir == "" || path == "" {
		t.Skip("set OMNI_TRANSCRIBE_LIB and OMNI_ASR_MODEL to run against the real library")
	}
	e := &Engine{Exe: os.Args[0], LibDir: func() string { return dir }, Logf: t.Logf}
	defer e.Stop()
	if err := e.StartLive(path, Auto); err == ErrNoLive {
		t.Skip("the model runs on the processor here")
	} else if err != nil {
		t.Fatal(err)
	}
	for range 10 {
		if got, err := e.FeedLive(make([]float32, LiveSamples)); err != nil || len(got) != 0 {
			t.Fatalf("silence: got %v, %v", got, err)
		}
	}
	if _, err := e.Transcribe(path, Auto, make([]float32, SampleRate)); err != nil {
		t.Fatalf("a whole recording during a live one: %v", err)
	}
	if _, err := e.FeedLive(make([]float32, LiveSamples)); err == nil {
		t.Error("the live transcription was ended by the whole one, so feeding it is an error")
	}
	if err := e.StartLive(path, Auto); err != nil {
		t.Errorf("live again after a whole recording: %v", err)
	}
}
