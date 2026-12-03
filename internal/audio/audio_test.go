package audio

import "testing"

func TestLevelIsZeroForSilenceAndCappedAtOne(t *testing.T) {
	for _, tc := range []struct {
		pcm  []float32
		want float32
	}{
		{nil, 0},
		{[]float32{0, 0, 0}, 0},
		{[]float32{0.1, -0.1}, 0.4},
		{[]float32{1, -1}, 1},
	} {
		if got := level(tc.pcm); got < tc.want-1e-6 || got > tc.want+1e-6 {
			t.Errorf("level(%v) = %v, want %v", tc.pcm, got, tc.want)
		}
	}
}
