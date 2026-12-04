//go:build windows

package sidecar

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// TestHelperProcess is not a test: the tests below start this binary as a parent that starts it again as a
// child, the shape of the engine (launcher, interpreter, llama-server).
func TestHelperProcess(t *testing.T) {
	switch os.Getenv("OMNI_HELPER") {
	case "parent":
		child := exec.Command(os.Args[0], "-test.run=TestHelperProcess")
		child.Env = append(os.Environ(), "OMNI_HELPER=child")
		if err := child.Start(); err != nil {
			t.Fatal(err)
		}
		_ = os.WriteFile(os.Getenv("OMNI_HELPER_PID"), []byte(strconv.Itoa(child.Process.Pid)), 0o644)
		_ = child.Wait()
	case "child":
		time.Sleep(time.Minute)
	case "launcher": // what main does: tie the engine to itself, then start an engine and an ordinary app, and end
		if err := KillWithLauncher(); err != nil {
			t.Fatal(err)
		}
		dir := os.Getenv("OMNI_HELPER_DIR")
		app := exec.Command(os.Args[0], "-test.run=TestHelperProcess")
		app.Env = append(os.Environ(), "OMNI_HELPER=child")
		if err := app.Start(); err != nil {
			t.Fatal(err)
		}
		_ = os.WriteFile(filepath.Join(dir, "app.pid"), []byte(strconv.Itoa(app.Process.Pid)), 0o644)
		if _, err := ExecStarter(context.Background(), Spec{
			Exe:  os.Args[0],
			Args: []string{"-test.run=TestHelperProcess"},
			Env:  append(os.Environ(), "OMNI_HELPER=parent", "OMNI_HELPER_PID="+filepath.Join(dir, "engine.pid")),
		}, io.Discard); err != nil {
			t.Fatal(err)
		}
		waitForPid(t, filepath.Join(dir, "engine.pid")) // the engine's own child has started: the launcher may end
	}
}

func waitForPid(t *testing.T, file string) int {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if data, err := os.ReadFile(file); err == nil && len(data) > 0 {
			pid, _ := strconv.Atoi(string(data))
			return pid
		}
	}
	t.Fatalf("no pid in %s", file)
	return 0
}

func running(pid int) bool {
	handle, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return false
	}
	defer windows.CloseHandle(handle)
	event, _ := windows.WaitForSingleObject(handle, 0)
	return event == uint32(windows.WAIT_TIMEOUT)
}

func TestKillingAProcessKillsWhatItStarted(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "child.pid")
	proc, err := ExecStarter(context.Background(), Spec{
		Exe:  os.Args[0],
		Args: []string{"-test.run=TestHelperProcess"},
		Env:  append(os.Environ(), "OMNI_HELPER=parent", "OMNI_HELPER_PID="+pidFile),
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	var child int
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if data, err := os.ReadFile(pidFile); err == nil && len(data) > 0 {
			child, _ = strconv.Atoi(string(data))
			break
		}
	}
	if child == 0 || !running(child) {
		t.Fatalf("the helper's child did not start (pid %d)", child)
	}
	_ = proc.Kill()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if !running(child) {
			return
		}
	}
	t.Fatal("the child outlived the process that started it")
}

// An app opened from the bar is the user's, not the launcher's: it must outlive a launcher that crashes or is
// killed, while the engine and everything it started die with it.
func TestTheEngineDiesWithTheLauncherButAnAppItOpenedDoesNot(t *testing.T) {
	dir := t.TempDir()
	launcher := exec.Command(os.Args[0], "-test.run=TestHelperProcess")
	launcher.Env = append(os.Environ(), "OMNI_HELPER=launcher", "OMNI_HELPER_DIR="+dir)
	if out, err := launcher.CombinedOutput(); err != nil {
		t.Fatalf("the launcher: %v\n%s", err, out)
	}
	app := waitForPid(t, filepath.Join(dir, "app.pid"))
	engineChild := waitForPid(t, filepath.Join(dir, "engine.pid"))
	defer func() {
		if p, err := os.FindProcess(app); err == nil {
			_ = p.Kill()
		}
	}()
	for deadline := time.Now().Add(10 * time.Second); running(engineChild) && time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
	}
	if running(engineChild) {
		t.Error("the engine's child outlived the launcher")
	}
	if !running(app) {
		t.Error("an app the launcher opened died with it")
	}
}
