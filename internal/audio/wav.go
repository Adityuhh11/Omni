package audio

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
)

// ErrNotWAV is a file that is not a WAV the decoder reads; other formats are converted first (ffmpeg -i in.mp3 out.wav).
var ErrNotWAV = errors.New("send a WAV file (PCM or float); convert others first, as with: ffmpeg -i in.mp3 -ar 16000 -ac 1 out.wav")

// maxWAV is the longest recording read: three hours at 16 kHz.
const maxWAV = 3 * 60 * 60 * SampleRate

// DecodeWAV reads a WAV file (8, 16, 24 or 32-bit PCM, or 32-bit float, any rate and number of channels) as the speech models
// take it: 16 kHz mono float32. ponytail: linear resampling, which is plenty for speech; a filter if a model ever minds.
func DecodeWAV(r io.Reader) ([]float32, error) {
	var head [12]byte
	if _, err := io.ReadFull(r, head[:]); err != nil || string(head[:4]) != "RIFF" || string(head[8:]) != "WAVE" {
		return nil, ErrNotWAV
	}
	var format, channels, bits uint16
	var rate uint32
	for {
		var chunk [8]byte
		if _, err := io.ReadFull(r, chunk[:]); err != nil {
			return nil, fmt.Errorf("the WAV file has no audio: %w", ErrNotWAV)
		}
		size := int64(binary.LittleEndian.Uint32(chunk[4:]))
		switch string(chunk[:4]) {
		case "fmt ":
			if size < 16 || size > 1<<10 {
				return nil, ErrNotWAV
			}
			f := make([]byte, size)
			if _, err := io.ReadFull(r, f); err != nil {
				return nil, ErrNotWAV
			}
			format, channels = binary.LittleEndian.Uint16(f), binary.LittleEndian.Uint16(f[2:])
			rate, bits = binary.LittleEndian.Uint32(f[4:]), binary.LittleEndian.Uint16(f[14:])
			if format == 0xFFFE && size >= 26 { // WAVE_FORMAT_EXTENSIBLE: the real format leads the sub-format GUID
				format = binary.LittleEndian.Uint16(f[24:])
			}
			if size%2 == 1 {
				_, _ = io.CopyN(io.Discard, r, 1)
			}
		case "data":
			if channels == 0 || rate == 0 {
				return nil, ErrNotWAV // data before fmt
			}
			return readSamples(io.LimitReader(r, size), format, int(channels), int(bits), int(rate))
		default:
			if _, err := io.CopyN(io.Discard, r, size+size%2); err != nil {
				return nil, ErrNotWAV
			}
		}
	}
}

func readSamples(r io.Reader, format uint16, channels, bits, rate int) ([]float32, error) {
	var sample func(b []byte) float32
	switch {
	case format == 1 && bits == 8:
		sample = func(b []byte) float32 { return (float32(b[0]) - 128) / 128 }
	case format == 1 && bits == 16:
		sample = func(b []byte) float32 { return float32(int16(binary.LittleEndian.Uint16(b))) / 32768 }
	case format == 1 && bits == 24:
		sample = func(b []byte) float32 {
			return float32(int32(uint32(b[0])<<8|uint32(b[1])<<16|uint32(b[2])<<24)>>8) / (1 << 23)
		}
	case format == 1 && bits == 32:
		sample = func(b []byte) float32 { return float32(int32(binary.LittleEndian.Uint32(b))) / (1 << 31) }
	case format == 3 && bits == 32:
		sample = func(b []byte) float32 { return math.Float32frombits(binary.LittleEndian.Uint32(b)) }
	default:
		return nil, fmt.Errorf("a WAV of format %d with %d-bit samples: %w", format, bits, ErrNotWAV)
	}
	width := bits / 8 * channels
	frame := make([]byte, width)
	limit := maxWAV * rate / SampleRate
	var mono []float32
	for {
		if _, err := io.ReadFull(r, frame); err != nil {
			break // the end, or a last frame cut short
		}
		if len(mono) == limit {
			return nil, fmt.Errorf("the recording is longer than %d hours", maxWAV/SampleRate/3600)
		}
		var sum float32
		for c := range channels {
			sum += sample(frame[c*bits/8:])
		}
		mono = append(mono, sum/float32(channels))
	}
	return resample(mono, rate), nil
}

// resample turns audio at rate into audio at SampleRate.
func resample(pcm []float32, rate int) []float32 {
	if rate == SampleRate || len(pcm) == 0 {
		return pcm
	}
	n := int(int64(len(pcm)) * SampleRate / int64(rate))
	out := make([]float32, n)
	step := float64(rate) / SampleRate
	for i := range out {
		at := float64(i) * step
		j := int(at)
		frac := float32(at - float64(j))
		next := pcm[min(j+1, len(pcm)-1)]
		out[i] = pcm[j]*(1-frac) + next*frac
	}
	return out
}
