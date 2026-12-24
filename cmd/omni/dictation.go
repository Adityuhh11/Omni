package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"omni/internal/asr"
	"omni/internal/config"
	"omni/internal/dictation"
	"omni/internal/enginesetup"
	"omni/internal/focus"
	"omni/internal/holdkey"
	"omni/internal/settings"
	"omni/internal/settingsui"
)

// What dictation needs of the system it runs on is in dictation_windows.go and dictation_darwin.go: dictationSupported,
// openMic, hookKey and pasteText.

// micDevice is the microphone as dictation uses it: set up once, recorded many times.
type micDevice interface {
	record(onAudio func([]float32)) (stop func() ([]float32, error), err error)
	close()
}

// levelEvery is how often the pill hears the microphone's loudness: quick enough to follow a syllable, and a fraction of the packets.
const levelEvery = 33 * time.Millisecond

// dictationRuntime switches dictation on and off as the settings say: the key watched, the microphone set up, the pill
// shown, and the speech model loaded when first needed.
type dictationRuntime struct {
	store   *settings.Store
	Engine  *asr.Engine
	Setup   *asr.Setup
	history *dictation.History // nil when it could not be opened
	Svc     *dictation.Service
	pill    *settingsui.Window
	events  chan holdkey.Event

	applyMu sync.Mutex // one Apply at a time: the settings start each in its own goroutine

	revealMu sync.Mutex
	pending  *time.Timer // the pill's next show or hide
	shown    int         // counts reveals, so a timer that fires late leaves a newer dictation's pill alone

	mu       sync.Mutex
	mic      micDevice
	stopHook func()
	key      string
	problem  string
}

func newDictation(store *settings.Store, dataDir, self string, pill *settingsui.Window, emit func(string, any)) *dictationRuntime {
	root := filepath.Join(dataDir, "dictation")
	d := &dictationRuntime{store: store, pill: pill, events: make(chan holdkey.Event, 16)}
	if err := os.MkdirAll(root, 0o755); err != nil {
		log.Printf("dictation: %v", err)
	}
	if h, err := dictation.OpenHistory(filepath.Join(root, "history.db")); err != nil {
		log.Printf("dictation: the history is off: %v", err) // dictation still works; nothing is kept
	} else {
		d.history = h
	}
	layout := asr.Layout{Root: root}
	d.Engine = &asr.Engine{
		Exe: self, LibDir: layout.Lib, Logf: log.Printf,
		Idle: func() time.Duration { return time.Duration(store.Get().Dictation.UnloadAfterMinutes) * time.Minute },
	}
	d.Setup = &asr.Setup{
		Download: enginesetup.Downloader{}, Layout: layout,
		Warm: func(c asr.Choice) error { return d.Engine.Load(layout.ModelFile(c), d.backend()) },
	}
	model := func() string {
		c, err := asr.Find(store.Get().Dictation.Model)
		if err != nil {
			return ""
		}
		return layout.ModelFile(c)
	}
	var lastLevel time.Time
	d.Svc = &dictation.Service{
		Record: func(onAudio func([]float32)) (func() ([]float32, error), error) {
			d.mu.Lock()
			mic := d.mic
			d.mu.Unlock()
			if mic == nil {
				return nil, errors.New("the microphone is not set up")
			}
			return mic.record(onAudio)
		},
		Warm: func() error { return d.Engine.Load(model(), d.backend()) },
		Transcribe: func(pcm []float32) (string, string, error) {
			text, err := d.Engine.Transcribe(model(), d.backend(), pcm)
			return text, d.Engine.Device(), err
		},
		// Only the Loud style shows words in its pill.
		Live: func() *dictation.Live {
			c := store.Get()
			if choice, err := asr.Find(c.Dictation.Model); err != nil || !choice.Live || c.UI.Style != "loud" {
				return nil
			}
			return &dictation.Live{
				Start: func() error { return d.Engine.StartLive(model(), d.backend()) },
				Feed:  d.Engine.FeedLive,
			}
		},
		Paste: pasteText,
		Look:  focus.Look,
		History: func() *dictation.History {
			if store.Get().Dictation.KeepHistory {
				return d.history
			}
			return nil
		},
		Model: func() string { return store.Get().Dictation.Model },
		OnStatus: func(st dictation.Status) {
			if st.Level != 0 { // only the recording thread sends levels, so lastLevel needs no lock
				if time.Since(lastLevel) < levelEvery {
					return
				}
				lastLevel = time.Now()
			} else if len(st.Words) == 0 {
				d.reveal(st)
			}
			emit("dictation:status", st)
		},
		Logf: log.Printf,
	}
	go func() {
		for ev := range d.events {
			d.Svc.Handle(ev)
		}
	}()
	return d
}

