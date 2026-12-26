package palette

import (
	"strings"
	"testing"
	"time"

	"omni/internal/config"
	"omni/internal/timer"
)

type fakeTimer struct {
	state   timer.State
	calls   []string
	presets []int         // the quick timers of the settings; the defaults when nil
	block   *config.Timer // what blocking the settings say, when set
}

func (f *fakeTimer) Start(d time.Duration, label string) {
	f.calls = append(f.calls, "start "+d.String()+" "+label)
}
func (f *fakeTimer) StartPomodoro()             { f.calls = append(f.calls, "pomodoro") }
func (f *fakeTimer) StartFocus(d time.Duration) { f.calls = append(f.calls, "focus "+d.String()) }
func (f *fakeTimer) Pause()                     { f.calls = append(f.calls, "pause") }
func (f *fakeTimer) Resume()                    { f.calls = append(f.calls, "resume") }
func (f *fakeTimer) Stop()                      { f.calls = append(f.calls, "stop") }
func (f *fakeTimer) Skip()                      { f.calls = append(f.calls, "skip") }
func (f *fakeTimer) State() timer.State         { return f.state }
func (f *fakeTimer) Settings() config.Timer {
	c := config.Default().Timer
	if f.presets != nil {
		c.PresetMinutes = f.presets
	}
	if f.block != nil {
		c.Block, c.BlockSites, c.BlockApps = f.block.Block, f.block.BlockSites, f.block.BlockApps
	}
	return c
}

func timerService(t *testing.T) (*Service, *fakeTimer, *int) {
	t.Helper()
	s, dismissed := newService(t, "Focus Keeper")
	ft := &fakeTimer{}
	With(s, Extras{Timer: ft, OpenTimer: func() {}})
	return s, ft, dismissed
}

// ids lists the timer rows of an answer (the web search row is always there as well).
func ids(a Answer) []string {
	var out []string
	for _, item := range a.Items {
		if item.Kind == "timer" {
			out = append(out, item.ID)
		}
	}
	return out
}

func TestTimerWithATimeOffersToStartIt(t *testing.T) {
	s, _, _ := timerService(t)
	tests := []struct{ text, id, title string }{
		{"timer 25", "timer:start:1500:", "Start a 25-minute timer"},
		{"timer 90s", "timer:start:90:", "Start a 90-second timer"},
		{"timer 1h30", "timer:start:5400:", "Start a 1 h 30 min timer"},
		{"timer 2h", "timer:start:7200:", "Start a 2-hour timer"},
		{"Timer 10m tea", "timer:start:600:tea", "Start a 10-minute timer: tea"},
		{"countdown 5", "timer:start:300:", "Start a 5-minute timer"},
		{"timer 2m30", "timer:start:150:", "Start a 2 min 30 s timer"},
	}
	for _, tt := range tests {
		items := s.Query(tt.text, ModeAll).Items
		if len(items) == 0 || items[0].ID != tt.id || items[0].Title != tt.title {
			t.Errorf("%q gave %+v, want first row %s %q", tt.text, items, tt.id, tt.title)
		}
	}
}

func TestPomodoroWordsOfferAPomodoroWithTheConfiguredLengths(t *testing.T) {
	s, _, _ := timerService(t)
	for _, text := range []string{"pomodoro", "pomo"} {
		items := s.Query(text, ModeAll).Items
		if len(items) == 0 || items[0].ID != "timer:pomodoro" || !strings.Contains(items[0].Title, "25 min focus, 5 min break") {
			t.Errorf("%q gave %+v", text, items)
		}
	}
}

func TestPlainTimerOffersPresetsWhenNothingRunsAndControlsWhenSomethingDoes(t *testing.T) {
	s, ft, _ := timerService(t)
	got := strings.Join(ids(s.Query("timer", ModeAll)), " ")
	if got != "timer:set timer:pomodoro timer:start:300: timer:start:600: timer:start:1500: timer:start:2700:" {
		t.Errorf("idle rows = %s", got)
	}
	ft.state = timer.State{Active: true, Running: true, Phase: timer.Focus, Next: "Short break"}
	if got := strings.Join(ids(s.Query("timer", ModeAll)), " "); got != "timer:pause timer:stop timer:skip" {
		t.Errorf("running rows = %s", got)
	}
	ft.state = timer.State{Active: true, Paused: true, Phase: timer.Countdown}
	if got := strings.Join(ids(s.Query("timer", ModeAll)), " "); got != "timer:resume timer:stop" {
		t.Errorf("paused rows = %s", got)
	}
	ft.state = timer.State{Active: true, Finished: true, Phase: timer.Focus, Next: "Short break"}
	if got := strings.Join(ids(s.Query("timer", ModeAll)), " "); got != "timer:stop timer:skip" {
		t.Errorf("finished rows = %s", got)
	}
}

