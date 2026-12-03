package dictation

import "errors"

// HistoryService is bound to the dictation history window: search, delete one, clear all.
type HistoryService struct {
	// History is the open history, or nil when it could not be opened.
	History func() *History
}

// searchLimit is the most rows the window lists; a search narrows it.
const searchLimit = 300

var errNoHistory = errors.New("the dictation history could not be opened")

// Search lists dictations, newest first, matching every word of query (all of them for an empty one).
func (s *HistoryService) Search(query string) ([]Entry, error) {
	h := s.History()
	if h == nil {
		return nil, errNoHistory
	}
	return h.Search(query, searchLimit)
}

// Delete removes one dictation.
func (s *HistoryService) Delete(id int64) error {
	h := s.History()
	if h == nil {
		return errNoHistory
	}
	return h.Delete(id)
}

// Clear removes every dictation.
func (s *HistoryService) Clear() error {
	h := s.History()
	if h == nil {
		return errNoHistory
	}
	return h.Clear()
}
