package holdkey

import (
	"reflect"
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
		{in: "", bad: true},
		{in: "Ctrl+", bad: true},
		{in: "Ctrl+A", bad: true},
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
