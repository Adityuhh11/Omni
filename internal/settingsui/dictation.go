package settingsui

import (
	"errors"
	"fmt"
	"log"
	"sync"

	"omni/internal/asr"
	"omni/internal/config"
	"omni/internal/holdkey"
	"omni/internal/problem"
	"omni/internal/settings"
)

// The Dictation page: switching it on, the speech models and their downloads, the key, and what is kept.

// DictationOptions are the parts of the program the page needs; main supplies them.
type DictationOptions struct {
	Store *settings.Store
	Setup *asr.Setup
	// Loaded is where the speech model in memory runs ("Vulkan1", "CPU"), or "" with none; Unload frees it.
	Loaded func() string
	Unload func()
	// Count is how many dictations are kept; ClearHistory deletes them all.
	Count        func() int
	ClearHistory func() error
	OpenHistory  func()
	// Problem is why dictation is not working although switched on (the key could not be watched, no microphone), or "".
	Problem func() string
	// Supported is false where dictation does not run yet (a Mac, until its milestone).
	Supported bool
	// Capture records the next chord pressed anywhere, "" when cancel closes or the person pressed Esc (holdkey.Capture,
	// with dictation's own hook off meanwhile).
	Capture func(cancel <-chan struct{}) (string, error)
	// APIKey is the local transcription endpoint's key, NewAPIKey replaces it, and APIProblem is why the endpoint is not
	// serving although switched on, or "".
	APIKey     func() (string, error)
	NewAPIKey  func() (string, error)
	APIProblem func() string
}

// Dictation is bound to the Dictation page. Methods that change something return the reason they were refused, or "".
type Dictation struct {
	o DictationOptions

	mu     sync.Mutex
	cancel chan struct{} // closes the recording CaptureKey is waiting on
}

// NewDictation returns the page's service.
func NewDictation(o DictationOptions) *Dictation { return &Dictation{o: o} }

// DictationModel is a speech model as the page lists it.
type DictationModel struct {
	ID, Name, About string
	SizeMB          int
	WordsPerError   int
	GPUOnly         bool
	Installed       bool
	License         string
}

// DictationView is the page.
type DictationView struct {
	Supported, Enabled bool
	Model, Device, Key string
	DefaultKey         string
	UnloadAfterMinutes int
	UnloadChoices      []int
	KeepHistory        bool
	HistoryDays        int
	HistoryChoices     []int
	Count              int
	Models             []DictationModel
	Installing         bool
	InstallModel, Step string
	Done, Total        int64
	Error              string
	Loaded, Problem    string
	Hosts              []string
	// API is whether the local transcription endpoint is on, at APIAddress; APIProblem is why it is not serving, or "".
	API                    bool
	APIAddress, APIProblem string
}

// View returns the page; the window asks again every second while it is open.
func (p *Dictation) View() DictationView {
	cfg := p.o.Store.Get().Dictation
	st := p.o.Setup.State()
	v := DictationView{
		Supported: p.o.Supported, Enabled: cfg.Enabled, Model: cfg.Model, Device: cfg.Device, Key: cfg.Key, DefaultKey: holdkey.DefaultChord,
		UnloadAfterMinutes: cfg.UnloadAfterMinutes, UnloadChoices: config.ChatUnloadMinutes,
		KeepHistory: cfg.KeepHistory, HistoryDays: cfg.HistoryDays, HistoryChoices: historyDayChoices, Count: p.o.Count(),
		Installing: st.Installing, InstallModel: st.Model, Step: st.Step, Done: st.Done, Total: st.Total, Error: st.Error,
		Loaded: p.o.Loaded(), Problem: p.o.Problem(), Hosts: asr.Hosts,
		API: cfg.API, APIAddress: fmt.Sprintf("http://127.0.0.1:%d/v1", cfg.APIPort), APIProblem: p.o.APIProblem(),
	}
	for _, c := range asr.Models {
		v.Models = append(v.Models, DictationModel{
			ID: c.ID, Name: c.Name, About: c.About, SizeMB: int(c.File.Size >> 20), WordsPerError: c.WordsPerError,
			GPUOnly: c.GPUOnly, Installed: p.o.Setup.Layout.Installed(c), License: asr.Licenses[c.ID],
		})
	}
	return v
}

func (p *Dictation) installed(id string) bool {
	c, err := asr.Find(id)
	return err == nil && p.o.Setup.Layout.Installed(c)
}

// TurnOn switches dictation on. If the chosen model is not downloaded yet, the download starts and dictation is switched on
// when it has finished.
func (p *Dictation) TurnOn() string {
	if !p.o.Supported {
		return "Dictation is not on the Mac yet."
	}
	id := p.o.Store.Get().Dictation.Model
	if p.installed(id) {
		return reason(p.o.Store.Update(func(c *config.Config) { c.Dictation.Enabled = true }))
	}
	return p.download(id, true)
}

// TurnOnWith is TurnOn for the model the person picked in the setup guide, where nothing has been downloaded yet.
func (p *Dictation) TurnOnWith(id string) string {
	if _, err := asr.Find(id); err != nil {
		return err.Error()
	}
	if msg := reason(p.o.Store.Update(func(c *config.Config) { c.Dictation.Model = id })); msg != "" {
		return msg
	}
	return p.TurnOn()
}

// TurnOff switches dictation off: the key is no longer watched, the microphone is released and the model leaves memory.
func (p *Dictation) TurnOff() string {
	return reason(p.o.Store.Update(func(c *config.Config) { c.Dictation.Enabled = false }))
}

