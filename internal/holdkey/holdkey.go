// Package holdkey turns raw key presses into dictation's start, stop and cancel: hold the keys to talk and let go to stop,
// or tap them to talk hands-free until they are pressed again. Esc cancels.
//
// The logic is a state machine fed by a system keyboard hook (hook_windows.go). The hook must answer within the system's
// time limit or Windows silently removes it, so the machine only decides; dictation acts elsewhere.
package holdkey

import (
	"slices"
	"time"
)

// Key is a virtual-key code as the system's keyboard hook reports it, left and right modifiers apart.
type Key uint32

// Slot is one key of a chord: any of these keys fills it (both Ctrl keys, or only the right one).
type Slot []Key

// Event is what dictation must do after a key.
type Event int

const (
	None   Event = iota
	Start        // the chord went down: start recording
	Stop         // a hold ended, or a hands-free recording was stopped: transcribe
	Cancel       // Esc, or the chord turned out to be part of another shortcut: drop the recording
)

// Result is the machine's answer to one key.
type Result struct {
	Event Event
	// Swallow keeps the key from the program in front: a chord key that is not a modifier, and Esc while recording.
	Swallow bool
	// Mask asks the hook to hide this modifier's release (Win would open Start, Alt would focus a menu bar).
	Mask bool
}

// TapMax is the longest press that counts as a tap, which starts hands-free recording instead of ending it.
// ponytail: fixed, make it a setting if people's taps are slower.
const TapMax = 300 * time.Millisecond

type state int

const (
	idle        state = iota
	pressed           // chord down, recording; hold or tap not yet known
	handsFree         // tapped: recording until the chord is pressed again
	waitRelease       // done or cancelled: ignore the chord until all its keys are up
)

// Machine is not safe for concurrent use; the hook calls it from one thread.
type Machine struct {
	chord     []Slot
	held      map[Key]bool
	swallowed map[Key]bool
	state     state
	pressedAt time.Time
	engaged   bool // the machine acted during this press of the chord

	// IsDown, when set, says whether a key is down as the system sees it, not counting the key being fed (the hook's
	// GetAsyncKeyState). The hook sees nothing while the secure desktop has the keyboard (Win+L, Ctrl+Alt+Del, an elevation
	// prompt), so a release made there never arrives, and a key counted as held for ever keeps the chord from starting.
	IsDown func(Key) bool
}

// New returns a machine for the chord, every slot of which must be held at once.
func New(chord []Slot) *Machine {
	return &Machine{chord: chord, held: map[Key]bool{}, swallowed: map[Key]bool{}}
}

// Esc is VK_ESCAPE.
const Esc Key = 0x1B

// Key feeds one key event to the machine.
func (m *Machine) Key(k Key, down bool, now time.Time) Result {
	if !down {
		return m.up(k, now)
	}
	m.forgetReleased()
	if m.held[k] { // auto-repeat
		return Result{Swallow: m.swallowed[k]}
	}
	m.held[k] = true
	r := m.down(k, now)
	m.swallowed[k] = r.Swallow
	return r
}

func (m *Machine) down(k Key, now time.Time) Result {
	inChord := m.inChord(k)
	switch m.state {
	case idle:
		if m.chordExactlyHeld() {
			m.state, m.pressedAt, m.engaged = pressed, now, true
			return Result{Event: Start, Swallow: !isModifier(k)}
		}
	case pressed:
		if !inChord { // Ctrl+Win+D and the like: the person meant another shortcut
			m.state = waitRelease
			return Result{Event: Cancel, Swallow: k == Esc}
		}
	case handsFree:
		if k == Esc {
			m.state = waitRelease
			return Result{Event: Cancel, Swallow: true}
		}
		if m.chordExactlyHeld() {
			m.state, m.engaged = waitRelease, true
			return Result{Event: Stop, Swallow: !isModifier(k)}
		}
	case waitRelease:
		return Result{Swallow: inChord && !isModifier(k)}
	}
	return Result{}
}

func (m *Machine) up(k Key, now time.Time) Result {
	r := Result{Swallow: m.swallowed[k], Mask: m.engaged && maskable(k) && m.inChord(k)}
	delete(m.held, k)
	delete(m.swallowed, k)
	if !m.inChord(k) {
		return r
	}
	switch m.state {
	case pressed:
		if now.Sub(m.pressedAt) < TapMax {
			m.state = handsFree
		} else {
			m.state = waitRelease
			r.Event = Stop
		}
	}
	if m.state == waitRelease && !m.anyChordHeld() {
		m.state = idle
	}
	if !m.anyChordHeld() {
		m.engaged = false
	}
	return r
}

// forgetReleased drops the keys counted as held that the system says are up: their release happened out of the hook's sight.
// The key being pressed counts too, as the system has not seen it yet: held and up is a fresh press, held and down a repeat.
func (m *Machine) forgetReleased() {
	if m.IsDown == nil {
		return
	}
	for k := range m.held {
		if !m.IsDown(k) {
			delete(m.held, k)
			delete(m.swallowed, k)
		}
	}
	if !m.anyChordHeld() {
		m.engaged = false
		if m.state == waitRelease {
			m.state = idle
		}
		// A hold whose release went unseen is still recording: the next press and release of the chord stop it, as a hold.
	}
}

func (m *Machine) inChord(k Key) bool {
	for _, s := range m.chord {
		if slices.Contains(s, k) {
			return true
		}
	}
	return false
}

// chordExactlyHeld is every slot filled and nothing else down, so Ctrl+Win+Shift does not start Ctrl+Win.
func (m *Machine) chordExactlyHeld() bool {
	for _, s := range m.chord {
		filled := false
		for _, c := range s {
			filled = filled || m.held[c]
		}
		if !filled {
			return false
		}
	}
	for k := range m.held {
		if !m.inChord(k) {
			return false
		}
	}
	return len(m.chord) > 0
}

func (m *Machine) anyChordHeld() bool {
	for k := range m.held {
		if m.inChord(k) {
			return true
		}
	}
	return false
}

// Modifier keys, left and right.
const (
	LShift, RShift Key = 0xA0, 0xA1
	LCtrl, RCtrl   Key = 0xA2, 0xA3
	LAlt, RAlt     Key = 0xA4, 0xA5
	LWin, RWin     Key = 0x5B, 0x5C
)

func isModifier(k Key) bool {
	return (k >= LShift && k <= RAlt) || k == LWin || k == RWin
}

func maskable(k Key) bool { return k == LWin || k == RWin || k == LAlt || k == RAlt }
