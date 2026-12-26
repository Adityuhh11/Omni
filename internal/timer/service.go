package timer

import "time"

// Service is the timer as its window uses it; its exported methods become TypeScript functions. The window asks for the
// state a few times a second and shows it; everything else is a button.
type Service struct{ t *Timer }

// NewService returns the service of t.
func NewService(t *Timer) *Service { return &Service{t: t} }

// Choices is what the window that sets a timer offers: the quick lengths and a pomodoro's, in minutes.
type Choices struct {
	Presets                      []int
	Focus, ShortBreak, LongBreak int
	Rounds                       int
}

// Choices are the lengths as the settings have them now.
func (s *Service) Choices() Choices {
	c := s.t.Settings()
	return Choices{Presets: c.PresetMinutes, Focus: c.FocusMinutes, ShortBreak: c.ShortBreakMinutes, LongBreak: c.LongBreakMinutes, Rounds: c.Rounds}
}

// Start begins a countdown of this many seconds, replacing any timer there was; none for zero or less.
func (s *Service) Start(seconds int, label string) {
	s.t.Start(time.Duration(seconds)*time.Second, label)
}

// StartFocus begins one focus period of this many seconds, which keeps the listed sites and apps away.
func (s *Service) StartFocus(seconds int) { s.t.StartFocus(time.Duration(seconds) * time.Second) }

// StartPomodoro begins a pomodoro with the lengths of Choices.
func (s *Service) StartPomodoro() { s.t.StartPomodoro() }

// State is the timer now.
func (s *Service) State() State { return s.t.State() }

// Pause stops the clock of the running period.
func (s *Service) Pause() { s.t.Pause() }

// Resume continues a paused period.
func (s *Service) Resume() { s.t.Resume() }

// Stop ends the timer and closes its window.
func (s *Service) Stop() { s.t.Stop() }

// Skip starts the next period of a pomodoro; on a plain timer it ends it.
func (s *Service) Skip() { s.t.Skip() }