// Choose makes id, a model that is downloaded, the one dictation uses; main loads it at once.
func (p *Dictation) Choose(id string) string {
	if _, err := asr.Find(id); err != nil {
		return err.Error()
	}
	if !p.installed(id) {
		return "Download that model first."
	}
	return reason(p.o.Store.Update(func(c *config.Config) { c.Dictation.Model = id }))
}

// Download fetches a model in the background without switching to it, so several can be kept and switched between.
func (p *Dictation) Download(id string) string {
	if _, err := asr.Find(id); err != nil {
		return err.Error()
	}
	return reason(p.o.Setup.Install(id, func(err error) {
		if err != nil {
			log.Printf("dictation: download %s: %v", id, err)
		}
	}))
}

// download fetches the chosen model and switches dictation on when it has finished (the install leaves it loaded and warm).
func (p *Dictation) download(id string, turnOn bool) string {
	return reason(p.o.Setup.Install(id, func(err error) {
		if err != nil {
			log.Printf("dictation: download %s: %v", id, err)
			return
		}
		if err := p.o.Store.Update(func(c *config.Config) {
			c.Dictation.Model = id
			c.Dictation.Enabled = c.Dictation.Enabled || turnOn
		}); err != nil {
			log.Printf("dictation: switch to %s: %v", id, err)
		}
	}))
}

// CancelInstall stops a running download; what was downloaded is kept for the next one.
func (p *Dictation) CancelInstall() { p.o.Setup.Cancel() }

// Remove deletes a downloaded model. The one in use can go only while dictation is off, or another downloaded model takes its
// place first.
func (p *Dictation) Remove(id string) string {
	cfg := p.o.Store.Get().Dictation
	if id == cfg.Model {
		if cfg.Enabled {
			return "Dictation uses that model; choose another first, or turn dictation off."
		}
		p.o.Unload() // its file is mapped while it is loaded, and Windows will not delete it
	}
	return reason(p.o.Setup.Remove(id))
}

// SetDevice says where the model runs: "auto" or "cpu"; the model is loaded again there.
func (p *Dictation) SetDevice(device string) string {
	return reason(p.o.Store.Update(func(c *config.Config) { c.Dictation.Device = device })) // main reloads it there
}

// SetKey moves dictation's key ("" puts back the default). One that cannot be parsed is refused.
func (p *Dictation) SetKey(chord string) string {
	if chord == "" {
		chord = holdkey.DefaultChord
	}
	return reason(p.o.Store.Update(func(c *config.Config) { c.Dictation.Key = chord }))
}

// RecordedKey is what RecordKey heard: the chord, "" when the person pressed Esc or the recording was cancelled, or why it
// cannot be dictation's key.
type RecordedKey struct{ Chord, Error string }

// RecordKey listens for the next chord pressed anywhere, for the page to save with SetKey: the person holds the keys and lets
// go. Esc, CancelCapture or ten seconds end it with no chord.
func (p *Dictation) RecordKey() RecordedKey {
	cancel := make(chan struct{})
	p.mu.Lock()
	if p.cancel != nil {
		close(p.cancel)
	}
	p.cancel = cancel
	p.mu.Unlock()
	chord, err := p.o.Capture(cancel)
	p.mu.Lock()
	if p.cancel == cancel {
		p.cancel = nil
	}
	p.mu.Unlock()
	switch {
	case errors.Is(err, holdkey.ErrNoName):
		return RecordedKey{Error: err.Error()}
	case err != nil:
		return RecordedKey{Error: problem.Report("settingsui", "listen for the new key", err)}
	}
	return RecordedKey{Chord: chord}
}

// CancelCapture ends the recording RecordKey is waiting on, keeping the old key.
func (p *Dictation) CancelCapture() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cancel != nil {
		close(p.cancel)
		p.cancel = nil
	}
}

// SetUnload sets how long the model stays in memory after the last dictation (0 is for good).
func (p *Dictation) SetUnload(minutes int) string {
	return reason(p.o.Store.Update(func(c *config.Config) { c.Dictation.UnloadAfterMinutes = minutes }))
}

// SetHistory sets whether dictations are kept and for how many days (0 is for good).
func (p *Dictation) SetHistory(keep bool, days int) string {
	return reason(p.o.Store.Update(func(c *config.Config) { c.Dictation.KeepHistory, c.Dictation.HistoryDays = keep, days }))
}

// ClearHistory deletes every kept dictation.
func (p *Dictation) ClearHistory() string {
	if err := p.o.ClearHistory(); err != nil {
		return problem.Report("settingsui", "clear the dictation history", err)
	}
	return ""
}

// SetAPI switches the local transcription endpoint on or off; main starts or stops it.
func (p *Dictation) SetAPI(on bool) string {
	return reason(p.o.Store.Update(func(c *config.Config) { c.Dictation.API = on }))
}

// APIKey is the endpoint's key, for the page to show and copy, or why it could not be read.
type APIKey struct{ Key, Error string }

// Key returns the endpoint's key.
func (p *Dictation) Key() APIKey {
	key, err := p.o.APIKey()
	if err != nil {
		return APIKey{Error: problem.Report("settingsui", "read the transcription key", err)}
	}
	return APIKey{Key: key}
}

// NewKey replaces the endpoint's key: programs that had the old one are refused from now on.
func (p *Dictation) NewKey() APIKey {
	key, err := p.o.NewAPIKey()
	if err != nil {
		return APIKey{Error: problem.Report("settingsui", "make a new transcription key", err)}
	}
	return APIKey{Key: key}
}

// OpenHistory shows the dictation history window.
func (p *Dictation) OpenHistory() { p.o.OpenHistory() }

// Unload frees the model's memory now.
func (p *Dictation) Unload() { p.o.Unload() }
