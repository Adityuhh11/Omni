package sidecar

import (
	"context"
	"sync"
	"time"
)

// Runner is what OnDemand turns on and off; *Switch is one.
type Runner interface {
	On()
	Off()
}

// OnDemand is for a person who keeps files out of the default search: the engine, and the video memory its model holds, starts
// when file search is first used and ends after it has sat idle, instead of running from the moment the launcher starts.
type OnDemand struct {
	run     Runner
	active  func() bool          // on demand is what the person chose, and file search can run at all
	running func() bool          // the engine is up or coming up
	failed  func() bool          // the engine gave up (Switch.On starts it afresh)
	busy    func() bool          // it has work that must not be cut off: indexing
	idle    func() time.Duration // asked at each check, so a change in Settings counts at once; 0 keeps the engine up
	now     func() time.Time

	mu      sync.Mutex
	used    time.Time
	retried time.Time // when a failed engine was last started again
}

// retryFailed is how often a search may start an engine that gave up: a lasting cause ("reindex required") fails again in seconds.
const retryFailed = time.Minute

// NewOnDemand returns an OnDemand that stops the engine after it was not used for idle() (never when that is 0).
func NewOnDemand(run Runner, active, running, failed, busy func() bool, idle func() time.Duration) *OnDemand {
	return &OnDemand{run: run, active: active, running: running, failed: failed, busy: busy, idle: idle, now: time.Now}
}

// Use says that file search is wanted now. It starts the engine if it is off and reports whether it did, so the caller can say
// the answer is on its way. When on demand is not chosen it does nothing: the launcher runs the engine itself.
func (o *OnDemand) Use() (started bool) {
	if !o.active() {
		return false
	}
	now := o.now()
	o.mu.Lock()
	o.used = now
	failed := o.failed()
	if failed && now.Sub(o.retried) < retryFailed {
		o.mu.Unlock()
		return false
	}
	if failed {
		o.retried = now
	}
	started = failed || !o.running()
	o.mu.Unlock()
	// Always asked, even when the engine looks up: On does nothing while it runs, and waits out an idle Off under way (whose
	// engine still reads as running) before starting it again. ponytail: that wait holds this search for the Off, under a second.
	o.run.On()
	return started
}

// Check stops the engine when it has been idle for the chosen time and is not indexing. ponytail: checked once a minute, so it
// stops up to a minute late.
func (o *OnDemand) Check() {
	limit := o.idle()
	if limit <= 0 || !o.active() || !o.running() || o.busy() {
		return
	}
	o.mu.Lock()
	idle := o.now().Sub(o.used)
	o.mu.Unlock()
	if idle >= limit {
		o.run.Off()
	}
}

// Watch checks once a minute until ctx ends.
func (o *OnDemand) Watch(ctx context.Context) {
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			o.Check()
		}
	}
}
