package asr

import (
	"errors"
	"strings"
	"time"
)

// Word is a word heard while someone is still speaking, and when in the recording it was said.
type Word struct {
	Text       string
	Start, End time.Duration
}

// What a live transcription hears before it writes a word down: it takes liveChunk of audio at a time and looks liveAhead past it, so a word shows
// between half a second and a second after it was said. A step costs the same whatever its chunk: on the development laptop (RTX 4050) 60 ms with
// the card awake, 290 ms on battery, where it dozes between steps. A chunk of 160 ms fell behind there; this one leaves half the time free.
// Both lengths are on the list the model was trained with.
const (
	liveChunk = 560 * time.Millisecond
	liveAhead = 320 * time.Millisecond
)

// LiveSamples is how much audio one step of a live transcription takes.
const LiveSamples = SampleRate * int(liveChunk/time.Millisecond) / 1000

// ErrNoLive says that the loaded model only hears whole recordings, or runs where it could not keep up.
var ErrNoLive = errors.New("the speech model does not transcribe live here")

// piece is a part of a word, as the models write them: one that begins a word begins with a space.
type piece struct {
	text       string
	start, end time.Duration
}

func words(pieces []piece) []Word {
	var out []Word
	for _, p := range pieces {
		text := strings.TrimLeft(p.text, " ▁")
		if len(out) == 0 || text != p.text {
			out = append(out, Word{Text: text, Start: p.start, End: p.end})
			continue
		}
		w := &out[len(out)-1]
		w.Text += text
		w.End = p.end
	}
	return out
}

// StartLive loads the model if it is not and begins a live transcription, ending one under way.
func (e *Engine) StartLive(model string, b Backend) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.load(model, b); err != nil {
		return err
	}
	if strings.HasPrefix(e.device, "CPU") {
		return ErrNoLive // a step took 450 ms on the development machine's processor, which the rest of the computer needs too
	}
	_, err := e.call(request{Live: liveBegin})
	return err
}

// FeedLive gives the next piece of the recording to the live transcription and returns every word heard so far. It is an error once the engine
// has done something else since StartLive: a transcription of a whole recording ends the live one.
func (e *Engine) FeedLive(pcm []float32) ([]Word, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.c == nil {
		return nil, ErrNoLive
	}
	defer e.armIdle()
	res, err := e.call(request{Live: liveFeed, PCM: pcm})
	return res.Words, err
}