// How long the pill stays after a dictation ends: long enough to see it worked, or to read why not. The page fades its
// content a little sooner (Pill.svelte), so the window is cloaked once it is empty.
var pillLingers = map[dictation.Phase]time.Duration{dictation.Done: 900 * time.Millisecond, dictation.Failed: 5200 * time.Millisecond, dictation.Idle: 2 * time.Second}

// showAfter is how long a dictation runs before the pill shows: a chord that turns into another shortcut (Right Ctrl, then
// Alt+N) is cancelled well within it, so the pill never flashes. The microphone opens at once all the same.
const showAfter = 120 * time.Millisecond

// reveal shows the pill while a dictation is under way and cloaks it again once its result has been seen.
func (d *dictationRuntime) reveal(st dictation.Status) {
	d.revealMu.Lock()
	defer d.revealMu.Unlock()
	if d.pending != nil {
		d.pending.Stop()
	}
	d.shown++
	mine := d.shown
	later := func(after time.Duration, on bool) {
		d.pending = time.AfterFunc(after, func() {
			d.revealMu.Lock()
			defer d.revealMu.Unlock()
			if d.shown == mine {
				d.pill.Reveal(on)
			}
		})
	}
	switch linger, ends := pillLingers[st.Phase]; {
	case st.Phase == dictation.Idle && st.Message == "":
		d.pill.Reveal(false)
	case st.Phase == dictation.Listening:
		later(showAfter, true)
	default:
		d.pill.Reveal(true)
		if ends {
			later(linger, false)
		}
	}
}

func (d *dictationRuntime) backend() asr.Backend {
	if d.store.Get().Dictation.Device == "cpu" {
		return asr.CPU
	}
	return asr.Auto
}

// Apply brings dictation in line with the settings. Setting the microphone up takes up to a second, so it is called from a
// goroutine.
func (d *dictationRuntime) Apply(old, c config.Dictation) {
	d.applyMu.Lock()
	defer d.applyMu.Unlock()
	if old.Device != c.Device {
		d.Engine.Stop() // loaded again below, on the device now chosen; a new model replaces the old one in the same child
	}
	choice, err := asr.Find(c.Model)
	if !dictationSupported || !c.Enabled || err != nil || !d.Setup.Layout.Installed(choice) {
		d.off()
		return
	}
	// Switched on, or the model or device changed: load it now, so the next dictation does not wait about a second for it. Not
	// at Omni's start (old is then empty but for the model), where it would hold graphics memory before anyone dictates.
	if !old.Enabled && old.Key != "" || old.Model != c.Model || old.Device != c.Device {
		go func() {
			if err := d.Svc.Warm(); err != nil {
				log.Printf("dictation: load the speech model: %v", err)
			}
		}()
	}
	d.mu.Lock()
	d.problem = ""
	if d.mic == nil {
		if d.mic, err = openMic(); err != nil {
			d.problem = "The microphone could not be set up: " + err.Error()
			log.Printf("dictation: %s", d.problem)
		}
	}
	d.mu.Unlock()
	if err := d.watch(c.Key); err != nil {
		d.mu.Lock()
		d.problem = err.Error()
		d.mu.Unlock()
		log.Printf("dictation: %v", err)
	}
	go d.pill.Open()
}

