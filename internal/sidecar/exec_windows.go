//go:build windows

package sidecar

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// createNoWindow keeps a console window from flashing up for the engine.
const createNoWindow = 0x08000000

// belowNormalPriority runs the engine and the chat model's server below the launcher, and what they start inherits it: loading a
// model or indexing then never takes the processor from the bar, whose page must draw its opening at 60 frames a second.
const belowNormalPriority = 0x00004000

type execProcess struct{ cmd *exec.Cmd }

func (p *execProcess) Wait() error { return p.cmd.Wait() }

// Kill ends the process and everything it started. A virtual environment's python.exe is a launcher
// that runs the real interpreter as a child, which in turn runs llama-server: ending only the process we
// started would leave the engine alive on its port, and the next start could not bind it.
func (p *execProcess) Kill() error {
	tree := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(p.cmd.Process.Pid))
	tree.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	_ = tree.Run()
	_ = p.cmd.Process.Kill() // in case taskkill could not run; an error here only says it was already gone
	return nil
}

// ExecStarter runs a program (the engine, or the chat model's server) as a child process below normal priority, with its
// output sent to output.
func ExecStarter(_ context.Context, spec Spec, output io.Writer) (Process, error) {
	cmd := exec.Command(spec.Exe, spec.Args...)
	cmd.Dir, cmd.Env = spec.Dir, spec.Env
	cmd.Stdout, cmd.Stderr = output, output
	// Suspended until it is in the engine's job, so whatever it starts is in the job too.
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow | belowNormalPriority | windows.CREATE_SUSPENDED}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	if err := joinAndResume(cmd.Process.Pid); err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return nil, err
	}
	return &execProcess{cmd: cmd}, nil
}

// engineJob holds the programs ExecStarter starts; zero until KillWithLauncher makes it.
var engineJob windows.Handle

var ntResumeProcess = windows.NewLazySystemDLL("ntdll.dll").NewProc("NtResumeProcess")

// joinAndResume puts a process started suspended in the engine's job (when there is one) and lets it run.
func joinAndResume(pid int) error {
	process, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE|windows.PROCESS_SUSPEND_RESUME, false, uint32(pid))
	if err != nil {
		return fmt.Errorf("open the new process: %w", err)
	}
	defer windows.CloseHandle(process)
	if engineJob != 0 {
		if err := windows.AssignProcessToJobObject(engineJob, process); err != nil {
			return fmt.Errorf("tie the new process to the launcher: %w", err)
		}
	}
	if status, _, _ := ntResumeProcess.Call(uintptr(process)); status != 0 {
		return fmt.Errorf("resume the new process: NTSTATUS %#x", status)
	}
	return nil
}

// KillWithLauncher makes a Job Object that kills everything in it when its last handle closes, and ExecStarter puts each
// program it starts there; what those start (the interpreter, llama-server) joins it too. They die with the launcher even if
// it crashes or is killed from the task manager. The launcher itself stays out of the job: apps, browsers and files it opens
// are the user's and must outlive it.
func KillWithLauncher() error {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return err
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE},
	}
	if _, err := windows.SetInformationJobObject(
		job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info)),
	); err != nil {
		_ = windows.CloseHandle(job)
		return err
	}
	// The handle is deliberately never closed: it has to live exactly as long as this process.
	engineJob = job
	return nil
}
