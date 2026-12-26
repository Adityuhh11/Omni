package audio

import (
	"testing"
	"time"
)

// The real default microphone: a second of recording comes back as about a second of samples. Skips on a computer with
// no microphone, or where Windows' privacy settings keep desktop programs from it.
func TestTheRealMicrophoneRecordsAtSixteenKilohertz(t *testing.T) {
	t0 := time.Now()
	m, err := Open()
	if err != nil {
		t.Skipf("no microphone to record: %v", err)
	}
	defer m.Close()
	t.Logf("set up in %v", time.Since(t0))
	for i := range 3 { // the second and third recordings show the Reset between them works
		var packets int
		t0 = time.Now()
		r, err := m.Start(func([]float32) { packets++ })
		if err != nil {
			t.Fatal(err)
		}
		started := time.Since(t0)
		time.Sleep(time.Second)
		pcm, err := r.Stop()
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("recording %d started in %v", i, started)
		if started > 50*time.Millisecond {
			t.Errorf("a set-up microphone took %v to start; the first word would be lost", started)
		}
		if got := len(pcm); got < SampleRate*8/10 || got > SampleRate*12/10 {
			t.Errorf("recorded %d samples in a second, want about %d", got, SampleRate)
		}
		if packets == 0 {
			t.Error("the audio callback never ran")
		}
	}
}

// Closing the microphone ends a recording still under way instead of waiting for a Stop that may never come.
func TestClosingTheRealMicrophoneEndsARecordingUnderWay(t *testing.T) {
	m, err := Open()
	if err != nil {
		t.Skipf("no microphone to record: %v", err)
	}
	r, err := m.Start(nil)
	if err != nil {
		m.Close()
		t.Fatal(err)
	}
	closed := make(chan struct{})
	go func() { m.Close(); close(closed) }()
	select {
	case <-closed:
	case <-time.After(2 * time.Second):
		t.Fatal("Close waited for the recording to be stopped")
	}
	if _, err := r.Stop(); err != nil {
		t.Logf("the recording ended with: %v", err)
	}
}
