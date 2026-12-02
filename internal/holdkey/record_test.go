package holdkey

import "testing"

type press struct {
	k    Key
	down bool
}

func TestTheRecorderNamesWhatWasHeldTogether(t *testing.T) {
	const d, f9 Key = 'D', 0x78
	for _, tc := range []struct {
		name  string
		keys  []press
		chord string
	}{
		{"a modifier alone keeps its side", []press{{RCtrl, true}, {RCtrl, false}}, "RightCtrl"},
		{"modifiers together are either side", []press{{LWin, true}, {LCtrl, true}, {LCtrl, false}, {LWin, false}}, "Ctrl+Win"},
		{"a combination, let go in any order", []press{{LCtrl, true}, {RShift, true}, {d, true}, {LCtrl, false}, {d, false}, {RShift, false}}, "Ctrl+Shift+D"},
		{"a function key", []press{{f9, true}, {f9, false}}, "F9"},
		{"both Ctrl keys are one Ctrl", []press{{LCtrl, true}, {RCtrl, true}, {d, true}, {d, false}, {LCtrl, false}, {RCtrl, false}}, "Ctrl+D"},
		{"Esc cancels", []press{{LCtrl, true}, {Esc, true}}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var r Recorder
			done := false
			for _, p := range tc.keys {
				_, done = r.Key(p.k, p.down)
			}
			got, err := r.Chord()
			if !done || err != nil || got != tc.chord {
				t.Errorf("done %v, chord %q, %v; want %q", done, got, err, tc.chord)
			}
			if got != "" {
				if _, err := Parse(got); err != nil {
					t.Errorf("Parse cannot read what the recorder wrote: %v", err)
				}
			}
		})
	}
}

// The Enter that pressed the settings' button is let go after the recorder starts listening: that release must reach the
// window, or Windows would think Enter is held for ever.
func TestAReleaseThatBeganBeforeListeningIsLetThrough(t *testing.T) {
	var r Recorder
	if swallow, done := r.Key(0x0D, false); swallow || done {
		t.Errorf("swallow %v, done %v; want the release let through and the recording going on", swallow, done)
	}
	if swallow, _ := r.Key(RAlt, true); !swallow {
		t.Error("a key pressed while listening reached the program in front")
	}
}

func TestAKeyWithNoNameIsRefused(t *testing.T) {
	var r Recorder
	r.Key(LCtrl, true)
	r.Key(0xBA, true) // the ; key
	if _, err := r.Chord(); err == nil {
		t.Error("recorded a key Parse cannot read")
	}
}
