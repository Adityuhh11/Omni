package holdkey

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Recorder turns the keys pressed while the settings listen for a new dictation key into its chord: every key held together
// in one gesture, taken when the last of them is let go. Not safe for concurrent use; the hook calls it from one thread.
type Recorder struct {
	held, all map[Key]bool
	done      bool
}

// Key feeds one key. swallow keeps it from the programs (only a key whose press the recorder saw, so a release that began
// before it listened still arrives); done ends the recording. Esc alone ends it with no chord.
func (r *Recorder) Key(k Key, down bool) (swallow, done bool) {
	if r.held == nil {
		r.held, r.all = map[Key]bool{}, map[Key]bool{}
	}
	if r.done {
		return false, true
	}
	if !down {
		if !r.held[k] {
			return false, false
		}
		delete(r.held, k)
		r.done = len(r.held) == 0
		return true, r.done
	}
	if k == Esc {
		clear(r.all)
		r.done = true
		return true, true
	}
	r.held[k], r.all[k] = true, true
	return true, false
}

// ErrNoName is a key pressed while recording that cannot be part of dictation's key (a punctuation key, an arrow); its text is
// written for the person.
var ErrNoName = errors.New("that key cannot be part of dictation's key: use Ctrl, Shift, Alt, Win, a function key, or Ctrl, Alt or Win with a letter, digit or Space")

// Chord is the chord recorded, "" after Esc. A modifier pressed alone keeps its side ("RightCtrl"); with other keys it is
// either side ("Ctrl+Win"), as people mean when they press a combination.
func (r *Recorder) Chord() (string, error) {
	if len(r.all) == 0 {
		return "", nil
	}
	if len(r.all) == 1 {
		for k := range r.all {
			if side, ok := sided[k]; ok {
				return side, nil
			}
		}
	}
	var mods, keys []string
	for k := range r.all {
		if m, ok := generic[k]; ok {
			if !slices.Contains(mods, m) {
				mods = append(mods, m)
			}
			continue
		}
		name, ok := keyName(k)
		if !ok {
			return "", ErrNoName
		}
		keys = append(keys, name)
	}
	order := []string{"Ctrl", "Shift", "Alt", "Win"}
	slices.SortFunc(mods, func(a, b string) int { return slices.Index(order, a) - slices.Index(order, b) })
	slices.Sort(keys)
	return strings.Join(append(mods, keys...), "+"), nil
}

var generic = map[Key]string{LCtrl: "Ctrl", RCtrl: "Ctrl", LShift: "Shift", RShift: "Shift", LAlt: "Alt", RAlt: "Alt", LWin: "Win", RWin: "Win"}

var sided = map[Key]string{
	LCtrl: "LeftCtrl", RCtrl: "RightCtrl", LShift: "LeftShift", RShift: "RightShift",
	LAlt: "LeftAlt", RAlt: "RightAlt", LWin: "LeftWin", RWin: "RightWin",
}

// keyName is the name Parse reads for a key that is not a modifier.
func keyName(k Key) (string, bool) {
	switch {
	case k >= 'A' && k <= 'Z', k >= '0' && k <= '9':
		return string(rune(k)), true
	case k == 0x20:
		return "Space", true
	case k >= 0x70 && k <= 0x87:
		return fmt.Sprintf("F%d", k-0x70+1), true
	}
	for name, q := range quiet {
		if q == k {
			return name, true
		}
	}
	return "", false
}
