package focus

import "testing"

// The real window in front: whatever runs the test has one, and it is a program.
func TestLookNamesTheProgramInFront(t *testing.T) {
	w, err := Look()
	if err != nil {
		t.Skipf("no window in front to read: %v", err)
	}
	if w.App == "" {
		t.Errorf("got %+v, want the program's name", w)
	}
	t.Logf("in front: %+v", w)
}
