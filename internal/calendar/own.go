package calendar

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"omni/internal/atomicfile"
)

// Omni's own calendar: events made and changed in Omni, kept as an iCalendar file so it can be imported into another calendar
// as it is. A subscribed calendar's events are changed only where they came from; Omni's only here.

// OwnName names Omni's calendar in the window, the bar and the AI's answers.
const OwnName = "Omni"

// ownColor marks Omni's events for the page, which draws them in the accent instead of a feed's colour.
const ownColor = -1

// Draft is an event as the window sends it to be saved: UID empty for a new one.
type Draft struct {
	UID, Title, Location, Notes string
	Start, End                  time.Time
	AllDay                      bool
}

// ErrNotOwn is an event that is not Omni's: a subscribed calendar's events are changed where they came from.
var ErrNotOwn = errors.New("that event is not in Omni's calendar; change it in the calendar it came from")

const maxText = 8 << 10 // a title, place or notes longer than this is a paste gone wrong

func (c *Calendar) ownFile() string { return filepath.Join(c.Dir, "omni", "events.ics") }

// loadOwn reads Omni's events from disk.
func (c *Calendar) loadOwn() {
	data, err := os.ReadFile(c.ownFile())
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			c.Logf("calendar: read Omni's events: %v", err)
		}
		return
	}
	c.mu.Lock()
	c.own = parse(data, time.Local)
	c.mu.Unlock()
}

// Save adds an event to Omni's calendar, or changes the one with d.UID, and returns its UID.
func (c *Calendar) Save(d Draft) (string, error) {
	d.Title, d.Location = strings.TrimSpace(d.Title), strings.TrimSpace(d.Location)
	d.Notes = strings.TrimRight(d.Notes, " \n\r\t")
	switch {
	case len(d.Title)+len(d.Location)+len(d.Notes) > maxText:
		return "", errors.New("the event's text is too long")
	case !utf8.ValidString(d.Title + d.Location + d.Notes):
		return "", errors.New("the event's text is not valid text")
	case d.Start.IsZero() || d.End.Before(d.Start) || !d.AllDay && d.End.Equal(d.Start):
		return "", errors.New("the event must end after it starts")
	}
	e := vevent{uid: d.UID, summary: d.Title, location: d.Location, description: d.Notes, start: d.Start, end: d.End, allDay: d.AllDay}
	if e.allDay { // whole days, from midnight here
		e.start = midnight(d.Start)
		if e.end = midnight(d.End); !e.end.After(e.start) {
			e.end = e.start.AddDate(0, 0, 1)
		}
	}
	c.ownMu.Lock()
	defer c.ownMu.Unlock()
	c.mu.Lock()
	events := slices.Clone(c.own)
	c.mu.Unlock()
	if e.uid == "" {
		uid, err := newUID()
		if err != nil {
			return "", err
		}
		e.uid = uid
		events = append(events, e)
	} else {
		i := slices.IndexFunc(events, func(o vevent) bool { return o.uid == e.uid })
		if i < 0 {
			return "", ErrNotOwn
		}
		events[i] = e
	}
	return e.uid, c.keepOwn(events)
}

// Delete removes an event from Omni's calendar.
func (c *Calendar) Delete(uid string) error {
	c.ownMu.Lock()
	defer c.ownMu.Unlock()
	c.mu.Lock()
	events := slices.Clone(c.own)
	c.mu.Unlock()
	n := len(events)
	if events = slices.DeleteFunc(events, func(o vevent) bool { return o.uid == uid }); len(events) == n {
		return ErrNotOwn
	}
	return c.keepOwn(events)
}

// Export is Omni's calendar as an iCalendar file, to import into Google Calendar, Outlook or Apple's Calendar.
func (c *Calendar) Export() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	return writeICS(c.own, time.Now())
}

// OwnCount is how many events Omni's calendar holds.
func (c *Calendar) OwnCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.own)
}

// keepOwn writes the events to disk and then holds them; the caller holds ownMu, so two saves never lose one another's change.
func (c *Calendar) keepOwn(events []vevent) error {
	if err := os.MkdirAll(filepath.Dir(c.ownFile()), 0o700); err != nil {
		return fmt.Errorf("make the calendar folder: %w", err)
	}
	if err := atomicfile.Write(c.ownFile(), writeICS(events, time.Now())); err != nil {
		return fmt.Errorf("save Omni's calendar: %w", err)
	}
	c.mu.Lock()
	c.own = events
	c.mu.Unlock()
	return nil
}

func midnight(t time.Time) time.Time {
	t = t.Local()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

func newUID() (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("make an event id: %w", err)
	}
	return hex.EncodeToString(b) + "@omni", nil
}

// writeICS writes events as an iCalendar file (RFC 5545) that Google Calendar, Outlook and Apple's Calendar import. Timed events
// are written in UTC, all-day ones as dates.
func writeICS(events []vevent, now time.Time) []byte {
	var b strings.Builder
	line := func(s string) { b.WriteString(fold(s) + "\r\n") }
	line("BEGIN:VCALENDAR")
	line("VERSION:2.0")
	line("PRODID:-//Omni//Omni calendar//EN")
	line("CALSCALE:GREGORIAN")
	line("X-WR-CALNAME:" + OwnName)
	stamp := now.UTC().Format("20060102T150405Z")
	for _, e := range events {
		line("BEGIN:VEVENT")
		line("UID:" + e.uid)
		line("DTSTAMP:" + stamp)
		if e.allDay {
			line("DTSTART;VALUE=DATE:" + e.start.Format("20060102"))
			line("DTEND;VALUE=DATE:" + e.end.Format("20060102"))
		} else {
			line("DTSTART:" + e.start.UTC().Format("20060102T150405Z"))
			line("DTEND:" + e.end.UTC().Format("20060102T150405Z"))
		}
		line("SUMMARY:" + escape(e.summary))
		if e.location != "" {
			line("LOCATION:" + escape(e.location))
		}
		if e.description != "" {
			line("DESCRIPTION:" + escape(e.description))
		}
		line("END:VEVENT")
	}
	line("END:VCALENDAR")
	return []byte(b.String())
}

func escape(s string) string {
	return strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\r\n", `\n`, "\n", `\n`, "\r", `\n`).Replace(s)
}

// fold breaks a line longer than 75 bytes into lines that start with a space, never inside a character.
func fold(s string) string {
	var b strings.Builder
	limit := 75
	for len(s) > limit {
		cut := limit
		for cut > 0 && !utf8.RuneStart(s[cut]) {
			cut--
		}
		b.WriteString(s[:cut] + "\r\n ")
		s = s[cut:]
		limit = 74 // the space that starts the next line counts
	}
	b.WriteString(s)
	return b.String()
}
