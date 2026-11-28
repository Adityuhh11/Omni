// Package audio records the microphone for dictation, as the speech models take it: 16 kHz mono float32 in [-1, 1].
// The system converts from the device's own format (capture_windows.go), so there is no resampler here.
package audio

import "math"

// SampleRate is what Start records at.
const SampleRate = 16000

// level is the loudness of a packet for the pill's meter: its RMS, on a scale where speech sits well inside [0, 1].
func level(pcm []float32) float32 {
	if len(pcm) == 0 {
		return 0
	}
	var sum float64
	for _, v := range pcm {
		sum += float64(v) * float64(v)
	}
	return float32(math.Min(1, math.Sqrt(sum/float64(len(pcm)))*4))
}
