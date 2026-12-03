package dictation

import (
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func openTest(t *testing.T) *History {
	t.Helper()
	h, err := OpenHistory(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close() })
	return h
}

func texts(es []Entry) []string {
	var out []string
	for _, e := range es {
		out = append(out, e.Text)
	}
	return out
}

func TestTheHistoryIsSearchedByWordsProgramAndSiteNewestFirst(t *testing.T) {
	h := openTest(t)
	t0 := time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)
	for i, e := range []Entry{
		{Text: "Can we meet on Thursday at three?", App: "whatsapp.exe"},
		{Text: "git commit the dictation service", App: "windowsterminal.exe"},
		{Text: "Thanks for the notes", App: "zen.exe", Site: "mail.google.com"},
		{Text: "Thursday works for me", App: "zen.exe", Site: "web.whatsapp.com"},
	} {
		e.At = t0.Add(time.Duration(i) * time.Minute)
		if _, err := h.Add(e); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		query string
		want  []string
	}{
		{"", []string{"Thursday works for me", "Thanks for the notes", "git commit the dictation service", "Can we meet on Thursday at three?"}},
		{"thurs", []string{"Thursday works for me", "Can we meet on Thursday at three?"}},
		{"whatsapp", []string{"Thursday works for me", "Can we meet on Thursday at three?"}},
		{"mail.google", []string{"Thanks for the notes"}},
		{"meet thurs", []string{"Can we meet on Thursday at three?"}},
		{`"thursday OR git`, nil}, // FTS5 syntax in the query is text, not an operator
		{"   ", []string{"Thursday works for me", "Thanks for the notes", "git commit the dictation service", "Can we meet on Thursday at three?"}},
	} {
		got, err := h.Search(tc.query, 50)
		if err != nil {
			t.Fatalf("Search(%q): %v", tc.query, err)
		}
		if !slices.Equal(texts(got), tc.want) {
			t.Errorf("Search(%q) = %q, want %q", tc.query, texts(got), tc.want)
		}
	}
}

func TestAnEntryComesBackAsItWasKept(t *testing.T) {
	h := openTest(t)
	in := Entry{At: time.UnixMilli(1764320000123), Text: "hello", App: "code.exe", Site: "", Model: "parakeet-light",
		Device: "Vulkan1", Spoken: 2500 * time.Millisecond, Took: 91 * time.Millisecond}
	id, err := h.Add(in)
	if err != nil {
		t.Fatal(err)
	}
	got, err := h.Search("", 1)
	if err != nil || len(got) != 1 {
		t.Fatalf("got %v, %v", got, err)
	}
	in.ID = id
	if got[0] != in {
		t.Errorf("got %+v\nwant %+v", got[0], in)
	}
}

func TestDeleteClearAndPruneRemoveFromSearchToo(t *testing.T) {
	h := openTest(t)
	t0 := time.Now()
	old, _ := h.Add(Entry{At: t0.Add(-40 * 24 * time.Hour), Text: "old words"})
	mid, _ := h.Add(Entry{At: t0.Add(-time.Hour), Text: "middle words"})
	h.Add(Entry{At: t0, Text: "new words"})

	if err := h.Prune(t0.Add(-30 * 24 * time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := h.Delete(mid); err != nil {
		t.Fatal(err)
	}
	if n, err := h.Count(); err != nil || n != 1 {
		t.Errorf("count after prune and delete: %d, %v", n, err)
	}
	if got, _ := h.Search("words", 10); !slices.Equal(texts(got), []string{"new words"}) {
		t.Errorf("after prune and delete: %q (old id %d)", texts(got), old)
	}
	if err := h.Clear(); err != nil {
		t.Fatal(err)
	}
	if got, _ := h.Search("words", 10); len(got) != 0 {
		t.Errorf("after clear: %q", texts(got))
	}
}
