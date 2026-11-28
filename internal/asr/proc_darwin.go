package asr

import "os/exec"

// hideWindow has nothing to hide: a Mac child process has no window.
func hideWindow(*exec.Cmd) {}
