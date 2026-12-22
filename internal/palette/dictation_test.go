package palette

import "testing"

func TestDictationHistoryRowOpensTheWindow(t *testing.T) {
	s, dismissed := newService(t)
	opened := 0
	With(s, Extras{OpenDictationHistory: func() { opened++ }})

	for _, typed := range []string{"dictation", "dict", "dictation hist"} {
		found := false
		for _, item := range s.Query(typed, ModeAll).Items {
			found = found || item.ID == dictationHistoryID
		}
		if !found {
			t.Errorf("%q did not offer the dictation history", typed)
		}
	}
	for _, typed := range []string{"di", "clipboard"} {
		for _, item := range s.Query(typed, ModeAll).Items {
			if item.ID == dictationHistoryID {
				t.Errorf("%q offered the dictation history", typed)
			}
		}
	}
	if err := s.Do(dictationHistoryID, "open", "dict"); err != nil || opened != 1 || *dismissed != 1 {
		t.Errorf("opened %d, dismissed %d, err %v", opened, *dismissed, err)
	}
	if err := s.Do(dictationHistoryID, "reveal", "dict"); err == nil {
		t.Error("an action other than open was accepted")
	}

	With(s, Extras{})
	for _, item := range s.Query("dictation", ModeAll).Items {
		if item.ID == dictationHistoryID {
			t.Error("the row was offered where nothing can open the window")
		}
	}
}
