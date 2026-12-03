package holdkey

import (
	"fmt"
	"strconv"
	"strings"
)

// DefaultChord is dictation's key when the person chose none: both modifiers sit under the left hand, and the pair is
// free on Windows (Win+H is Windows' own voice typing, Ctrl+Win+arrows switch desktops but need a third key).
const DefaultChord = "Ctrl+Win"

// modifiers are the modifier keys a chord may hold, written as people say them. "Ctrl" is either Ctrl key; "RightCtrl" only the right.
// The codes are Windows' virtual keys; ponytail: the Mac's event tap maps its key codes onto them.
var modifiers = map[string]Slot{
	"ctrl": {LCtrl, RCtrl}, "shift": {LShift, RShift}, "alt": {LAlt, RAlt}, "win": {LWin, RWin},
	"leftctrl": {LCtrl}, "rightctrl": {RCtrl}, "leftshift": {LShift}, "rightshift": {RShift},
	"leftalt": {LAlt}, "rightalt": {RAlt}, "leftwin": {LWin}, "rightwin": {RWin},
}

// quiet are the other keys that type nothing, so one may be dictation's key on its own.
var quiet = map[string]Key{"CapsLock": 0x14, "Pause": 0x13, "ScrollLock": 0x91, "Insert": 0x2D}

// keyNamed is a key that is not a modifier, and whether it types (a letter, a digit, Space).
func keyNamed(name string) (k Key, types, ok bool) {
	for q, k := range quiet {
		if strings.EqualFold(q, name) {
			return k, false, true
		}
	}
	switch {
	case name == "space":
		return 0x20, true, true
	case len(name) == 1 && name[0] >= 'a' && name[0] <= 'z':
		return Key('A' + name[0] - 'a'), true, true
	case len(name) == 1 && name[0] >= '0' && name[0] <= '9':
		return Key(name[0]), true, true
	case strings.HasPrefix(name, "f"):
		if n, err := strconv.Atoi(name[1:]); err == nil && n >= 1 && n <= 24 {
			return Key(0x70 + n - 1), false, true // VK_F1 is 0x70
		}
	}
	return 0, false, false
}

// Parse reads a chord written as "Ctrl+Win", "RightAlt", "Ctrl+F9" or "Ctrl+Shift+D", each key at most once. A key that types
// needs Ctrl, Alt or Win with it: held alone or with Shift, it would keep that letter from ever being typed.
func Parse(chord string) ([]Slot, error) {
	var slots []Slot
	seen := map[string]bool{}
	typing, guarded := false, false
	for part := range strings.SplitSeq(chord, "+") {
		name := strings.ToLower(strings.TrimSpace(part))
		slot, ok := modifiers[name]
		if ok {
			guarded = guarded || !strings.HasSuffix(name, "shift")
		} else {
			k, types, known := keyNamed(name)
			if !known {
				return nil, fmt.Errorf("dictation key %q: %q is not a key it can be (Ctrl, Shift, Alt, Win and their Left and Right forms, F1 to F24, Caps Lock, Pause, Scroll Lock, Insert, or a letter, digit or Space with Ctrl, Alt or Win)", chord, strings.TrimSpace(part))
			}
			slot, typing = Slot{k}, typing || types
		}
		if seen[name] {
			return nil, fmt.Errorf("dictation key %q names %q twice", chord, strings.TrimSpace(part))
		}
		seen[name] = true
		slots = append(slots, slot)
	}
	if typing && !guarded {
		return nil, fmt.Errorf("dictation key %q would stop that key typing: hold Ctrl, Alt or Win with it", chord)
	}
	return slots, nil
}
