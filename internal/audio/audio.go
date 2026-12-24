// Package audio records the microphone for dictation and reads recordings (wav.go), as the speech models take them: 16 kHz
// mono float32 in [-1, 1].
// The system converts the microphone from the device's own format (capture_windows.go); a recording is resampled here.
package audio

import "math"

// SampleRate is what Start records at.
const SampleRate = 16000

// Level is the loudness of a piece of a recording, for the pill: its RMS, on a scale where speech sits well inside [0, 1].
func Level(pcm []float32) float32 {
	if len(pcm) == 0 {
		return 0
	}
	var sum float64
	for _, v := range pcm {
		sum += float64(v) * float64(v)
	}
	return float32(math.Min(1, math.Sqrt(sum/float64(len(pcm)))*4))
}
