package problem

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"os"
	"strings"
	"testing"
)

func TestExplainNamesTheCause(t *testing.T) {
	tests := []struct {
		name string
		err  error
		code string
	}{
		{"offline", fmt.Errorf("fetch: %w", &net.DNSError{Err: "no such host", Name: "calendar.google.com", IsNotFound: true}), "net.offline"},
		{"offline in text", errors.New("dial tcp: lookup api.github.com: no such host"), "net.offline"},
		{"too slow", fmt.Errorf("get: %w", context.DeadlineExceeded), "net.timeout"},
		{"refused", errors.New("dial tcp 127.0.0.1:1: connectex: No connection could be made because the target machine actively refused it"), "net.refused"},
		{"certificate", errors.New("tls: failed: x509: certificate has expired"), "net.certificate"},
		{"graphics card", errors.New("vk::Queue::submit: ErrorDeviceLost"), "gpu.memory"},
		{"disk full", errors.New("write x: There is not enough space on the disk."), "disk.full"},
		{"locked", errors.New("The process cannot access the file because it is being used by another process."), "file.locked"},
		{"denied", &fs.PathError{Op: "open", Path: "x", Err: fs.ErrPermission}, "file.denied"},
		{"missing", &fs.PathError{Op: "open", Path: "x", Err: os.ErrNotExist}, "file.missing"},
		{"anything else", errors.New("boom"), Unexpected},
	}
	for _, tt := range tests {
		code, say := Explain(tt.err)
		if code != tt.code || (code == Unexpected) != (say == "") {
			t.Errorf("%s: Explain = %q, %q; want code %q", tt.name, code, say, tt.code)
		}
	}
}

func TestReportLogsTheRawErrorAndShowsNone(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	raw := errors.New("boom 0xC0FFEE")
	if got := Report("calendar", "add the calendar", raw); got != "Could not add the calendar. Try again." {
		t.Errorf("an unknown cause shows %q", got)
	}
	if line := buf.String(); !strings.Contains(line, "[unexpected] calendar: add the calendar: boom 0xC0FFEE") {
		t.Errorf("the log line is %q", line)
	}
	if got := Report("calendar", "add the calendar", errors.New("no such host")); !strings.Contains(got, "internet") || strings.Contains(got, "host") {
		t.Errorf("a known cause shows %q", got)
	}
}

func TestSayKeepsAnErrorWrittenForThePerson(t *testing.T) {
	if got := Say(errors.New("http://x did not accept the key (401)")); got != "http://x did not accept the key (401)" {
		t.Errorf("Say = %q", got)
	}
	if got := Say(errors.New("reach http://x: dial tcp: lookup x: no such host")); !strings.Contains(got, "internet") {
		t.Errorf("Say = %q", got)
	}
}

// A code nobody documented is one a developer finds in the log and cannot look up.
func TestEveryCodeIsInTheDocs(t *testing.T) {
	doc, err := os.ReadFile("../../docs/ERRORS.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range Codes() {
		if !strings.Contains(string(doc), "`"+code+"`") {
			t.Errorf("docs/ERRORS.md does not list `%s`", code)
		}
	}
}
