package holdkey

import "testing"

// The real hook installs and comes off again. Pressing keys cannot be tested here: the hook ignores injected input, which
// is all a test can type.
func TestTheRealHookInstallsAndStops(t *testing.T) {
	stop, err := Hook([]Slot{{LCtrl, RCtrl}, {LWin, RWin}}, make(chan Event, 1))
	if err != nil {
		t.Fatal(err)
	}
	stop()
}
