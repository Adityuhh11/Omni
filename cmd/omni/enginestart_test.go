package main

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestWaitThenStart(t *testing.T) {
	for _, tc := range []struct {
		name      string
		wanted    bool
		cancelled bool
		started   bool
	}{
		{"still wanted", true, false, true},
		{"switched off meanwhile", false, false, false},
		{"launcher quit meanwhile", true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tc.cancelled {
				cancel()
			}
			var pending atomic.Bool
			pending.Store(true)
			started := false
			delay := time.Duration(0)
			if tc.cancelled {
				delay = time.Hour // only the cancel can end the wait
			}
			waitThenStart(ctx, delay, &pending, func() bool { return tc.wanted }, func() { started = true })
			if started != tc.started {
				t.Errorf("started = %v, want %v", started, tc.started)
			}
			if pending.Load() {
				t.Error("still pending after the wait")
			}
		})
	}
}
