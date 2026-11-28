package asr

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"time"
)

// request is what the launcher sends the child: load a model, or transcribe audio with the loaded one.
type request struct {
	Model   string // load: the GGUF file
	Backend Backend
	PCM     []float32 // transcribe: 16 kHz mono
}

// response answers one request.
type response struct {
	Text    string
	Device  string // where the model runs, after a load
	Elapsed time.Duration
	Err     string
}

// Command is the argument that makes omni.exe the speech child; the folder of transcribe.dll follows it.
const Command = "asr"

// Serve is the child's side (`omni asr <libDir>`): it answers requests from r on w until r ends, which is how the launcher
// stops it. One model at a time; loading another replaces it.
func Serve(r io.Reader, w io.Writer, libDir string) error {
	dec, enc := gob.NewDecoder(r), gob.NewEncoder(w)
	var m *Model
	defer func() {
		if m != nil {
			m.Close()
		}
	}()
	for {
		var req request
		if err := dec.Decode(&req); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return fmt.Errorf("read request: %w", err)
		}
		var res response
		start := time.Now()
		switch {
		case req.Model != "":
			if m != nil {
				m.Close()
				m = nil
			}
			var err error
			if m, err = warmLoad(libDir, req.Model, req.Backend); err != nil {
				res.Err = err.Error()
			} else {
				res.Device = m.Backend
			}
		case m == nil:
			res.Err = "no model is loaded"
		default:
			text, err := m.Transcribe(req.PCM)
			res.Text = text
			if err != nil {
				res.Err = err.Error()
			}
		}
		res.Elapsed = time.Since(start)
		if err := enc.Encode(res); err != nil {
			return fmt.Errorf("write response: %w", err)
		}
	}
}

// warmLoad opens the model and runs a second of silence through it, so the first dictation does not pay for the graphics
// card's first-run work (7-16 s once per model kind after an install, measured on an RTX 4050). A model that fails on
// the graphics card is loaded on the processor instead.
func warmLoad(libDir, path string, b Backend) (*Model, error) {
	m, err := Open(libDir, path, b)
	if err == nil {
		if _, err = m.Transcribe(make([]float32, SampleRate)); err != nil {
			m.Close()
		}
	}
	if err != nil && b != CPU {
		m, cpuErr := warmLoad(libDir, path, CPU)
		if cpuErr != nil {
			return nil, fmt.Errorf("%w; on the processor: %w", err, cpuErr)
		}
		return m, nil
	}
	if err != nil {
		return nil, err
	}
	return m, nil
}
