package asr

import (
	"encoding/gob"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// Engine is the speech child as the launcher uses it: started when first needed, with the chosen model loaded, and
// stopped after it has been idle. Calls run one at a time, so a transcription waits for a load that is under way.
type Engine struct {
	Exe    string               // omni.exe
	LibDir func() string        // the folder of transcribe.dll
	Idle   func() time.Duration // how long a loaded model is kept without use; nil or 0 keeps it
	Logf   func(format string, args ...any)

	mu     sync.Mutex
	c      *child
	model  string
	device string
	timer  *time.Timer
	gen    int // changes whenever the idle timer is set, so one that fired while a call held mu leaves the child alone
}

type child struct {
	cmd   *exec.Cmd
	stdin io.WriteCloser
	enc   *gob.Encoder
	dec   *gob.Decoder
	tail  *tail
}

// Load starts the child and loads the model unless it is loaded already. Dictation calls it when the key goes down, so
// the model is ready while the person speaks.
func (e *Engine) Load(model string, b Backend) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.load(model, b)
}

// Transcribe turns 16 kHz mono audio into text with the model, loading it first if it is not.
func (e *Engine) Transcribe(model string, b Backend, pcm []float32) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.load(model, b); err != nil {
		return "", err
	}
	res, err := e.call(request{PCM: pcm})
	return res.Text, err
}

// Device is where the loaded model runs ("Vulkan1", "CPU"), or "" with none loaded.
func (e *Engine) Device() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.device
}

// Stop ends the child and frees the model's memory.
func (e *Engine) Stop() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.stop()
}

func (e *Engine) load(model string, b Backend) error {
	defer e.armIdle()
	if e.c != nil && e.model == model {
		return nil
	}
	if e.c == nil {
		if err := e.start(); err != nil {
			return err
		}
	}
	res, err := e.call(request{Model: model, Backend: b})
	if err != nil {
		e.model, e.device = "", ""
		return fmt.Errorf("load the speech model: %w", err)
	}
	e.model, e.device = model, res.Device
	e.logf("asr: %s loaded on %s in %v", model, res.Device, res.Elapsed.Round(time.Millisecond))
	return nil
}

func (e *Engine) start() error {
	cmd := exec.Command(e.Exe, Command, e.LibDir())
	hideWindow(cmd)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("speech child: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("speech child: %w", err)
	}
	t := &tail{}
	cmd.Stderr = t
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start the speech child: %w", err)
	}
	e.c = &child{cmd: cmd, stdin: stdin, enc: gob.NewEncoder(stdin), dec: gob.NewDecoder(stdout), tail: t}
	return nil
}

// call sends one request. A child that cannot be talked to has crashed: it is ended, and the next call starts another.
func (e *Engine) call(req request) (response, error) {
	var res response
	if err := e.c.enc.Encode(req); err != nil {
		return res, e.crashed(err)
	}
	if err := e.c.dec.Decode(&res); err != nil {
		return res, e.crashed(err)
	}
	if res.Err != "" {
		return res, fmt.Errorf("%s", res.Err)
	}
	return res, nil
}

// crashed ends the child and reports it with its output. The output is read after stop, whose Wait finishes copying the
// child's stderr into the tail: read before, a child that died at once could still have its last words in flight.
func (e *Engine) crashed(err error) error {
	t := e.c.tail
	e.stop()
	last := t.String()
	return fmt.Errorf("the speech child stopped (%w); its last words: %s", err, last)
}

func (e *Engine) stop() {
	if e.timer != nil {
		e.timer.Stop()
	}
	if e.c == nil {
		return
	}
	c := e.c
	e.c, e.model, e.device = nil, "", ""
	c.stdin.Close() // the child's cue to free the model and leave
	done := make(chan struct{})
	go func() { c.cmd.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		c.cmd.Process.Kill()
		<-done
	}
}

func (e *Engine) armIdle() {
	if e.timer != nil {
		e.timer.Stop()
	}
	if e.Idle == nil {
		return
	}
	e.gen++
	if idle := e.Idle(); idle > 0 {
		mine := e.gen
		e.timer = time.AfterFunc(idle, func() {
			e.mu.Lock()
			defer e.mu.Unlock()
			if e.gen == mine {
				e.stop()
			}
		})
	}
}

func (e *Engine) logf(format string, args ...any) {
	if e.Logf != nil {
		e.Logf(format, args...)
	}
}

// tail keeps the end of the child's output, which says why it failed; the library writes a line per transcription.
type tail struct {
	mu  sync.Mutex
	buf []byte
}

const tailBytes = 2048

func (t *tail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf = append(t.buf, p...)
	if len(t.buf) > tailBytes {
		t.buf = t.buf[len(t.buf)-tailBytes:]
	}
	return len(p), nil
}

func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return strings.TrimSpace(string(t.buf))
}
