package palette

import (
	"fmt"
	"unicode/utf8"

	"omni/internal/rank"
)

const (
	dictationHistoryID    = "cmd:dictation-history"
	dictationHistoryTitle = "Dictation history"
	// dictationMinLength is the shortest text that offers the row: `di` is the start of too many things.
	dictationMinLength = 3
)

// dictationItems is the row that opens the dictation history, for text that starts or abbreviates its name.
func (s *Service) dictationItems(text string) []Item {
	if s.x.OpenDictationHistory == nil || utf8.RuneCountInString(text) < dictationMinLength || !rank.Match(text, dictationHistoryTitle).Strong {
		return nil
	}
	return []Item{{ID: dictationHistoryID, Kind: "cmd", Title: dictationHistoryTitle, Subtitle: "Dictation"}}
}

// doDictationHistory opens the history window and closes the bar; that is all the row can do.
func (s *Service) doDictationHistory(action string) error {
	if action != "open" {
		return fmt.Errorf("the dictation history row can only be opened, not %q", action)
	}
	if s.x.OpenDictationHistory == nil {
		return fmt.Errorf("the dictation history is not available")
	}
	s.dismiss() // the bar goes first, as for the notes: the window is built next and must be the one that gets the keyboard
	s.x.OpenDictationHistory()
	return nil
}
