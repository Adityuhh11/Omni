package asr

import (
	"os"
	"path"
	"path/filepath"
)

// Layout is the folder dictation's runtime and models live in: <data>\dictation.
type Layout struct{ Root string }

// Lib is the folder transcribe.cpp is unpacked into.
func (l Layout) Lib() string { return filepath.Join(l.Root, "transcribe") }

// ModelFile is where the model is kept.
func (l Layout) ModelFile(c Choice) string {
	return filepath.Join(l.Root, "models", path.Base(c.File.URL))
}

// Installed reports whether the runtime and the model are both there. A download is renamed to its real name only once
// checked, so a file under it is whole.
func (l Layout) Installed(c Choice) bool {
	for _, p := range []string{filepath.Join(l.Lib(), libName), l.ModelFile(c)} {
		if _, err := os.Stat(p); err != nil {
			return false
		}
	}
	return true
}
