// Package problem is how the program says that something went wrong. A failure has two readers. The person is told in one sentence
// what happened and what to do, with no error text in it. The developer gets the raw error in the log, behind a stable code to grep
// for: "[net.offline] calendar: add the calendar: dial tcp: lookup ...". docs/ERRORS.md lists the codes and how to add one.
package problem

import (
	"context"
	"errors"
	"log"
	"net"
	"os"
	"strings"
)

// Unexpected is the code of a failure no cause in the catalog matches.
const Unexpected = "unexpected"

// cause is one row of the catalog: what an error looks like, and what the person is told.
type cause struct {
	code string
	is   func(error) bool
	say  string
}

// causes is the catalog, first match wins. A new cause is one row here and one row in docs/ERRORS.md (a test keeps them in step).
var causes = []cause{
	{"net.offline", func(err error) bool {
		var dns *net.DNSError
		return errors.As(err, &dns) || has(err, "no such host", "network is unreachable", "no route to host")
	}, "There is no internet connection. Check it and try again."},
	{"net.timeout", func(err error) bool {
		var timeout net.Error
		return errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &timeout) && timeout.Timeout())
	}, "The server took too long to answer. Try again in a moment."},
	{"net.refused", func(err error) bool { return has(err, "connection refused", "actively refused") },
		"The server did not accept the connection. Check its address, and that it is running."},
	{"net.certificate", func(err error) bool { return has(err, "x509:", "certificate") },
		"The server's security certificate was not accepted. Check the address, and the clock on this computer."},
	{"gpu.memory", func(err error) bool {
		return has(err, "ErrorDeviceLost", "ErrorOutOfDeviceMemory", "out of device memory")
	},
		"The graphics card ran out of memory or stopped. Close games or other programs that use it and try again."},
	{"disk.full", func(err error) bool { return has(err, "no space left", "not enough space on the disk", "disk is full") },
		"The disk is full. Free some space and try again."},
	{"file.locked", func(err error) bool { return has(err, "being used by another process") },
		"Another program is using that file. Close it and try again."},
	{"file.denied", func(err error) bool { return errors.Is(err, os.ErrPermission) || has(err, "access is denied") },
		"Omni was not allowed access to that. Check the permissions of the file, folder or device."},
	{"file.missing", func(err error) bool {
		return errors.Is(err, os.ErrNotExist) || has(err, "cannot find the path", "cannot find the file", "no longer exists")
	}, "A file or folder was moved or deleted while Omni was using it."},
}

// Codes are the codes of the catalog, for the test that checks the docs.
func Codes() []string {
	codes := []string{Unexpected}
	for _, c := range causes {
		codes = append(codes, c.code)
	}
	return codes
}

// Explain is the code of the cause err matches and the sentence for the person; the sentence is empty when nothing matches.
func Explain(err error) (code, say string) {
	for _, c := range causes {
		if c.is(err) {
			return c.code, c.say
		}
	}
	return Unexpected, ""
}

// Report writes a failure to the log and returns what the window shows for it. component is the package, action what was being
// tried in words that finish "Could not ...": it is the whole message when no cause is known, so it never shows error text.
// An error written for the person (a refused hotkey, a bad address) is not reported: show it as it is.
func Report(component, action string, err error) string {
	Log(component, action, err)
	if _, say := Explain(err); say != "" {
		return say
	}
	return "Could not " + action + ". Try again."
}

// Log writes a failure to the log behind its code, for a caller that shows its own words (or none).
func Log(component, action string, err error) {
	code, _ := Explain(err)
	log.Printf("[%s] %s: %s: %v", code, component, action, err)
}

// Say is the sentence for a failure whose text may already be written for the person (a server that "did not accept the key" next to
// a network error): the cause's sentence when one matches, otherwise the error's own words. It does not log; the caller does.
func Say(err error) string {
	if _, say := Explain(err); say != "" {
		return say
	}
	return err.Error()
}

// has reports whether err's text holds any of the words, ignoring case: the system words errors in text, not in types.
func has(err error, words ...string) bool {
	text := strings.ToLower(err.Error())
	for _, w := range words {
		if strings.Contains(text, strings.ToLower(w)) {
			return true
		}
	}
	return false
}
