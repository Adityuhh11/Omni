package main

import (
	"context"
	"sync/atomic"
	"time"
)

// engineStartDelay is how long the engine waits after the launcher starts. At sign-in, the engine's interpreter, its model
// going onto the graphics card and the first sync of every folder took the processor for half a minute (measured: 52 s of
// processor time for the engine, 37 s for its llama-server), just when the person opens the bar for the first time and its
// page, still cold, needs every frame it can get.
const engineStartDelay = time.Minute

// startEngineLate waits engineStartDelay and then starts the engine if it is still wanted. pending is set until then; while
// it is, a file search starts the engine itself (the on-demand path), and on stays harmless to call twice.
func startEngineLate(ctx context.Context, pending *atomic.Bool, wanted func() bool, on func()) {
	waitThenStart(ctx, engineStartDelay, pending, wanted, on)
}

func waitThenStart(ctx context.Context, delay time.Duration, pending *atomic.Bool, wanted func() bool, on func()) {
	defer pending.Store(false)
	select {
	case <-ctx.Done():
		return
	case <-time.After(delay):
	}
	if wanted() {
		on()
	}
}
