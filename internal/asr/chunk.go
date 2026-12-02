package asr

import (
	"context"
	"math"
	"strings"
)

const (
	// chunkMax is the longest piece of a recording the model is given at once: the models are made for utterances, not hours,
	// and between two pieces a dictation gets its turn.
	chunkMax = 30 * SampleRate
	// chunkLook is how far back from chunkMax the cut is looked for: at the quietest 50 ms, which is most likely between words.
	chunkLook = 5 * SampleRate
	frame     = SampleRate / 20
)

// chunks cuts a recording into pieces of at most chunkMax samples, each ending where it is quietest near its end.
func chunks(pcm []float32) [][]float32 {
	var out [][]float32
	for len(pcm) > chunkMax {
		cut := chunkMax - chunkLook + quietest(pcm[chunkMax-chunkLook:chunkMax])
		out = append(out, pcm[:cut])
		pcm = pcm[cut:]
	}
	return append(out, pcm)
}

// quietest is the middle of the quietest 50 ms of pcm.
func quietest(pcm []float32) int {
	best, at := math.Inf(1), len(pcm)
	for i := 0; i+frame <= len(pcm); i += frame / 2 {
		var e float64
		for _, v := range pcm[i : i+frame] {
			e += float64(v) * float64(v)
		}
		if e < best {
			best, at = e, i+frame/2
		}
	}
	return at
}

// TranscribeLong turns a recording of any length into text a piece at a time, so a dictation between two pieces does not
// wait for all of it.
func (e *Engine) TranscribeLong(ctx context.Context, model string, b Backend, pcm []float32) (string, error) {
	var parts []string
	for _, piece := range chunks(pcm) {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		text, err := e.Transcribe(model, b, piece)
		if err != nil {
			return "", err
		}
		if text = strings.TrimSpace(text); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, " "), nil
}
