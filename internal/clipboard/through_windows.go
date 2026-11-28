package clipboard

import (
	"errors"
	"fmt"
	"log"
	"sync"
	"time"
)

// restoreAfter is how long the program gets to read the clipboard after Ctrl+V, before the person's own copy goes back.
// ponytail: a fixed wait; delayed rendering would say exactly when the program read it, if a slow program ever pastes
// the old copy.
const restoreAfter = 500 * time.Millisecond

// restoring is held from a paste until the person's copy is back, so a second paste cannot save the first one's text as
// if it were theirs.
var restoring sync.Mutex

// PasteThrough types text into the window in front by way of the clipboard and returns once Ctrl+V is typed; what was on
// the clipboard is put back a moment later, in the background. Nothing is typed when the clipboard cannot be saved, so the
// person's own copy is never lost. When no key could be typed (an administrator's window, or no window), the text stays
// on the clipboard, as ErrBlocked and ErrNoTarget say.
func PasteThrough(text string) error {
	restoring.Lock()
	snap, err := Save()
	if err != nil {
		restoring.Unlock()
		return fmt.Errorf("the clipboard is busy, so nothing was pasted: %w", err)
	}
	p := NewPaster(func(t string) bool { return SetPrivateText(t) == nil }, foregroundWindow, func() {})
	pasteErr := p.Paste(text)
	if errors.Is(pasteErr, ErrBlocked) || errors.Is(pasteErr, ErrNoTarget) {
		restoring.Unlock()
		return pasteErr
	}
	if pasteErr != nil { // nothing was typed, so nothing will read the clipboard: put it back now
		defer restoring.Unlock()
		if err := snap.Restore(); err != nil {
			return errors.Join(pasteErr, fmt.Errorf("put the clipboard back: %w", err))
		}
		return pasteErr
	}
	go func() {
		defer restoring.Unlock()
		time.Sleep(restoreAfter)
		if err := snap.Restore(); err != nil {
			log.Printf("dictation: put the clipboard back: %v", err)
		}
	}()
	return nil
}
