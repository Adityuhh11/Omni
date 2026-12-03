package audio

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"strings"
	"testing"
)

// wav writes a WAV file of samples, interleaved by channel.
func wav(format, channels, bits uint16, rate uint32, extra bool, samples func(w *bytes.Buffer)) []byte {
	var data bytes.Buffer
	samples(&data)
	var b bytes.Buffer
	le := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	b.WriteString("RIFF")
	le(uint32(0))
	b.WriteString("WAVE")
	if extra { // a chunk the decoder must step over
		b.WriteString("LIST")
		le(uint32(3))
		b.WriteString("abc\x00")
	}
	b.WriteString("fmt ")
	le(uint32(16))
	le(format)
	le(channels)
	le(rate)
	le(rate * uint32(channels) * uint32(bits/8))
	le(channels * bits / 8)
	le(bits)
	b.WriteString("data")
	le(uint32(data.Len()))
	b.Write(data.Bytes())
	return b.Bytes()
}

func TestAWAVIsReadAsSixteenKilohertzMono(t *testing.T) {
	// One second of stereo 16-bit at 48 kHz: the left channel at half scale, the right silent.
	file := wav(1, 2, 16, 48000, true, func(w *bytes.Buffer) {
		for range 48000 {
			_ = binary.Write(w, binary.LittleEndian, []int16{16384, 0})
		}
	})
	pcm, err := DecodeWAV(bytes.NewReader(file))
	if err != nil {
		t.Fatal(err)
	}
	if len(pcm) != SampleRate || math.Abs(float64(pcm[100])-0.25) > 1e-4 {
		t.Fatalf("%d samples, the 100th %v; want %d at 0.25", len(pcm), pcm[100], SampleRate)
	}
}

func TestEverySampleFormatIsRead(t *testing.T) {
	for _, tc := range []struct {
		name         string
		format, bits uint16
		write        func(w *bytes.Buffer)
	}{
		{"8-bit", 1, 8, func(w *bytes.Buffer) { w.WriteByte(192) }},
		{"24-bit", 1, 24, func(w *bytes.Buffer) { w.Write([]byte{0, 0, 0x40}) }},
		{"32-bit", 1, 32, func(w *bytes.Buffer) { _ = binary.Write(w, binary.LittleEndian, int32(1<<30)) }},
		{"float", 3, 32, func(w *bytes.Buffer) { _ = binary.Write(w, binary.LittleEndian, float32(0.5)) }},
	} {
		file := wav(tc.format, 1, tc.bits, SampleRate, false, func(w *bytes.Buffer) {
			for range 10 {
				tc.write(w)
			}
		})
		pcm, err := DecodeWAV(bytes.NewReader(file))
		if err != nil || len(pcm) != 10 || math.Abs(float64(pcm[0])-0.5) > 1e-3 {
			t.Errorf("%s: %v %v", tc.name, pcm, err)
		}
	}
}

func TestWhatIsNotAWAVIsRefusedAndSaysHowToConvertIt(t *testing.T) {
	for _, in := range []string{"ID3\x04mp3 data", "", "RIFF\x00\x00\x00\x00WAVEdata\x04\x00\x00\x00abcd"} {
		if _, err := DecodeWAV(strings.NewReader(in)); !errors.Is(err, ErrNotWAV) {
			t.Errorf("%q: %v", in, err)
		}
	}
}