// watch hooks key unless it is the key watched already. A dictation under way ends first: the new key's machine starts idle
// and would never stop it. The caller holds applyMu.
func (d *dictationRuntime) watch(key string) error {
	d.mu.Lock()
	old := d.stopHook
	if old != nil && d.key == key {
		d.mu.Unlock()
		return nil
	}
	d.stopHook = nil
	d.mu.Unlock()
	if old != nil {
		old()
		d.Svc.Handle(holdkey.Cancel) // outside d.mu, which a dictation starting at this moment waits for
	}
	chord, err := holdkey.Parse(key)
	if err != nil {
		return err
	}
	stop, err := hookKey(chord, d.events)
	if err != nil {
		return fmt.Errorf("the key %s cannot be watched: %w", key, err)
	}
	d.mu.Lock()
	d.stopHook, d.key = stop, key
	d.mu.Unlock()
	return nil
}

// captureFor is the longest the settings listen for a new key: every key pressed meanwhile is kept from the programs, so a
// recording nobody finishes must give the keyboard back.
const captureFor = 10 * time.Second

// Capture records a new key for the settings. Dictation's own hook is off meanwhile, so pressing the old key starts no
// dictation, and is put back after, on the key in use (saving a new one moves it there).
func (d *dictationRuntime) Capture(cancel <-chan struct{}) (string, error) {
	d.applyMu.Lock()
	defer d.applyMu.Unlock()
	d.mu.Lock()
	stop, key := d.stopHook, d.key
	d.stopHook = nil
	d.mu.Unlock()
	if stop != nil {
		stop()
		d.Svc.Handle(holdkey.Cancel) // outside d.mu, as in watch
	}
	chord, err := captureKey(cancel, captureFor)
	if stop != nil {
		if err := d.watch(key); err != nil {
			d.mu.Lock()
			d.problem = err.Error()
			d.mu.Unlock()
			log.Printf("dictation: %v", err)
		}
	}
	return chord, err
}

func (d *dictationRuntime) off() {
	d.mu.Lock()
	stopHook, mic := d.stopHook, d.mic
	d.stopHook, d.mic, d.problem = nil, nil, ""
	d.mu.Unlock()
	if stopHook != nil {
		stopHook()
	}
	// A hands-free dictation ends only with the key, which is no longer watched: end it here, outside d.mu, which a
	// dictation starting at this moment holds the service's lock to wait for.
	d.Svc.Handle(holdkey.Cancel)
	if mic != nil {
		mic.close()
	}
	d.Engine.Stop()
	d.pill.Close()
}

var errNoSpeechModel = errors.New("no speech model is set up: set one up in Omni's settings, under Dictation")

// Transcribe turns a recording (16 kHz mono) into text with the dictation model, for the AI tool and the local transcription
// endpoint. Dictation need not be on, only its model set up; with dictation off the model is let go of again afterwards.
func (d *dictationRuntime) Transcribe(ctx context.Context, pcm []float32) (string, error) {
	c := d.store.Get().Dictation
	choice, err := asr.Find(c.Model)
	if err != nil || !d.Setup.Layout.Installed(choice) {
		return "", errNoSpeechModel
	}
	if !c.Enabled {
		defer d.Engine.Stop()
	}
	return d.Engine.TranscribeLong(ctx, d.Setup.Layout.ModelFile(choice), d.backend(), pcm)
}

// Problem is why dictation is not working although it is switched on, or "".
func (d *dictationRuntime) Problem() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.problem
}

// History is the open history, or nil.
func (d *dictationRuntime) History() *dictation.History { return d.history }

// Count is how many dictations are kept.
func (d *dictationRuntime) Count() int {
	if d.history == nil {
		return 0
	}
	n, err := d.history.Count()
	if err != nil {
		log.Printf("dictation: %v", err)
	}
	return n
}

// ClearHistory deletes every kept dictation.
func (d *dictationRuntime) ClearHistory() error {
	if d.history == nil {
		return errors.New("the dictation history could not be opened")
	}
	return d.history.Clear()
}

// Prune deletes dictations older than the person keeps them, now and once a day.
func (d *dictationRuntime) Prune() {
	for {
		if days := d.store.Get().Dictation.HistoryDays; days > 0 && d.history != nil {
			if err := d.history.Prune(time.Now().AddDate(0, 0, -days)); err != nil {
				log.Printf("dictation: %v", err)
			}
		}
		time.Sleep(24 * time.Hour)
	}
}
