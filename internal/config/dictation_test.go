package config

import (
	"strings"
	"testing"
)

func TestDictationSettingsAreChecked(t *testing.T) {
	for _, tc := range []struct {
		name string
		set  func(*Dictation)
		want string // in the error; empty for none
	}{
		{"the defaults", func(*Dictation) {}, ""},
		{"a key of its own", func(d *Dictation) { d.Key = "RightAlt" }, ""},
		{"an unknown model", func(d *Dictation) { d.Model = "gpt-voice" }, "dictation model"},
		{"an unknown device", func(d *Dictation) { d.Device = "npu" }, "dictation device"},
		{"a key that cannot be held", func(d *Dictation) { d.Key = "Ctrl+;" }, "dictation key"},
		{"a key that would stop a letter typing", func(d *Dictation) { d.Key = "Shift+D" }, "dictation key"},
		{"a combination of its own", func(d *Dictation) { d.Key = "Ctrl+Shift+D" }, ""},
		{"history kept too long", func(d *Dictation) { d.HistoryDays = 400 }, "history_days"},
		{"an unload time not offered", func(d *Dictation) { d.UnloadAfterMinutes = 7 }, "unload_after_minutes"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := Default()
			tc.set(&c.Dictation)
			err := c.Validate()
			if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Errorf("got %v, want an error with %q", err, tc.want)
			}
		})
	}
}
