package asr

import (
	"errors"
	"fmt"
	"time"
	"unsafe"
)

// The structs of a live transcription, as transcribe.h and transcribe/parakeet.h lay them out; load refuses a library whose sizes differ.
type (
	runParams struct {
		structSize                       uint64
		task, timestamps, pnc, itn, diar int32
		language, targetLanguage         uintptr
		keepSpecialTags                  bool
		family                           uintptr
		specKDrafts                      int32
		vocabulary                       uintptr
		nVocabulary                      int32
		prompt, prefix                   uintptr
	}
	streamParams struct {
		structSize      uint64
		family          unsafe.Pointer
		commitPolicy    int32
		stablePrefixAgr uint32
	}
	// streamExt is transcribe_parakeet_buffered_stream_ext: its header, then milliseconds.
	streamExt struct {
		size                     uint64
		kind                     uint32
		_                        uint32
		leftMS, chunkMS, rightMS int32
	}
	token struct {
		structSize          uint64
		id                  int32
		p                   float32
		t0MS, t1MS          int64
		segIndex, wordIndex int32
		text                uintptr
	}
)

const (
	streamKind      = 0x53424B50 // TRANSCRIBE_EXT_KIND_PARAKEET_BUFFERED_STREAM
	streamSlot      = 1          // TRANSCRIBE_EXT_SLOT_STREAM
	timestampsToken = 4          // TRANSCRIBE_TIMESTAMPS_TOKEN
)

// StartLive begins a live transcription, ending one under way. The first after a load runs a second of silence through first: the graphics card's
// first step took 1.1 s, which would hold up the first words.
func (m *Model) StartLive() error {
	if ok, _, _ := m.l.acceptsExt.Call(m.m, streamSlot, streamKind); byte(ok) == 0 {
		return ErrNoLive
	}
	if err := m.beginLive(); err != nil || m.warmed {
		return err
	}
	if _, err := m.FeedLive(make([]float32, SampleRate)); err != nil {
		return err
	}
	m.warmed = true
	return m.beginLive()
}

func (m *Model) beginLive() error {
	m.endLive()
	var run runParams
	m.l.runParamsInit.Call(uintptr(unsafe.Pointer(&run)))
	run.timestamps = timestampsToken
	var ext streamExt
	m.l.streamExtInit.Call(uintptr(unsafe.Pointer(&ext)))
	ext.chunkMS, ext.rightMS = int32(liveChunk.Milliseconds()), int32(liveAhead.Milliseconds())
	var p streamParams
	m.l.streamParamsInit.Call(uintptr(unsafe.Pointer(&p)))
	p.family = unsafe.Pointer(&ext)
	if err := m.l.check(m.l.streamBegin.Call(m.s, uintptr(unsafe.Pointer(&run)), uintptr(unsafe.Pointer(&p)))); err != nil {
		return fmt.Errorf("start a live transcription: %w", err)
	}
	m.live = true
	return nil
}

// FeedLive gives the next piece of the recording to the model and returns every word heard so far.
func (m *Model) FeedLive(pcm []float32) ([]Word, error) {
	if !m.live {
		return nil, ErrNoLive
	}
	if len(pcm) == 0 {
		return nil, errors.New("transcribe live: no audio")
	}
	if err := m.l.check(m.l.streamFeed.Call(m.s, uintptr(unsafe.Pointer(&pcm[0])), uintptr(len(pcm)), 0)); err != nil {
		m.endLive()
		return nil, fmt.Errorf("transcribe live: %w", err)
	}
	n, _, _ := m.l.nTokens.Call(m.s)
	pieces := make([]piece, 0, int32(n))
	for i := range int32(n) {
		t := token{structSize: uint64(unsafe.Sizeof(token{}))}
		if err := m.l.check(m.l.getToken.Call(m.s, uintptr(i), uintptr(unsafe.Pointer(&t)))); err != nil {
			return nil, fmt.Errorf("transcribe live: word %d: %w", i, err)
		}
		pieces = append(pieces, piece{gostr(t.text), time.Duration(t.t0MS) * time.Millisecond, time.Duration(t.t1MS) * time.Millisecond})
	}
	return words(pieces), nil
}

// endLive drops a live transcription: the session takes a whole recording only without one.
func (m *Model) endLive() {
	if m.live {
		m.l.streamReset.Call(m.s)
		m.live = false
	}
}
