// Command asrbench measures a speech model through internal/asr the way dictation meets it: how long the model takes to
// load, how long a first and a warm transcription take, and how much memory the process holds.
//
//	go run ./cmd/asrbench -lib <transcribe.cpp dir> -model <file.gguf> -wav <16 kHz mono 16-bit WAV> [-backend cpu|vulkan|auto]
package main

import (
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"omni/internal/asr"
)

func main() {
	libDir := flag.String("lib", "", "folder holding transcribe.dll and its ggml backends")
	modelPath := flag.String("model", "", "GGUF model file")
	wavPath := flag.String("wav", "", "16 kHz mono 16-bit PCM WAV")
	backend := flag.String("backend", "auto", "auto, cpu or vulkan")
	runs := flag.Int("n", 5, "warm runs after the first")
	live := flag.Bool("live", false, "also transcribe it live, at the pace it was spoken")
	flag.Parse()

	b, ok := map[string]asr.Backend{"auto": asr.Auto, "cpu": asr.CPU, "vulkan": asr.Vulkan}[*backend]
	if !ok {
		log.Fatalf("unknown backend %q", *backend)
	}
	pcm, err := readWAV(*wavPath)
	if err != nil {
		log.Fatal(err)
	}
	audio := time.Duration(len(pcm)) * time.Second / asr.SampleRate

	t0 := time.Now()
	m, err := asr.Open(*libDir, *modelPath, b)
	if err != nil {
		log.Fatal(err)
	}
	defer m.Close()
	load := time.Since(t0)

	t0 = time.Now()
	text, err := m.Transcribe(pcm)
	if err != nil {
		log.Fatal(err)
	}
	first := time.Since(t0)

	warm := make([]time.Duration, *runs)
	for i := range warm {
		t0 = time.Now()
		if _, err := m.Transcribe(pcm); err != nil {
			log.Fatal(err)
		}
		warm[i] = time.Since(t0)
	}
	slices.Sort(warm)
	median := warm[len(warm)/2]

	fmt.Printf("backend   %s\naudio     %.1f s\nload      %d ms\nfirst     %d ms\nwarm p50  %d ms (%.0fx real time)\nworking set peak %d MB\ntext      %s\n",
		m.Backend, audio.Seconds(), load.Milliseconds(), first.Milliseconds(), median.Milliseconds(),
		audio.Seconds()/median.Seconds(), peakWorkingSetMB(), text)
	if *live {
		if err := liveRun(m, pcm); err != nil {
			log.Fatal(err)
		}
	}
}

// liveRun feeds the recording as the microphone would and says how long a step takes and how late a word is.
func liveRun(m *asr.Model, pcm []float32) error {
	t0 := time.Now()
	if err := m.StartLive(); err != nil {
		return err
	}
	fmt.Printf("live      ready in %d ms\n", time.Since(t0).Milliseconds())
	var steps, late []time.Duration
	var words []asr.Word
	begun := time.Now()
	for at := 0; at+asr.LiveSamples <= len(pcm); at += asr.LiveSamples {
		time.Sleep(time.Until(begun.Add(time.Duration(at+asr.LiveSamples) * time.Second / asr.SampleRate)))
		t0 := time.Now()
		now, err := m.FeedLive(pcm[at : at+asr.LiveSamples])
		if err != nil {
			return err
		}
		steps = append(steps, time.Since(t0))
		for _, w := range now[min(len(words), len(now)):] {
			late = append(late, time.Since(begun)-w.End)
		}
		words = now
	}
	slices.Sort(steps)
	slices.Sort(late)
	if len(late) > 0 {
		fmt.Printf("live      step p50 %d ms, p95 %d ms; a word shows %d ms after it was said (p95 %d ms)\n", steps[len(steps)/2].Milliseconds(),
			steps[len(steps)*95/100].Milliseconds(), late[len(late)/2].Milliseconds(), late[len(late)*95/100].Milliseconds())
	}
	for _, w := range words {
		fmt.Printf("%s ", w.Text)
	}
	fmt.Println()
	return nil
}

// readWAV reads a canonical 16 kHz mono 16-bit PCM WAV into floats; anything else is refused, not converted.
func readWAV(path string) ([]float32, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read wav: %w", err)
	}
	if len(b) < 12 || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return nil, errors.New("not a WAV file")
	}
	var fmtOK bool
	for i := 12; i+8 <= len(b); {
		id, size := string(b[i:i+4]), int(binary.LittleEndian.Uint32(b[i+4:i+8]))
		body := b[i+8 : min(i+8+size, len(b))]
		switch id {
		case "fmt ":
			fmtOK = len(body) >= 16 && binary.LittleEndian.Uint16(body[0:2]) == 1 && binary.LittleEndian.Uint16(body[2:4]) == 1 &&
				binary.LittleEndian.Uint32(body[4:8]) == asr.SampleRate && binary.LittleEndian.Uint16(body[14:16]) == 16
		case "data":
			if !fmtOK {
				return nil, errors.New("wav must be 16 kHz mono 16-bit PCM")
			}
			pcm := make([]float32, len(body)/2)
			for j := range pcm {
				pcm[j] = float32(int16(binary.LittleEndian.Uint16(body[2*j:]))) / 32768
			}
			return pcm, nil
		}
		i += 8 + size + size%2
	}
	return nil, errors.New("wav has no data chunk")
}

// peakWorkingSetMB is the most physical memory this process has held, read from PROCESS_MEMORY_COUNTERS.
func peakWorkingSetMB() uint64 {
	var c struct {
		cb                                                   uint32
		pageFaultCount                                       uint32
		peakWorkingSetSize, workingSetSize                   uintptr
		quotaPeakPaged, quotaPaged, quotaPeakNonPaged, quota uintptr
		pagefileUsage, peakPagefileUsage                     uintptr
	}
	c.cb = uint32(unsafe.Sizeof(c))
	proc := windows.NewLazySystemDLL("psapi.dll").NewProc("GetProcessMemoryInfo")
	if r, _, err := proc.Call(uintptr(windows.CurrentProcess()), uintptr(unsafe.Pointer(&c)), uintptr(c.cb)); r == 0 {
		log.Printf("memory info: %v", err)
		return 0
	}
	return uint64(c.peakWorkingSetSize) >> 20
}
