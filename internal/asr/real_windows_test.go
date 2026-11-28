package asr

import (
	"os"
	"testing"
)

// The real library and a model, when OMNI_TRANSCRIBE_LIB (the folder holding transcribe.dll) and OMNI_ASR_MODEL (a GGUF)
// name them: one second of silence must come back as no text and no error, on the processor and on the default device.
func TestTheRealLibraryTranscribesSilenceToNothing(t *testing.T) {
	dir, path := os.Getenv("OMNI_TRANSCRIBE_LIB"), os.Getenv("OMNI_ASR_MODEL")
	if dir == "" || path == "" {
		t.Skip("set OMNI_TRANSCRIBE_LIB and OMNI_ASR_MODEL to run against the real library")
	}
	for _, b := range []Backend{CPU, Auto} {
		m, err := Open(dir, path, b)
		if err != nil {
			t.Fatal(err)
		}
		text, err := m.Transcribe(make([]float32, SampleRate))
		m.Close()
		if err != nil || text != "" {
			t.Errorf("backend %d on %s: got %q, %v; want no text", b, m.Backend, text, err)
		}
	}
}

func TestNoAudioIsAnErrorBeforeTheLibraryIsCalled(t *testing.T) {
	if _, err := (&Model{}).Transcribe(nil); err == nil {
		t.Fatal("want an error for no audio")
	}
}
