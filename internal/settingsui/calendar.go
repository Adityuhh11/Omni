package settingsui

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	"omni/internal/calendar"
	"omni/internal/config"
	"omni/internal/problem"
	"omni/internal/settings"
)

// The calendar page: the calendars shown in the calendar window, each a subscription address kept in the credential store.

// CalendarOptions are the parts of the program the page needs; main supplies them.
type CalendarOptions struct {
	Store    *settings.Store
	Calendar *calendar.Calendar
	// SetAddress and DeleteAddress keep a feed's address in the credential store (secrets, under "calendar-<id>").
	SetAddress    func(id, address string) error
	DeleteAddress func(id string) error
	// Open shows the calendar window.
	Open func()
	// SaveFile asks where to save a file, suggesting name; "" when the person cancels.
	SaveFile func(name string) (string, error)
}

// Calendar is bound to the calendar page of the settings window. Methods that change something return the reason they were
// refused, or "" when it worked.
type Calendar struct{ o CalendarOptions }

// NewCalendar returns the page's service.
func NewCalendar(o CalendarOptions) *Calendar { return &Calendar{o: o} }

// CalendarFeedView is one calendar as the page lists it.
type CalendarFeedView struct {
	ID, Name string
	// Synced is when it was last fetched, as the page says it ("3 minutes ago" is the page's to write); empty if never.
	Synced string
	Events int
	Error  string
}

// View lists the calendars.
func (c *Calendar) View() []CalendarFeedView {
	var out []CalendarFeedView
	for _, st := range c.o.Calendar.Statuses() {
		v := CalendarFeedView{ID: st.ID, Name: st.Name, Events: st.Events, Error: st.Error}
		if !st.Synced.IsZero() {
			v.Synced = st.Synced.Format(time.RFC3339)
		}
		out = append(out, v)
	}
	return out
}

// Add adds a calendar by its subscription address and fetches it at once.
func (c *Calendar) Add(name, address string) string {
	name, address = strings.TrimSpace(name), calendar.WebAddress(address)
	if name == "" {
		return "give the calendar a name"
	}
	if u, err := url.Parse(address); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return "that is not a calendar address: it starts with https:// or webcal://"
	}
	id, err := newID()
	if err != nil {
		return problem.Report("settingsui", "add the calendar", err)
	}
	if err := c.o.SetAddress(id, address); err != nil {
		return problem.Report("settingsui", "keep the address in the credential store", err)
	}
	if err := c.o.Store.Update(func(cfg *config.Config) {
		cfg.Calendar.Feeds = append(cfg.Calendar.Feeds, config.CalendarFeed{ID: id, Name: name})
	}); err != nil {
		_ = c.o.DeleteAddress(id)
		return reason(err)
	}
	c.o.Calendar.Sync(context.Background())
	return ""
}

// Remove forgets a calendar, its address and its copy.
func (c *Calendar) Remove(id string) string {
	if err := c.o.Store.Update(func(cfg *config.Config) {
		cfg.Calendar.Feeds = slices.DeleteFunc(cfg.Calendar.Feeds, func(f config.CalendarFeed) bool { return f.ID == id })
	}); err != nil {
		return reason(err)
	}
	if err := c.o.DeleteAddress(id); err != nil {
		return problem.Report("settingsui", "remove the address from the credential store", err)
	}
	c.o.Calendar.Forget()
	return ""
}

// Refresh fetches every calendar now.
func (c *Calendar) Refresh() { c.o.Calendar.Sync(context.Background()) }

// OwnEvents is how many events Omni's own calendar holds.
func (c *Calendar) OwnEvents() int { return c.o.Calendar.OwnCount() }

// Export saves Omni's own calendar as an .ics file where the person chooses, to import into Google Calendar or another. It
// returns the reason it failed, or "" (also when the person cancels).
func (c *Calendar) Export() string {
	path, err := c.o.SaveFile("Omni calendar.ics")
	if err != nil {
		return problem.Report("settingsui", "choose where to save the calendar", err)
	}
	if path == "" {
		return ""
	}
	if !strings.HasSuffix(strings.ToLower(path), ".ics") {
		path += ".ics"
	}
	if err := os.WriteFile(path, c.o.Calendar.Export(), 0o644); err != nil {
		return problem.Report("settingsui", "save the calendar", err)
	}
	return ""
}

// OpenCalendar shows the calendar window.
func (c *Calendar) OpenCalendar() { c.o.Open() }

func newID() (string, error) {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("make an id: %w", err)
	}
	return hex.EncodeToString(b), nil
}
