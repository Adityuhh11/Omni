// Package dictation is speaking text into whatever has the cursor: the key (internal/holdkey) starts the microphone
// (internal/audio), the speech model (internal/asr) turns the recording into text, the text is pasted into the program in
// front (internal/clipboard), and the history keeps what was said, where and when.
package dictation

import (
	"strings"
	"sync"
	"time"

	"omni/internal/asr"
	"omni/internal/audio"
	"omni/internal/focus"
	"omni/internal/holdkey"
	"omni/internal/problem"
)

// Phase is where a dictation is, for the pill.
type Phase string

const (
	Idle         Phase = "idle"
	Listening    Phase = "listening"
	Transcribing Phase = "transcribing"
	Done         Phase = "done"
	Failed       Phase = "failed"
)

// Status is what the pill shows.
type Status struct {
	Phase   Phase
	Level   float32 // loudness while listening, 0 to 1
	Words   []Said  // the last words heard so far, while listening with live words (Live)
	Heard   int     // how many words were heard in all; Words are the last of them
	Text    string  // what was pasted, when done
	Message string  // why it failed, or that nothing was heard
}

// minSpeech is the shortest recording worth transcribing; less is a key pressed by mistake.
const minSpeech = 250 * time.Millisecond

// Service runs dictations. Its parts are functions so the order of events can be tested without a microphone or model;
// cmd/omni fills them in.
type Service struct {
	// Record starts the microphone and returns how to stop it. onAudio hears every packet and must not block.
	Record func(onAudio func([]float32)) (stop func() ([]float32, error), err error)
	// Warm loads the speech model while the person speaks; Transcribe turns audio into text and says where it ran.
	Warm       func() error
	Transcribe func(pcm []float32) (text, device string, err error)
	// Live, if set, returns how to write words down while they are spoken, or nil when they are not wanted.
	Live func() *Live
	// Rewrite, if set, hands what was said to the person's script for it (internal/scripts' ForDictation) and returns what to
	// paste instead, and the script's title; by is "" when no script wants it. A script that prints nothing has the text pasted
	// nowhere: it did something with it (a to-do added, a message sent).
	Rewrite func(text string) (out, by string, err error)
	// Paste types the text into the program in front.
	Paste func(text string) error
	// Look says which program and site are in front.
	Look func() (focus.Where, error)
	// History is where dictations are kept, or nil when the person keeps none.
	History func() *History
	Model   func() string
	// OnStatus hears every change, from any goroutine; it must not block.
	OnStatus func(Status)
	Logf     func(format string, args ...any)

	mu      sync.Mutex
	stop    func() ([]float32, error)
	started time.Time
	tape    *tape // the recording under way, when its words are shown live
	where   chan focus.Where
	queue   []job // dictations waiting for the model, oldest first; never full, so Handle never waits
	working bool  // the worker is running
}

type job struct {
	pcm      []float32
	where    chan focus.Where
	released time.Time // when the key was let go: the person waits from here
}

// Handle acts on what the key did. It returns quickly: transcribing and pasting run on a worker, in order.
func (s *Service) Handle(ev holdkey.Event) {
	switch ev {
	case holdkey.Start:
		s.start()
	case holdkey.Stop:
		s.finish(false)
	case holdkey.Cancel:
		s.finish(true)
	}
}

func (s *Service) start() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stop != nil {
		return // already listening
	}
	var live *Live
	var rec *tape
	if s.Live != nil {
		if live = s.Live(); live != nil {
			rec = newTape()
		}
	}
	stop, err := s.Record(func(pcm []float32) {
		if rec != nil {
			rec.add(pcm)
		}
		s.status(Status{Phase: Listening, Level: audio.Level(pcm)})
	})
	if err != nil {
		s.failed("microphone", "The microphone could not be started. Check that one is connected and that the system lets Omni use it.", err)
		return
	}
	s.stop, s.started, s.tape = stop, time.Now(), rec
	s.status(Status{Phase: Listening})
	go func() {
		if err := s.Warm(); err != nil {
			s.logf("dictation: load the speech model: %v", err) // Transcribe tries again and reports it
			return
		}
		if live != nil {
			s.follow(live, rec)
		}
	}()
	s.where = make(chan focus.Where, 1)
	go func(where chan<- focus.Where) {
		w, err := s.Look()
		if err != nil {
			s.logf("dictation: %v", err)
		}
		where <- w
	}(s.where)
}

