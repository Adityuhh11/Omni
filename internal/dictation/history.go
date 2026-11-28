package dictation

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite" // pure Go, so the Windows build needs no C compiler
)

// Entry is one dictation as the history keeps it.
type Entry struct {
	ID   int64
	At   time.Time
	Text string
	// App is the program it was dictated into ("zen.exe"); Site the site a browser showed ("mail.google.com"), if any.
	App, Site string
	// Model is the speech model's id, Device where it ran ("Vulkan1", "CPU").
	Model, Device string
	// Spoken is how long the person spoke, Took how long the text took to come back after they stopped.
	Spoken, Took time.Duration
}

// History keeps what was dictated in SQLite, searchable by its words and by where it went.
type History struct{ db *sql.DB }

const schema = `
CREATE TABLE IF NOT EXISTS dictations (
	id INTEGER PRIMARY KEY,
	at INTEGER NOT NULL,
	text TEXT NOT NULL,
	app TEXT NOT NULL,
	site TEXT NOT NULL,
	model TEXT NOT NULL,
	device TEXT NOT NULL,
	spoken_ms INTEGER NOT NULL,
	took_ms INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS dictations_at ON dictations(at);
CREATE VIRTUAL TABLE IF NOT EXISTS dictations_fts USING fts5(text, app, site, content='dictations', content_rowid='id');
CREATE TRIGGER IF NOT EXISTS dictations_ai AFTER INSERT ON dictations BEGIN
	INSERT INTO dictations_fts(rowid, text, app, site) VALUES (new.id, new.text, new.app, new.site);
END;
CREATE TRIGGER IF NOT EXISTS dictations_ad AFTER DELETE ON dictations BEGIN
	INSERT INTO dictations_fts(dictations_fts, rowid, text, app, site) VALUES ('delete', old.id, old.text, old.app, old.site);
END;`

// OpenHistory opens (or creates) the history at path.
func OpenHistory(path string) (*History, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("open dictation history: %w", err)
	}
	db.SetMaxOpenConns(1) // one writer; the history is small and its calls are short
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("set up dictation history: %w", err)
	}
	return &History{db: db}, nil
}

// Close closes the database.
func (h *History) Close() error { return h.db.Close() }

// Add keeps a dictation and returns its id.
func (h *History) Add(e Entry) (int64, error) {
	r, err := h.db.Exec(`INSERT INTO dictations (at, text, app, site, model, device, spoken_ms, took_ms) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		e.At.UnixMilli(), e.Text, e.App, e.Site, e.Model, e.Device, e.Spoken.Milliseconds(), e.Took.Milliseconds())
	if err != nil {
		return 0, fmt.Errorf("keep dictation: %w", err)
	}
	return r.LastInsertId()
}

// Search returns dictations, newest first: all of them for an empty query, else those whose words, program or site
// start with every word of the query ("whats" finds WhatsApp, "meet thurs" a note about Thursday's meeting).
func (h *History) Search(query string, limit int) ([]Entry, error) {
	const cols = `d.id, d.at, d.text, d.app, d.site, d.model, d.device, d.spoken_ms, d.took_ms`
	var rows *sql.Rows
	var err error
	if match := ftsQuery(query); match == "" {
		rows, err = h.db.Query(`SELECT `+cols+` FROM dictations d ORDER BY d.at DESC, d.id DESC LIMIT ?`, limit)
	} else {
		rows, err = h.db.Query(`SELECT `+cols+` FROM dictations_fts f JOIN dictations d ON d.id = f.rowid
			WHERE dictations_fts MATCH ? ORDER BY d.at DESC, d.id DESC LIMIT ?`, match, limit)
	}
	if err != nil {
		return nil, fmt.Errorf("search dictations: %w", err)
	}
	defer rows.Close()
	var out []Entry
	for rows.Next() {
		var e Entry
		var at, spoken, took int64
		if err := rows.Scan(&e.ID, &at, &e.Text, &e.App, &e.Site, &e.Model, &e.Device, &spoken, &took); err != nil {
			return nil, fmt.Errorf("read dictation: %w", err)
		}
		e.At, e.Spoken, e.Took = time.UnixMilli(at), time.Duration(spoken)*time.Millisecond, time.Duration(took)*time.Millisecond
		out = append(out, e)
	}
	return out, rows.Err()
}

// ftsQuery turns what the person typed into an FTS5 query of prefix terms. Each word is quoted, so FTS5's own syntax
// (AND, NEAR, column filters, a stray quote) is never read from it.
func ftsQuery(q string) string {
	var terms []string
	for w := range strings.FieldsSeq(q) {
		w = strings.ReplaceAll(w, `"`, ``)
		if w != "" {
			terms = append(terms, `"`+w+`"*`)
		}
	}
	return strings.Join(terms, " ")
}

// Count is how many dictations are kept.
func (h *History) Count() (int, error) {
	var n int
	if err := h.db.QueryRow(`SELECT count(*) FROM dictations`).Scan(&n); err != nil {
		return 0, fmt.Errorf("count dictations: %w", err)
	}
	return n, nil
}

// Delete removes one dictation.
func (h *History) Delete(id int64) error {
	if _, err := h.db.Exec(`DELETE FROM dictations WHERE id = ?`, id); err != nil {
		return fmt.Errorf("delete dictation: %w", err)
	}
	return nil
}

// Clear removes every dictation, and the space they took on disk.
func (h *History) Clear() error {
	if _, err := h.db.Exec(`DELETE FROM dictations`); err != nil {
		return fmt.Errorf("clear dictation history: %w", err)
	}
	if _, err := h.db.Exec(`VACUUM`); err != nil {
		return fmt.Errorf("compact dictation history: %w", err)
	}
	return nil
}

// Prune removes dictations from before cutoff.
func (h *History) Prune(cutoff time.Time) error {
	if _, err := h.db.Exec(`DELETE FROM dictations WHERE at < ?`, cutoff.UnixMilli()); err != nil {
		return fmt.Errorf("prune dictation history: %w", err)
	}
	return nil
}
