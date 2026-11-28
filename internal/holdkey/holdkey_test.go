package holdkey

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

const keyD, keyF9 Key = 0x44, 0x78

var (
	ctrlWin = []Slot{{LCtrl, RCtrl}, {LWin, RWin}}
	f9      = []Slot{{keyF9}}
)

// step is one key: "+" down or "-" up, the key, and how long after the previous step it happens.
type step struct {
	down  bool
	k     Key
	after time.Duration
}

func dn(k Key, after time.Duration) step { return step{true, k, after} }
func up(k Key, after time.Duration) step { return step{false, k, after} }

// run feeds the steps and writes each result that is not plain: the event, and s (swallowed) or m (masked).
func run(chord []Slot, steps []step) string {
	m := New(chord)
	now := time.Unix(0, 0)
	var out []string
	for _, s := range steps {
		now = now.Add(s.after)
		r := m.Key(s.k, s.down, now)
		word := map[Event]string{None: "", Start: "start", Stop: "stop", Cancel: "cancel"}[r.Event]
		if r.Swallow {
			word += "/s"
		}
		if r.Mask {
			word += "/m"
		}
		if word == "" {
			word = "."
		}
		out = append(out, word)
	}
	return strings.Join(out, " ")
}

func TestTheChordStartsStopsAndCancelsDictation(t *testing.T) {
	ms := time.Millisecond
	for _, tc := range []struct {
		name  string
		chord []Slot
		steps []step
		want  string
	}{
		{"a hold records until the keys are let go, and Win's release is masked so Start stays shut", ctrlWin,
			[]step{dn(LCtrl, 0), dn(LWin, 10*ms), up(LWin, 2000*ms), up(LCtrl, 10*ms)},
			". start stop/m ."},
		{"either Ctrl and either Win fill the chord, in either order", ctrlWin,
			[]step{dn(RWin, 0), dn(RCtrl, 10*ms), up(RCtrl, 900*ms), up(RWin, 10*ms)},
			". start stop /m"},
		{"a tap starts hands-free recording, and the next press stops it", ctrlWin,
			[]step{dn(LCtrl, 0), dn(LWin, 10*ms), up(LWin, 100*ms), up(LCtrl, 10*ms),
				dn(LCtrl, 5000*ms), dn(LWin, 10*ms), up(LWin, 100*ms), up(LCtrl, 10*ms)},
			". start /m . . stop /m ."},
		{"Esc cancels hands-free recording and never reaches the program", ctrlWin,
			[]step{dn(LCtrl, 0), dn(LWin, 10*ms), up(LWin, 100*ms), up(LCtrl, 10*ms), dn(Esc, 3000*ms), up(Esc, 50*ms)},
			". start /m . cancel/s /s"},
		{"Esc during a hold cancels too", ctrlWin,
			[]step{dn(LCtrl, 0), dn(LWin, 10*ms), dn(Esc, 800*ms), up(Esc, 50*ms), up(LWin, 50*ms), up(LCtrl, 10*ms)},
			". start cancel/s /s /m ."},
		{"Ctrl+Win+D is the person's shortcut: cancel, let D through, and do not start again while the chord is held", ctrlWin,
			[]step{dn(LCtrl, 0), dn(LWin, 10*ms), dn(keyD, 50*ms), up(keyD, 50*ms), up(LWin, 50*ms), up(LCtrl, 10*ms)},
			". start cancel . /m ."},
		{"an extra key held first means another shortcut: no start", ctrlWin,
			[]step{dn(LShift, 0), dn(LCtrl, 10*ms), dn(LWin, 10*ms), up(LWin, 900*ms), up(LCtrl, 10*ms), up(LShift, 10*ms)},
			". . . . . ."},
		{"Ctrl alone does nothing", ctrlWin,
			[]step{dn(LCtrl, 0), up(LCtrl, 500*ms)},
			". ."},
		{"a key that is not a modifier is swallowed for the whole press, repeats included", f9,
			[]step{dn(keyF9, 0), dn(keyF9, 30*ms), dn(keyF9, 30*ms), up(keyF9, 900*ms)},
			"start/s /s /s stop/s"},
		{"a hold exactly at the tap limit is a hold", f9,
			[]step{dn(keyF9, 0), up(keyF9, TapMax)},
			"start/s stop/s"},
		{"the machine is ready again after a hold", f9,
			[]step{dn(keyF9, 0), up(keyF9, 900*ms), dn(keyF9, 500*ms), up(keyF9, 900*ms)},
			"start/s stop/s start/s stop/s"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := run(tc.chord, tc.steps); got != tc.want {
				t.Errorf("\n got %s\nwant %s", got, tc.want)
			}
		})
	}
}

func TestAnEmptyChordNeverStarts(t *testing.T) {
	if got := run(nil, []step{dn(keyF9, 0), up(keyF9, time.Second)}); got != ". ." {
		t.Error(fmt.Sprint("got ", got))
	}
}
