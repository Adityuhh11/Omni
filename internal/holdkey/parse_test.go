package holdkey

import (
	"reflect"
	"strings"
	"testing"
)

func TestChordsAreReadAsPeopleWriteThem(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want []Slot
		bad  bool
	}{
		{in: "Ctrl+Win", want: []Slot{{LCtrl, RCtrl}, {LWin, RWin}}},
		{in: " rightalt ", want: []Slot{{RAlt}}},
		{in: "Ctrl+F9", want: []Slot{{LCtrl, RCtrl}, {0x78}}},
		{in: "F24", want: []Slot{{0x87}}},
		{in: "Ctrl+Shift+d", want: []Slot{{LCtrl, RCtrl}, {LShift, RShift}, {'D'}}},
		{in: "Win+Space", want: []Slot{{LWin, RWin}, {0x20}}},
		{in: "Alt+7", want: []Slot{{LAlt, RAlt}, {'7'}}},
		{in: "capslock", want: []Slot{{0x14}}},
		{in: "Pause", want: []Slot{{0x13}}},
		{in: "", bad: true},
		{in: "Ctrl+", bad: true},
		{in: "Ctrl+Esc", bad: true},
		{in: "F25", bad: true},
		{in: "F0", bad: true},
		{in: "Fn", bad: true},
		{in: "Ctrl+ctrl", bad: true},
	} {
		got, err := Parse(tc.in)
		if tc.bad {
			if err == nil {
				t.Errorf("Parse(%q) = %v, want an error", tc.in, got)
			}
			continue
		}
		if err != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("Parse(%q) = %v, %v; want %v", tc.in, got, err, tc.want)
		}
	}
}

func TestTheDefaultChordParses(t *testing.T) {
	if _, err := Parse(DefaultChord); err != nil {
		t.Fatal(err)
	}
}

// Held alone or with Shift, a letter, digit or Space would never type again while dictation is on.
func TestAKeyThatTypesNeedsCtrlAltOrWin(t *testing.T) {
	for _, chord := range []string{"D", "Shift+D", "RightShift+7", "Space"} {
		if _, err := Parse(chord); err == nil || !strings.Contains(err.Error(), "stop that key typing") {
			t.Errorf("Parse(%q) = %v, want it refused as a key that types", chord, err)
		}
	}
}
