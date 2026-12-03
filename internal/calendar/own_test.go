package calendar

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"omni/internal/config"
)

func ownCalendar(t *testing.T) *Calendar {
	t.Helper()
	return New(t.TempDir(), func() []config.CalendarFeed { return nil }, func(string) (string, error) { return "", nil }, t.Logf)
}

func TestOmnisEventsAreSavedChangedAndDeletedAndOutliveARestart(t *testing.T) {
	c := ownCalendar(t)
	start := time.Date(2026, 12, 3, 10, 0, 0, 0, time.Local)
	uid, err := c.Save(Draft{Title: "Dentist, then lunch; maybe", Notes: "bring the form\nand the card", Start: start, End: start.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Save(Draft{UID: uid, Title: "Dentist", Start: start, End: start.Add(90 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	again := New(c.Dir, c.Feeds, c.Address, t.Logf)
	again.load()
	got := again.Between(start.AddDate(0, 0, -1), start.AddDate(0, 0, 1))
	if len(got) != 1 || got[0].Title != "Dentist" || !got[0].End.Equal(start.Add(90*time.Minute)) || !got[0].Own || got[0].UID != uid || got[0].Calendar != OwnName {
		t.Fatalf("after a restart: %+v", got)
	}
	if err := again.Delete(uid); err != nil {
		t.Fatal(err)
	}
	if n := again.OwnCount(); n != 0 {
		t.Errorf("%d events left after deleting the only one", n)
	}
}

func TestAnEventThatIsNotOmnisCannotBeChanged(t *testing.T) {
	c := ownCalendar(t)
	start := time.Now()
	if _, err := c.Save(Draft{UID: "google-event@google.com", Title: "x", Start: start, End: start.Add(time.Hour)}); !errors.Is(err, ErrNotOwn) {
		t.Errorf("Save of another calendar's event: %v", err)
	}
	if err := c.Delete("google-event@google.com"); !errors.Is(err, ErrNotOwn) {
		t.Errorf("Delete of another calendar's event: %v", err)
	}
	if _, err := c.Save(Draft{Title: "backwards", Start: start, End: start.Add(-time.Hour)}); err == nil {
		t.Error("saved an event that ends before it starts")
	}
}

func TestAnAllDayEventIsWholeDays(t *testing.T) {
	c := ownCalendar(t)
	day := time.Date(2026, 12, 24, 15, 30, 0, 0, time.Local)
	if _, err := c.Save(Draft{Title: "Holiday", AllDay: true, Start: day, End: day}); err != nil {
		t.Fatal(err)
	}
	got := c.Between(day.AddDate(0, 0, -1), day.AddDate(0, 0, 2))
	want := time.Date(2026, 12, 24, 0, 0, 0, 0, time.Local)
	if len(got) != 1 || !got[0].AllDay || !got[0].Start.Equal(want) || !got[0].End.Equal(want.AddDate(0, 0, 1)) {
		t.Fatalf("%+v", got)
	}
}

// What is exported must read back as it was written, by Omni's own reader and so by any other: escaped text, folded long lines.
func TestTheExportReadsBackAsWritten(t *testing.T) {
	start := time.Date(2026, 12, 3, 9, 15, 0, 0, time.UTC)
	long := strings.Repeat("Ünïcödé text, with commas; and semicolons. ", 6)
	in := []vevent{
		{uid: "a@omni", summary: long, location: `C:\room`, description: "line one\nline two", start: start, end: start.Add(time.Hour)},
		{uid: "b@omni", summary: "Trip", start: time.Date(2026, 12, 24, 0, 0, 0, 0, time.Local), end: time.Date(2026, 12, 27, 0, 0, 0, 0, time.Local), allDay: true},
	}
	data := writeICS(in, start)
	for line := range strings.SplitSeq(string(data), "\r\n") {
		if len(line) > 75 {
			t.Errorf("a line of %d bytes: %q", len(line), line)
		}
	}
	out := parse(data, time.Local)
	if len(out) != 2 || out[0].summary != long || out[0].location != `C:\room` || out[0].description != "line one\nline two" ||
		!out[0].start.Equal(start) || !out[1].allDay || !out[1].end.Equal(in[1].end) {
		t.Fatalf("read back:\n%+v\nwant\n%+v", out, in)
	}
}

func TestFeedCopiesBeingTidiedLeaveOmnisCalendarAlone(t *testing.T) {
	c := ownCalendar(t)
	if _, err := c.Save(Draft{Title: "x", Start: time.Now(), End: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	c.Forget()
	if _, err := os.Stat(c.ownFile()); err != nil {
		t.Errorf("Omni's calendar went with the feeds' copies: %v", err)
	}
}