func (s *Service) finish(cancel bool) {
	s.mu.Lock()
	stop, started, where := s.stop, s.started, s.where
	s.stop = nil
	if s.tape != nil {
		close(s.tape.done)
		s.tape = nil
	}
	if stop == nil {
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()

	released := time.Now()
	pcm, err := stop()
	switch {
	case err != nil && len(pcm) == 0:
		s.failed("recording", "The recording failed.", err)
	case cancel:
		s.status(Status{Phase: Idle})
	case time.Since(started) < minSpeech:
		s.status(Status{Phase: Idle})
	default:
		if err != nil { // a microphone unplugged mid-sentence: what was heard is still worth having
			s.logf("dictation: recording ended early: %v", err)
		}
		s.status(Status{Phase: Transcribing})
		s.enqueue(job{pcm: pcm, where: where, released: released})
	}
}

// enqueue hands a dictation to the one worker, starting it if it is not running, so they are pasted in the order spoken.
func (s *Service) enqueue(j job) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.queue = append(s.queue, j)
	if !s.working {
		s.working = true
		go s.work()
	}
}

func (s *Service) work() {
	for {
		s.mu.Lock()
		if len(s.queue) == 0 {
			s.working = false
			s.mu.Unlock()
			return
		}
		j := s.queue[0]
		s.queue = s.queue[1:]
		s.mu.Unlock()
		s.run(j)
	}
}

func (s *Service) run(j job) {
	spoken := time.Duration(len(j.pcm)) * time.Second / asr.SampleRate
	t0 := time.Now()
	text, device, err := s.Transcribe(j.pcm)
	took := time.Since(t0)
	if err != nil {
		s.failed("transcribe", "The speech model failed.", err)
		return
	}
	text = strings.TrimSpace(text)
	if text == "" {
		s.status(Status{Phase: Idle, Message: "Nothing was heard"})
		return
	}
	pasted, by, scriptErr := text, "", error(nil)
	if s.Rewrite != nil {
		var out string
		if out, by, scriptErr = s.Rewrite(text); scriptErr != nil {
			s.logf("dictation: %v", scriptErr) // what was said is pasted as it was, so it is not lost
		} else if by != "" {
			pasted = strings.TrimSpace(out)
		}
	}
	var pasteErr error
	if pasted != "" {
		pasteErr = s.Paste(pasted) // before waiting on Look, which can take a while for a browser
	}
	s.logf("dictation: %.1f s spoken, text in %d ms on %s, pasted %d ms after the key was let go", // Paste returns once Ctrl+V is typed
		spoken.Seconds(), took.Milliseconds(), device, time.Since(j.released).Milliseconds())
	where := <-j.where
	if h := s.History(); h != nil {
		if _, err := h.Add(Entry{At: t0, Text: text, App: where.App, Site: where.Site, Model: s.Model(), Device: device,
			Spoken: spoken, Took: took}); err != nil {
			s.logf("dictation: %v", err)
		}
	}
	if pasteErr != nil {
		s.logf("dictation: paste into %s: %v", where.App, pasteErr)
		msg := "It could not be pasted: " + pasteErr.Error()
		if s.History() != nil {
			msg += " It is in your dictation history."
		}
		s.status(Status{Phase: Failed, Text: pasted, Message: msg})
		return
	}
	switch {
	case scriptErr != nil:
		s.status(Status{Phase: Failed, Text: pasted, Message: scriptErr.Error() + ". What you said was pasted as it was."})
	case pasted == "":
		s.status(Status{Phase: Done, Message: "Sent to " + by})
	default:
		s.status(Status{Phase: Done, Text: pasted})
	}
}

func (s *Service) status(st Status) {
	if s.OnStatus != nil {
		s.OnStatus(st)
	}
}

func (s *Service) logf(format string, args ...any) {
	if s.Logf != nil {
		s.Logf(format, args...)
	}
}

// failed tells the pill what went wrong in a sentence: the cause when it is a known one, otherwise what was being done. The raw error
// goes to the log behind its code (docs/ERRORS.md).
func (s *Service) failed(what, fallback string, err error) {
	code, say := problem.Explain(err)
	s.logf("[%s] dictation: %s: %v", code, what, err)
	if say == "" {
		say = fallback
	}
	s.status(Status{Phase: Failed, Message: say})
}
