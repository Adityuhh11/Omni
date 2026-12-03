package asr

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"

	"omni/internal/enginesetup"
	"omni/internal/problem"
)

// Progress is an install as the page shows it.
type Progress struct {
	Installing  bool
	Model       string // the id being installed
	Step        string // what is happening
	Done, Total int64  // bytes of the download under way
	Error       string // why the last install failed; empty after a good one
}

// Setup downloads the runtime and models, one install at a time in the background. Every step can be repeated: a finished
// download is kept and a cut one continues.
type Setup struct {
	Download enginesetup.Downloader
	Layout   Layout
	// Warm loads a freshly installed model once, so the graphics card's first-run work (7-16 s) happens here and not at
	// the first dictation. nil skips it.
	Warm func(c Choice) error

	mu       sync.Mutex
	cancel   context.CancelFunc
	progress Progress
}

// State is the install now.
func (s *Setup) State() Progress {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.progress
}

// Install fetches the runtime and the model in the background; onDone (may be nil) hears how it ended.
func (s *Setup) Install(id string, onDone func(error)) error {
	c, err := Find(id)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.progress.Installing {
		return errors.New("a speech model is already being installed")
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel, s.progress = cancel, Progress{Installing: true, Model: id}
	go func() {
		err := s.install(ctx, c)
		cancel()
		s.mu.Lock()
		s.progress = Progress{}
		if err != nil && !errors.Is(err, context.Canceled) {
			problem.Log("asr", "install the speech model", err)
			s.progress.Error = problem.Say(err)
		}
		s.mu.Unlock()
		if onDone != nil {
			onDone(err)
		}
	}()
	return nil
}

// Cancel stops a running install; what was downloaded is kept for the next one.
func (s *Setup) Cancel() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *Setup) step(name string) func(done, total int64) {
	return func(done, total int64) {
		s.mu.Lock()
		s.progress.Step, s.progress.Done, s.progress.Total = name, done, total
		s.mu.Unlock()
	}
}

func (s *Setup) install(ctx context.Context, c Choice) error {
	if err := s.Download.Unpack(ctx, Runtime, s.Layout.Lib(), s.step("Getting the speech runtime")); err != nil {
		return fmt.Errorf("get transcribe.cpp: %w", err)
	}
	if err := s.Download.Download(ctx, c.File, s.Layout.ModelFile(c), s.step("Downloading "+c.Name)); err != nil {
		return fmt.Errorf("download %s: %w", c.Name, err)
	}
	if s.Warm == nil {
		return nil
	}
	s.step("Preparing "+c.Name+" for this computer")(0, 0)
	if err := s.Warm(c); err != nil {
		return fmt.Errorf("prepare %s: %w", c.Name, err)
	}
	return nil
}

// Remove deletes a model's file. The caller stops the speech child first if that model is loaded: Windows keeps a
// memory-mapped file open.
func (s *Setup) Remove(id string) error {
	c, err := Find(id)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.progress.Installing && s.progress.Model == id {
		return errors.New(c.Name + " is being installed; cancel that first")
	}
	if err := os.Remove(s.Layout.ModelFile(c)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove %s: %w", c.Name, err)
	}
	return nil
}
