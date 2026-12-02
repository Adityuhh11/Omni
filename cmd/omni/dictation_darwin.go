package main

import (
	"errors"
	"time"

	"omni/internal/holdkey"
)

// dictationSupported is false until dictation's Mac milestone: the event tap, the microphone and the paste.
const dictationSupported = false

var errDictationMac = errors.New("dictation is not on the Mac yet")

func openMic() (micDevice, error) { return nil, errDictationMac }

func hookKey([]holdkey.Slot, chan<- holdkey.Event) (func(), error) { return nil, errDictationMac }

func captureKey(<-chan struct{}, time.Duration) (string, error) { return "", errDictationMac }

func pasteText(string) error { return errDictationMac }
