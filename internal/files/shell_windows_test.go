package files

import "testing"

// Explorer reads /select only when the switch is outside the quotes; Go's own quoting wraps the whole argument
// when the path has a space, and Explorer then opens its default folder instead.
func TestRevealKeepsTheSelectSwitchOutsideTheQuotes(t *testing.T) {
	cmd := revealCommand(`C:\Users\me\OneDrive\Documents\My Letter.pdf`)
	want := `explorer.exe /select,"C:\Users\me\OneDrive\Documents\My Letter.pdf"`
	if cmd.SysProcAttr == nil || cmd.SysProcAttr.CmdLine != want {
		t.Fatalf("command line %+v, want %s", cmd.SysProcAttr, want)
	}
}
