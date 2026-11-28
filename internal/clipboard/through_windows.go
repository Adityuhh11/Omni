package clipboard

import (
	"errors"
	"fmt"
	"time"
)

// restoreAfter is how long the program gets to read the clipboard after Ctrl+V, before the person's own copy goes back.
// ponytail: a fixed wait; delayed rendering would say exactly when the program read it, if a slow program ever pastes
// the old copy.
const restoreAfter = 500 * time.Millisecond

// PasteThrough types text into the window in front by way of the clipboard, then puts back what was on the clipboard.
// Nothing is typed when the clipboard cannot be saved, so the person's own copy is never lost. When no key could be typed
// (an administrator's window, or no window), the text stays on the clipboard, as ErrBlocked and ErrNoTarget say.
func PasteThrough(text string) error {
	snap, err := Save()
	if err != nil {
		return fmt.Errorf("the clipboard is busy, so nothing was pasted: %w", err)
	}
	p := NewPaster(func(t string) bool { return SetPrivateText(t) == nil }, foregroundWindow, func() {})
	pasteErr := p.Paste(text)
	if errors.Is(pasteErr, ErrBlocked) || errors.Is(pasteErr, ErrNoTarget) {
		return pasteErr
	}
	if pasteErr == nil {
		time.Sleep(restoreAfter)
	}
	if err := snap.Restore(); err != nil {
		return errors.Join(pasteErr, fmt.Errorf("put the clipboard back: %w", err))
	}
	return pasteErr
}
