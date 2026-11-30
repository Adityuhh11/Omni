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

func (m *fakeMic) record(func(float32)) (func() ([]float32, error), error) {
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
		Record: func(onLevel func(float32)) (func() ([]float32, error), error) { return d.mic.record(onLevel) },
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
