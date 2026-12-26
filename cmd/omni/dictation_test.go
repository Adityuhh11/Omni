package main

import (
	"sync"
	"testing"

	"omni/internal/asr"
	"omni/internal/dictation"
	"omni/internal/focus"
	"omni/internal/holdkey"
	"omni/internal/settingsui"
)

// fakeMic keeps audio.Mic's rule: it must not be closed during a recording (the real one waits for the recording to end,
// which nothing would ever end once the key is unhooked).
type fakeMic struct {
	mu                 sync.Mutex
	recording          bool
	records            int
	closedMidRecording bool
}

func (m *fakeMic) record(func([]float32)) (func() ([]float32, error), error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.recording = true
	m.records++
	return func() ([]float32, error) {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.recording = false
		return nil, nil
	}, nil
}

func (m *fakeMic) close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closedMidRecording = m.closedMidRecording || m.recording
}

// A hands-free dictation runs until the key is pressed again; switching dictation off meanwhile must end it, not leave the
// microphone recording behind a key that is no longer watched.
func TestSwitchingDictationOffEndsADictationUnderWay(t *testing.T) {
	mic := &fakeMic{}
	d := &dictationRuntime{pill: &settingsui.Window{}, Engine: &asr.Engine{}, mic: mic, stopHook: func() {}}
	d.Svc = &dictation.Service{
		Record: func(onAudio func([]float32)) (func() ([]float32, error), error) { return d.mic.record(onAudio) },
		Warm:   func() error { return nil },
		Look:   func() (focus.Where, error) { return focus.Where{}, nil },
	}
	d.Svc.Handle(holdkey.Start)

	d.off()

	if mic.closedMidRecording {
		t.Fatal("the microphone was closed while it was still recording")
	}
	d.mic = &fakeMic{}
	d.Svc.Handle(holdkey.Start)
	if d.mic.(*fakeMic).records != 1 {
		t.Fatal("dictation still thinks the old recording runs, so the next one never starts")
	}
}

// A new key's machine starts idle, so a dictation under way when the key changes would never be stopped by it: it ends.
func TestChangingTheKeyEndsADictationUnderWay(t *testing.T) {
	mic := &fakeMic{}
	unhooked := false
	d := &dictationRuntime{pill: &settingsui.Window{}, Engine: &asr.Engine{}, mic: mic, key: "Ctrl+Win", stopHook: func() { unhooked = true }}
	d.Svc = &dictation.Service{
		Record: func(onAudio func([]float32)) (func() ([]float32, error), error) { return d.mic.record(onAudio) },
		Warm:   func() error { return nil },
		Look:   func() (focus.Where, error) { return focus.Where{}, nil },
	}
	d.Svc.Handle(holdkey.Start)

	_ = d.watch("not a key") // fails to parse, so no real hook is installed by the test

	if !unhooked {
		t.Fatal("the old key is still watched")
	}
	if mic.recording {
		t.Fatal("the dictation under way was left recording")
	}
}
