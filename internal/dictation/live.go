package dictation

import (
	"errors"
	"sync"
	"time"

	"omni/internal/asr"
	"omni/internal/audio"
)

// Said is a word heard while the key is still held, and how loudly it was said (audio.Level's scale).
type Said struct {
	Text string
	Loud float32
}

// Live writes words down while they are spoken, for the pill to show; what is pasted comes from the whole recording all the same.
type Live struct {
	// Start loads the model if it is not and gets it ready to listen; Feed gives it the next piece and returns every word heard so far.
	Start func() error
	Feed  func(pcm []float32) ([]asr.Word, error)
}

// liveShown is how many of the last words the pill is told: more than fit in it.
const liveShown = 14

// tape is the recording under way as the live transcription reads it, while the microphone's thread adds to it.
type tape struct {
	mu   sync.Mutex
	pcm  []float32
	more chan struct{} // has room for one: that there is something new
	done chan struct{} // closed when the key is let go
}

func newTape() *tape { return &tape{more: make(chan struct{}, 1), done: make(chan struct{})} }

func (t *tape) add(pcm []float32) {
	t.mu.Lock()
	t.pcm = append(t.pcm, pcm...)
	t.mu.Unlock()
	select {
	case t.more <- struct{}{}:
	default:
	}
}

// next waits for a step's worth of audio past at; ok is false once the key was let go.
func (t *tape) next(at int) (piece []float32, ok bool) {
	for {
		select {
		case <-t.done:
			return nil, false
		default:
		}
		t.mu.Lock()
		if len(t.pcm) >= at+asr.LiveSamples {
			piece = t.pcm[at : at+asr.LiveSamples]
			t.mu.Unlock()
			return piece, true
		}
		t.mu.Unlock()
		select {
		case <-t.more:
		case <-t.done:
			return nil, false
		}
	}
}

// loud is how loudly the stretch from start to end was said.
func (t *tape) loud(start, end time.Duration) float32 {
	at := func(d time.Duration) int { return int(d * asr.SampleRate / time.Second) }
	t.mu.Lock()
	defer t.mu.Unlock()
	to := min(at(end), len(t.pcm))
	return audio.Level(t.pcm[min(at(start), to):to])
}

// follow shows the words of the recording on t until the key is let go. Steps are small, so the whole recording's transcription never waits
// long for one that is under way.
func (s *Service) follow(live *Live, t *tape) {
	if err := live.Start(); err != nil {
		if !errors.Is(err, asr.ErrNoLive) { // the pill does without words then
			s.logf("dictation: live words: %v", err)
		}
		return
	}
	for at := 0; ; at += asr.LiveSamples {
		piece, ok := t.next(at)
		if !ok {
			return
		}
		words, err := live.Feed(piece)
		if err != nil {
			select {
			case <-t.done: // the whole recording's turn came first
			default:
				s.logf("dictation: live words: %v", err)
			}
			return
		}
		heard := len(words)
		if heard == 0 {
			continue
		}
		words = words[max(0, len(words)-liveShown):]
		said := make([]Said, len(words))
		for i, w := range words {
			said[i] = Said{Text: w.Text, Loud: t.loud(w.Start, w.End)}
		}
		s.mu.Lock()
		if s.tape == t { // not after the key was let go: what comes then is about the whole recording
			s.status(Status{Phase: Listening, Words: said, Heard: heard})
		}
		s.mu.Unlock()
	}
}
