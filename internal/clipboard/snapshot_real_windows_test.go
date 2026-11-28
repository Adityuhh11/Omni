package clipboard

import (
	"bytes"
	"runtime"
	"testing"
)

// Dictation's round trip on the real clipboard: a copy with text and HTML is saved, dictated text replaces it (marked
// private), and the copy comes back whole. The person's own clipboard is saved first and put back at the end.
func TestASnapshotSurvivesPastingDictatedTextThroughTheClipboard(t *testing.T) {
	own, err := Save()
	if err != nil {
		t.Skipf("clipboard busy: %v", err)
	}
	defer own.Restore()

	html := registerFormat("HTML Format")
	htmlData := []byte("Version:0.9\r\n<b>copied</b>\x00")
	if err := replace([]savedFormat{{id: cfUnicodeText, data: utf16z("copied")}, {id: html, data: htmlData}}); err != nil {
		t.Fatal(err)
	}
	snap, err := Save()
	if err != nil {
		t.Fatal(err)
	}
	if err := SetPrivateText("dictated words"); err != nil {
		t.Fatal(err)
	}
	if clip, err := (WindowsSource{}).Read(); err != nil || clip.Text != "dictated words" || !clip.Private {
		t.Fatalf("after SetPrivateText: %+v, %v; want the dictated text, marked private", clip, err)
	}
	if err := snap.Restore(); err != nil {
		t.Fatal(err)
	}
	if clip, err := (WindowsSource{}).Read(); err != nil || clip.Text != "copied" {
		t.Fatalf("after Restore: %+v, %v; want the copied text back", clip, err)
	}
	runtime.LockOSThread()
	if err := openClipboard(); err != nil {
		t.Fatal(err)
	}
	got, present, err := globalBytes(html, 1<<20)
	closeClipboard()
	runtime.UnlockOSThread()
	if err != nil || !present || !bytes.HasPrefix(got, htmlData) {
		t.Errorf("HTML after Restore: %q, %v, %v; want it back", got, present, err)
	}
}

func utf16z(s string) []byte {
	var b []byte
	for _, r := range s {
		b = append(b, byte(r), byte(r>>8))
	}
	return append(b, 0, 0)
}
