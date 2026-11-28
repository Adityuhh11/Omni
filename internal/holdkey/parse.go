package holdkey

import (
	"fmt"
	"strconv"
	"strings"
)

// DefaultChord is dictation's key when the person chose none: both modifiers sit under the left hand, and the pair is
// free on Windows (Win+H is Windows' own voice typing, Ctrl+Win+arrows switch desktops but need a third key).
const DefaultChord = "Ctrl+Win"

// names are the keys a chord may hold, written as people say them. "Ctrl" is either Ctrl key; "RightCtrl" only the right.
// The codes are Windows' virtual keys; ponytail: the Mac's event tap maps its key codes onto them.
var names = map[string]Slot{
	"ctrl": {LCtrl, RCtrl}, "shift": {LShift, RShift}, "alt": {LAlt, RAlt}, "win": {LWin, RWin},
	"leftctrl": {LCtrl}, "rightctrl": {RCtrl}, "leftshift": {LShift}, "rightshift": {RShift},
	"leftalt": {LAlt}, "rightalt": {RAlt}, "leftwin": {LWin}, "rightwin": {RWin},
}

// Parse reads a chord written as "Ctrl+Win", "RightAlt" or "Ctrl+F9": modifiers and function keys, each at most once.
func Parse(chord string) ([]Slot, error) {
	var slots []Slot
	seen := map[string]bool{}
	for part := range strings.SplitSeq(chord, "+") {
		name := strings.ToLower(strings.TrimSpace(part))
		slot, ok := names[name]
		if !ok {
			n, err := strconv.Atoi(strings.TrimPrefix(name, "f"))
			if !strings.HasPrefix(name, "f") || err != nil || n < 1 || n > 24 {
				return nil, fmt.Errorf("dictation key %q: %q is not a key it can be (Ctrl, Shift, Alt, Win, their Left and Right forms, F1 to F24)", chord, strings.TrimSpace(part))
			}
			slot = Slot{Key(0x70 + n - 1)} // VK_F1 is 0x70
		}
		if seen[name] {
			return nil, fmt.Errorf("dictation key %q names %q twice", chord, strings.TrimSpace(part))
		}
		seen[name] = true
		slots = append(slots, slot)
	}
	return slots, nil
}