func TestThePresetsAreTheOnesInTheSettingsAndTheFirstSaysYouCanTypeYourOwn(t *testing.T) {
	s, ft, _ := timerService(t)
	ft.presets = []int{7, 90}
	items := s.Query("timer", ModeAll).Items
	var rows []Item
	for _, item := range items {
		if strings.HasPrefix(item.ID, "timer:start:") {
			rows = append(rows, item)
		}
	}
	if len(rows) != 2 || rows[0].ID != "timer:start:420:" || rows[1].ID != "timer:start:5400:" {
		t.Fatalf("preset rows = %+v", rows)
	}
	if !strings.Contains(rows[0].Subtitle, "type your own") || strings.Contains(rows[1].Subtitle, "type your own") {
		t.Errorf("the hint belongs on the first row only: %q, %q", rows[0].Subtitle, rows[1].Subtitle)
	}
}

func TestOrdinaryWordsAndOtherModesGetNoTimerRows(t *testing.T) {
	s, _, _ := timerService(t)
	for _, text := range []string{"time", "tim", "timers", "my timer 5", "focused", "focus abc", "timer abc", "timer 0", "timer 99h", "pomodoro 5"} {
		for _, id := range ids(s.Query(text, ModeAll)) {
			if strings.HasPrefix(id, "timer:") {
				t.Errorf("%q offered %s", text, id)
			}
		}
	}
	for _, id := range ids(s.Query("timer 5", ModeApps)) {
		if strings.HasPrefix(id, "timer:") {
			t.Errorf("the Apps mode offered %s", id)
		}
	}
}

func TestChoosingATimerRowDoesItAndClosesTheBar(t *testing.T) {
	s, ft, dismissed := timerService(t)
	opened := 0
	s.x.OpenTimer = func() { opened++ }
	if err := s.Do("timer:set", "open", ""); err != nil || opened != 1 || *dismissed != 1 {
		t.Fatalf("setting a timer: %v, opened %d, dismissed %d", err, opened, *dismissed)
	}
	*dismissed = 0
	for _, id := range []string{"timer:start:600:tea", "timer:pomodoro", "timer:pause", "timer:resume", "timer:skip", "timer:stop"} {
		if err := s.Do(id, "open", ""); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
	}
	want := "start 10m0s tea|pomodoro|pause|resume|skip|stop"
	if got := strings.Join(ft.calls, "|"); got != want || *dismissed != 6 {
		t.Errorf("calls %q (dismissed %d), want %q", got, *dismissed, want)
	}
	for _, bad := range []string{"timer:start:abc:", "timer:start:-5:", "timer:what"} {
		if err := s.Do(bad, "open", ""); err == nil {
			t.Errorf("%s was run", bad)
		}
	}
	if err := s.Do("timer:stop", "reveal", ""); err == nil {
		t.Error("a timer row can only be opened")
	}
}

func TestWithoutATimerTheBarSaysSoWhenAskedToRunOne(t *testing.T) {
	s, _ := newService(t)
	if got := ids(s.Query("timer 5", ModeAll)); len(got) != 0 {
		t.Errorf("rows without a timer: %v", got)
	}
	if err := s.Do("timer:stop", "open", ""); err == nil {
		t.Error("no timer, no error")
	}
}

func TestFocusStartsOneFocusPeriodAndSaysWhatItBlocks(t *testing.T) {
	s, ft, dismissed := timerService(t)
	a := s.Query("focus", ModeAll)
	if got := strings.Join(ids(a), " "); got != "timer:focus:1500 timer:pomodoro" {
		t.Fatalf("focus offers %s", got)
	}
	if sub := a.Items[0].Subtitle; !strings.Contains(sub, "nothing is blocked") {
		t.Errorf("with blocking off the row says %q", sub)
	}
	if got := kinds(a); !strings.Contains(got, "app") {
		t.Errorf("the focus rows pushed out the app named Focus Keeper: %s", got)
	}
	ft.block = &config.Timer{Block: true, BlockSites: []string{"youtube.com", "x.com"}, BlockApps: []string{"discord.exe"}}
	a = s.Query("focus 50", ModeAll)
	if len(a.Items) == 0 || a.Items[0].ID != "timer:focus:3000" || a.Items[0].Title != "Start a 50-minute focus" || a.Items[0].Subtitle != "Focus · blocks 2 sites and 1 app" {
		t.Fatalf("focus 50 = %+v", a.Items)
	}
	if err := s.Do("timer:focus:3000", "open", "focus 50"); err != nil || len(ft.calls) != 1 || ft.calls[0] != "focus 50m0s" || *dismissed != 1 {
		t.Errorf("calls %v, err %v, dismissed %d", ft.calls, err, *dismissed)
	}
	if err := s.Do("timer:focus:x", "open", ""); err == nil {
		t.Error("a nonsense length started a focus")
	}
}
