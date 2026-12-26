package asr

import "errors"

// Model is not built on a Mac yet.
type Model struct{ Backend string }

// Open answers honestly until the Mac binding exists: it comes with dictation's Mac milestone.
func Open(libDir, path string, b Backend) (*Model, error) {
	return nil, errors.New("dictation is not on the Mac yet")
}

// Transcribe is never reached: Open always fails.
func (m *Model) Transcribe([]float32) (string, error) {
	return "", errors.New("dictation is not on the Mac yet")
}

// StartLive is never reached.
func (m *Model) StartLive() error { return ErrNoLive }

// FeedLive is never reached.
func (m *Model) FeedLive([]float32) ([]Word, error) { return nil, ErrNoLive }

// Close does nothing.
func (m *Model) Close() {}
