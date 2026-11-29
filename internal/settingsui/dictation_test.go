package settingsui

import (
	"os"
	"path/filepath"
	"testing"

	"omni/internal/asr"
	"omni/internal/config"
	"omni/internal/settings"
)

// dictationPage is the page with Parakeet Light and Parakeet downloaded (the runtime's library and the model files exist)
// and Whisper not.
func dictationPage(t *testing.T) (*Dictation, *settings.Store, *int) {
	t.Helper()
	store, err := settings.Open(filepath.Join(t.TempDir(), "Omni", "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	layout := asr.Layout{Root: t.TempDir()}
	touch := func(path string) {
		os.MkdirAll(filepath.Dir(path), 0o755)
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	touch(filepath.Join(layout.Lib(), "transcribe.dll"))
	touch(filepath.Join(layout.Lib(), "libtranscribe.dylib"))
	for _, id := range []string{"parakeet-light", "parakeet"} {
		c, _ := asr.Find(id)
		touch(layout.ModelFile(c))
	}
	unloads := 0
	p := NewDictation(DictationOptions{
		Store: store, Setup: &asr.Setup{Layout: layout}, Loaded: func() string { return "" }, Unload: func() { unloads++ },
		Count: func() int { return 0 }, ClearHistory: func() error { return nil }, OpenHistory: func() {},
		Problem: func() string { return "" }, Supported: true,
	})
	return p, store, &unloads
}

func TestModelsAreSwitchedBetweenOnlyOnceDownloaded(t *testing.T) {
	p, store, _ := dictationPage(t)
	if msg := p.Choose("parakeet"); msg != "" {
		t.Fatalf("switching to a downloaded model: %s", msg)
	}
	if got := store.Get().Dictation.Model; got != "parakeet" {
		t.Errorf("model %q, want parakeet", got)
	}
	if msg := p.Choose("whisper-turbo"); msg == "" {
		t.Error("switched to a model that is not downloaded")
	}
	if got := store.Get().Dictation.Model; got != "parakeet" {
		t.Errorf("model %q after a refused switch, want parakeet", got)
	}
}

func TestAModelThatIsNotInUseCanBeDeleted(t *testing.T) {
	p, _, _ := dictationPage(t) // parakeet-light is the default, so parakeet is not in use
	if msg := p.Remove("parakeet"); msg != "" {
		t.Fatal(msg)
	}
	c, _ := asr.Find("parakeet")
	if p.o.Setup.Layout.Installed(c) {
		t.Error("parakeet is still there")
	}
}

func TestTheModelInUseIsDeletedOnlyWhileDictationIsOff(t *testing.T) {
	p, store, unloads := dictationPage(t)
	store.Update(func(c *config.Config) { c.Dictation.Enabled = true })
	if msg := p.Remove("parakeet-light"); msg == "" {
		t.Fatal("deleted the model dictation is using")
	}
	store.Update(func(c *config.Config) { c.Dictation.Enabled = false })
	if msg := p.Remove("parakeet-light"); msg != "" {
		t.Fatal(msg)
	}
	if *unloads != 1 {
		t.Errorf("unloaded %d times, want once before its file went", *unloads)
	}
}

func TestTurningOnWithAModelUsesThatModel(t *testing.T) {
	p, store, _ := dictationPage(t)
	if msg := p.TurnOnWith("nope"); msg == "" {
		t.Error("turned on with a model that does not exist")
	}
	if store.Get().Dictation.Enabled {
		t.Fatal("a refused request switched dictation on")
	}
	if msg := p.TurnOnWith("parakeet"); msg != "" {
		t.Fatalf("turning on with a downloaded model: %s", msg)
	}
	if got := store.Get().Dictation; !got.Enabled || got.Model != "parakeet" {
		t.Errorf("enabled %v, model %q; want on with parakeet", got.Enabled, got.Model)
	}
}
