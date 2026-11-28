package settingsui

import (
	"fmt"
	"log"

	"omni/internal/asr"
	"omni/internal/config"
	"omni/internal/holdkey"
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
}

// Dictation is bound to the Dictation page. Methods that change something return the reason they were refused, or "".
type Dictation struct{ o DictationOptions }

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

// TurnOff switches dictation off: the key is no longer watched, the microphone is released and the model leaves memory.
func (p *Dictation) TurnOff() string {
	return reason(p.o.Store.Update(func(c *config.Config) { c.Dictation.Enabled = false }))
}

// Choose makes id the speech model, downloading it first if it is not here (dictation switches to it when that ends).
func (p *Dictation) Choose(id string) string {
	if _, err := asr.Find(id); err != nil {
		return err.Error()
	}
	if !p.installed(id) {
		return p.download(id, false)
	}
	p.o.Unload() // the next dictation loads the new one
	return reason(p.o.Store.Update(func(c *config.Config) { c.Dictation.Model = id }))
}

// download fetches a model in the background; when it has finished it becomes the chosen model, and with turnOn dictation is
// switched on too.
func (p *Dictation) download(id string, turnOn bool) string {
	return reason(p.o.Setup.Install(id, func(err error) {
		if err != nil {
			log.Printf("dictation: download %s: %v", id, err)
			return
		}
		p.o.Unload()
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

// Remove deletes a model that is not the one in use.
func (p *Dictation) Remove(id string) string {
	if id == p.o.Store.Get().Dictation.Model {
		return "That is the model dictation uses; choose another first."
	}
	return reason(p.o.Setup.Remove(id))
}

// SetDevice says where the model runs: "auto" or "cpu". The model in memory is unloaded, so the next dictation uses it.
func (p *Dictation) SetDevice(device string) string {
	msg := reason(p.o.Store.Update(func(c *config.Config) { c.Dictation.Device = device }))
	if msg == "" {
		p.o.Unload()
	}
	return msg
}

// SetKey moves dictation's key ("" puts back the default). One that cannot be parsed is refused.
func (p *Dictation) SetKey(chord string) string {
	if chord == "" {
		chord = holdkey.DefaultChord
	}
	return reason(p.o.Store.Update(func(c *config.Config) { c.Dictation.Key = chord }))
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
		return fmt.Sprintf("The history could not be cleared: %v", err)
	}
	return ""
}

// OpenHistory shows the dictation history window.
func (p *Dictation) OpenHistory() { p.o.OpenHistory() }

// Unload frees the model's memory now.
func (p *Dictation) Unload() { p.o.Unload() }
