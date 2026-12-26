package main

import (
	"time"

	"omni/internal/audio"
	"omni/internal/clipboard"
	"omni/internal/holdkey"
)

// dictationSupported: the key, the microphone and the paste are all built for Windows.
const dictationSupported = true

type winMic struct{ m *audio.Mic }

func openMic() (micDevice, error) {
	m, err := audio.Open()
	if err != nil {
		return nil, err
	}
	return winMic{m}, nil
}

func (w winMic) record(onAudio func([]float32)) (func() ([]float32, error), error) {
	r, err := w.m.Start(onAudio)
	if err != nil {
		return nil, err
	}
	return r.Stop, nil
}

func (w winMic) close() { w.m.Close() }

func hookKey(chord []holdkey.Slot, events chan<- holdkey.Event) (func(), error) {
	return holdkey.Hook(chord, events)
}

func captureKey(cancel <-chan struct{}, wait time.Duration) (string, error) {
	return holdkey.Capture(cancel, wait)
}

func pasteText(text string) error { return clipboard.PasteThrough(text) }
