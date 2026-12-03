package asr

import (
	"math"
	"testing"
)

func TestALongRecordingIsCutWhereItIsQuiet(t *testing.T) {
	// 70 s of a tone with a 200 ms pause at 27 s and another at 54 s.
	pcm := make([]float32, 70*SampleRate)
	for i := range pcm {
		pcm[i] = float32(0.5 * math.Sin(float64(i)/7))
	}
	for _, at := range []int{27 * SampleRate, 54 * SampleRate} {
		clear(pcm[at : at+SampleRate/5])
	}
	got := chunks(pcm)
	if len(got) != 3 {
		t.Fatalf("%d pieces", len(got))
	}
	total := 0
	for i, c := range got {
		if len(c) > chunkMax {
			t.Errorf("piece %d is %d samples, longer than %d", i, len(c), chunkMax)
		}
		if i < 2 {
			if end := total + len(c); end < 27*SampleRate*(i+1) || end > 27*SampleRate*(i+1)+SampleRate/5 {
				t.Errorf("piece %d ends at %.2f s, not in the pause", i, float64(end)/SampleRate)
			}
		}
		total += len(c)
	}
	if total != len(pcm) {
		t.Errorf("the pieces hold %d samples of %d", total, len(pcm))
	}
	if short := chunks(pcm[:SampleRate]); len(short) != 1 {
		t.Errorf("a second of speech was cut into %d", len(short))
	}
}
