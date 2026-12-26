// Package config reads the launcher's settings file, %APPDATA%\Omni\config.toml.
//
// A missing file is created with the defaults, a file that sets only some keys keeps the
// defaults for the rest, and a key that does not exist is an error (a typo in a hotkey or a
// folder list should not be silently ignored). The one exception is the retired [sidecar]
// table, which older files still have: it is read, ignored and not written back.
package config

import (
	"bytes"
	"fmt"
	"net/url"
	"omni/internal/atomicfile"
	"omni/internal/holdkey"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// Config is the content of config.toml.
type Config struct {
	// Hotkey opens the search bar from anywhere, e.g. "Alt+Shift+Space".
	Hotkey string `toml:"hotkey"`
	// Roots are the folders that get indexed; every file under them is searchable.
	Roots []string `toml:"roots"`
	// Exclude are folders inside a root to leave out, as absolute paths. What they held is dropped
	// from the index at the next sync.
	Exclude []string `toml:"exclude,omitempty"`
	// Off are roots switched off in the settings: they stay indexed but are left out of search results, so switching one
	// back on is instant.
	Off []string `toml:"off,omitempty"`
	// Browser is the browser web searches open in: a name Windows knows it by ("zen", "firefox",
	// "chrome") or the path of its program. Empty means the Windows default browser.
	Browser string `toml:"browser,omitempty"`
	// SearchURL is the address of a web search with {q} where the text goes. Without it, Firefox-based
	// browsers search with the engine set inside them and others use DuckDuckGo.
	SearchURL string `toml:"search_url,omitempty"`
	// Quicklinks turn a trigger word and some text into a web address: "gh rust lifetimes".
	Quicklinks []Quicklink `toml:"quicklink,omitempty"`
	// CheckUpdates lets the launcher ask GitHub once a day whether a newer release exists. Off unless
	// the user turns it on, because it is a request to a server the user did not name.
	CheckUpdates bool `toml:"check_updates,omitempty"`
	// BetaUpdates offers beta versions (GitHub pre-releases, X.Y.Z-beta.N) as well as releases. Off unless the person turns
	// it on; turning it off again moves them back to releases at the next release, never to an older version.
	BetaUpdates bool   `toml:"beta_updates,omitempty"`
	Search      Search `toml:"search"`
	// UI holds the small choices about how the bar feels.
	UI UI `toml:"ui"`
	// QuickOpen is the row of apps under the empty bar, opened with the number keys.
	QuickOpen QuickOpen `toml:"quick_open"`
	// Timer is the pomodoro timer (internal/timer).
	Timer Timer `toml:"timer"`
	// Clipboard is the searchable history of what is copied (internal/clipboard).
	Clipboard Clipboard `toml:"clipboard"`
	// Notes is the notes window (internal/notes).
	Notes Notes `toml:"notes"`
	// Chat is the local language model and its chat window (internal/llm, internal/chat).
	Chat Chat `toml:"chat"`
	// Calendar is the calendars shown read-only in the calendar window and the bar (internal/calendar).
	Calendar Calendar `toml:"calendar"`
	// Dictation is speaking text into whatever has the cursor (internal/dictation).
	Dictation Dictation `toml:"dictation"`
	// Snippets are texts kept to be pasted from the bar (internal/snippets).
	Snippets []Snippet `toml:"snippet,omitempty"`
	// Shortcuts are hotkeys that each run one row of the bar from anywhere: an app, a script, a settings page.
	Shortcuts []Shortcut `toml:"shortcut,omitempty"`
	// Sidecar is the retired [sidecar] table (where the engine lived in the repository). Load reads
	// it so old files still open and then clears it, so it is never written back.
	Sidecar *retiredSidecar `toml:"sidecar,omitempty"`
}

// UI holds the choices about how the bar feels.
type UI struct {
	// SelectionEffect lifts the selected result and dims the others while the arrow keys move through the list.
	SelectionEffect bool `toml:"selection_effect"`
	// Theme is the colours of every window: one of Themes. "glass" is the frosted one (internal/glass).
	Theme string `toml:"theme"`
	// Style is the shape and movement of every window, in whatever colours Theme and Accent give it: one of Styles.
	Style string `toml:"style"`
	// Ring draws the flowing metal ring around the bar and the chat's box; off, they have a plain hairline edge.
	Ring bool `toml:"ring"`
	// Accent colours what the bright chrome marks (focus, the caret, the bar's icon and edge, filled buttons, switches, the selected row):
	// one of Accents, "none" for the chrome itself, or any colour written as "#rrggbb".
	Accent string `toml:"accent"`
	// BarBorder draws a thin edge in the accent round the search bar in the Glass theme; off, the bar has no edge at all.
	BarBorder bool `toml:"bar_border"`
	// Liquid lets the accent light drift slowly through the Glass bar and its quick-open tiles; off, nothing of it is drawn.
	Liquid bool `toml:"liquid"`
	// Lights and BarAccent are retired keys (the Glass theme's floating lights, and the colour of the second Glass theme's bar, which
	// the accent replaced). Load reads them so old files still open and then clears them, so they are never written back.
	Lights    *bool   `toml:"lights,omitempty" json:"-"`
	BarAccent *string `toml:"bar_accent,omitempty" json:"-"`
}

// QuickOpen is the row of apps shown under the bar while nothing is typed; 1 to Count (or Cmd/Ctrl with the number) opens one.
type QuickOpen struct {
	// Enabled shows the row.
	Enabled bool `toml:"enabled"`
	// Count is how many apps the row holds: QuickOpenMin to QuickOpenMax.
	Count int `toml:"count"`
	// Suggest fills the slots the person has not set with the apps Omni expects them to want now. It is worked out on this
	// computer from the launch times Omni already keeps for ranking (state.json); nothing about it is sent anywhere.
	Suggest bool `toml:"suggest"`
	// Apps are the apps put in the row by hand, as palette ids ("app:<id>"), in slot order; "" leaves that slot to the suggestions.
	Apps []string `toml:"apps,omitempty"`
}

// The quick-open row holds this many apps at least and at most.
const (
	QuickOpenMin = 3
	QuickOpenMax = 4
)

// Calendar lists the calendars that are shown. Their subscription addresses are secrets (anyone with one can read the
// calendar), so they are in the system credential store under "calendar-<id>", never here.
type Calendar struct {
	Feeds []CalendarFeed `toml:"feed,omitempty"`
}

// CalendarFeed is one calendar: an id of Omni's own and the name the person gave it.
type CalendarFeed struct {
	ID   string `toml:"id"`
	Name string `toml:"name"`
}

// Themes are the allowed values of UI.Theme, the default first. The page draws each one (frontend/src/theme.css).
var Themes = []string{"black", "midnight", "forest", "burgundy", "sand", "cream", "yellow", "blush", "coral", "glass"}

// Styles are the allowed values of UI.Style, the default first. The page draws each one (frontend/src/styles).
var Styles = []string{"classic", "matrix", "eclipse", "loud"}

// Accents are the named values of UI.Accent, the default first (frontend/src/theme.css); a colour written as "#rrggbb" is allowed as well.
var Accents = []string{"ember", "none", "blue", "violet", "green", "amber", "rose"}

// Timer holds the lengths of a pomodoro and how it goes on.
type Timer struct {
	FocusMinutes      int `toml:"focus_minutes"`
	ShortBreakMinutes int `toml:"short_break_minutes"`
	LongBreakMinutes  int `toml:"long_break_minutes"`
	// Rounds is how many focus periods make a cycle; the last is followed by the long break.
	Rounds int `toml:"rounds"`
	// AutoNext starts the next period by itself; off, a finished period waits to be started.
	AutoNext bool `toml:"auto_next"`
	// PresetMinutes are the quick countdowns the bar offers when only "timer" is typed. Any other length is typed after it.
	PresetMinutes []int `toml:"preset_minutes"`
	// Block keeps the sites in BlockSites ("youtube.com", which covers its subdomains) and the programs in BlockApps
	// ("discord.exe" on Windows, "Discord" on a Mac) out of the way while a focus period runs (internal/focus).
	Block      bool     `toml:"block"`
	BlockSites []string `toml:"block_sites"`
	BlockApps  []string `toml:"block_apps"`
}

// maxPresets keeps the bar's list of quick timers short enough to read at a glance.
const maxPresets = 8

// Quicklink is a web address with a place for what the user types after its trigger word.
type Quicklink struct {
	Trigger string `toml:"trigger"`
	Title   string `toml:"title"`
	// URL holds {q}, where the text typed after the trigger goes, escaped.
	URL string `toml:"url"`
}

// Snippet is a text kept to be pasted from the bar. {date}, {time} and {clipboard} in it are filled in when it is pasted.
type Snippet struct {
	Name string `toml:"name"`
	// Keyword, if set, is one word that shows the snippet in the bar when it is typed exactly.
	Keyword string `toml:"keyword,omitempty"`
	Text    string `toml:"text"`
}

// Shortcut is a hotkey that runs one row of the bar from anywhere, as pressing Enter on that row would.
type Shortcut struct {
	Keys string `toml:"keys"`
	// Target is the id of the row it runs ("app:...", "script:...", "cmd:settings:about", "timer:pomodoro").
	Target string `toml:"target"`
	// Title is the name the settings list shows for it, kept so the list still reads well when the row is gone (an app that was removed).
	Title string `toml:"title,omitempty"`
}

// Clipboard holds the settings of the clipboard history.
type Clipboard struct {
	// Enabled switches the history on. It is off until the user turns it on, because it records what is copied.
	Enabled bool `toml:"enabled"`
	// Ignore are programs whose copies are never kept ("Notepad", "MyVault.exe"), beside the password
	// managers the history already leaves out.
	Ignore []string `toml:"ignore,omitempty"`
	// Hotkey, if set, opens the bar already listing what was copied ("Ctrl+Shift+V"). Empty means there is none.
	Hotkey string `toml:"hotkey,omitempty"`
}

// Dictation holds the settings of dictation.
type Dictation struct {
	// Enabled switches dictation on: its key is watched and the microphone set up. Off until the person turns it on.
	Enabled bool `toml:"enabled"`
	// Model is the speech model, by id: one of DictationModels.
	Model string `toml:"model"`
	// Device is where the model runs: "auto" (the graphics card if there is one) or "cpu".
	Device string `toml:"device"`
	// Key is the chord held to talk or tapped to talk hands-free ("Ctrl+Win", "RightAlt", "Ctrl+F9").
	Key string `toml:"key"`
	// UnloadAfterMinutes is how long the model stays in memory after the last dictation; 0 means it is never unloaded.
	UnloadAfterMinutes int `toml:"unload_after_minutes"`
	// KeepHistory saves what was dictated, where and when, to be searched later; off, nothing is kept.
	KeepHistory bool `toml:"keep_history"`
	// HistoryDays deletes dictations older than this; 0 keeps them for good.
	HistoryDays int `toml:"history_days"`
	// API serves the speech model to programs on this computer at 127.0.0.1:APIPort, in the shape of OpenAI's transcription
	// API (internal/speechapi), behind a key kept in the credential store. Off until the person turns it on.
	API     bool `toml:"api"`
	APIPort int  `toml:"api_port"`
}

// DictationModels are the speech models' ids (internal/asr's Models, which a test there keeps in step), the default first.
var DictationModels = []string{"parakeet-light", "parakeet", "whisper-turbo"}

// DictationDevices are where the speech model may run.
var DictationDevices = []string{"auto", "cpu"}

// Notes holds the settings of the notes window.
type Notes struct {
	// Hotkey, if set, opens the notes from anywhere and closes them again ("Ctrl+Alt+N"). Empty means there is none.
	Hotkey string `toml:"hotkey,omitempty"`
}

// Chat holds the settings of Omni AI.
type Chat struct {
	// Enabled switches Omni AI on: the model is downloaded and `ask` opens the chat. Off until the person turns it on.
	Enabled bool `toml:"enabled"`
	// Hotkey, if set, opens the chat window from anywhere ("Ctrl+Alt+A"). Empty means there is none.
	Hotkey string `toml:"hotkey,omitempty"`
	// Load is when the model is put in memory: one of ChatLoads.
	Load string `toml:"load"`
	// UnloadAfterMinutes is how long the model stays in memory after the last answer; 0 means it is never unloaded.
	UnloadAfterMinutes int `toml:"unload_after_minutes"`
	// ContextTokens is the size of the model's context window, one of ChatContexts.
	ContextTokens int `toml:"context_tokens"`
	// KeepHistory saves conversations as files; off, a conversation is forgotten when its window closes.
	KeepHistory bool `toml:"keep_history"`
	// HistoryDays deletes saved conversations not touched for this long; 0 keeps them for good.
	HistoryDays int `toml:"history_days"`
	// Thinking lets the model reason before it answers: slower, and sometimes better.
	Thinking bool `toml:"thinking"`
	// WebSearch lets the model look things up on the web while it answers: its search words go to DuckDuckGo and the pages it
	// reads are fetched from their sites. Off until the person switches it on, from the chat's + menu.
	WebSearch bool `toml:"web_search"`
	// Tools are the groups of local tools the model may use ("files", "clipboard", "notes", "activity", "script:<file name>"),
	// switched on from the + menu; none at first. Nothing leaves the computer for them, but with WebSearch also on the model
	// could put what a tool returned into its search words. A group that no longer exists (a deleted script) is ignored.
	Tools []string `toml:"tools"`
	// AlwaysRun are the groups whose tools that change something (a new note, a script) run without asking first.
	AlwaysRun []string `toml:"always_run"`
	// MCP lets other AI apps on this computer (Claude Desktop, Cursor, VS Code) use the tools in MCPTools that only read,
	// through `omni mcp` (internal/mcp). What they read goes wherever that app sends it.
	MCP bool `toml:"mcp"`
	// MCPTools are the groups of tools those apps may use, by the names Tools uses; none at first, and apart from Tools: what
	// Omni AI reads stays here, what another app reads may not.
	MCPTools []string `toml:"mcp_tools"`
	// OnTop keeps the chat window above other windows.
	OnTop bool `toml:"on_top"`
	// Custom asks the model at CustomURL (an OpenAI-style server: LM Studio or Ollama on this computer, or a cloud service) instead
	// of the bundled one. Off until the person chooses it; the key, if the server wants one, is in the credential store
	//. What the model is asked, and what the tools give it, goes to that server.
	Custom      bool   `toml:"custom"`
	CustomURL   string `toml:"custom_url,omitempty"`
	CustomModel string `toml:"custom_model,omitempty"`
}

// ChatLoads are the allowed values of Chat.Load: the model starts when it is first asked, or when Omni starts.
var ChatLoads = []string{"when_asked", "at_start"}

// ChatContexts are the allowed sizes of the model's context window, in tokens.
var ChatContexts = []int{4096, 8192, 16384, 32768}

// ChatUnloadMinutes are the allowed times before an idle model is unloaded; 0 is never.
var ChatUnloadMinutes = []int{1, 5, 10, 30, 60, 0}

// maxHistoryDays is the longest the history may be kept by days (a year); longer is "never" (0).
const maxHistoryDays = 365

// Search holds the settings of file search, the memory engine.
type Search struct {
	// Enabled turns file search on: the engine runs and the folders in Roots are indexed.
	Enabled bool `toml:"enabled"`
	// InLauncher puts files among the results of the default search. Off, the default search is only a launcher (apps,
	// the web, clipboard, snippets) and files are searched in the Files mode, reached with Tab or "file:". A file from
	// before the key existed gets it on when file search is on, so nobody loses what they had.
	InLauncher bool `toml:"in_launcher"`
	// GroupResults shows file results under a heading per kind of file, with the single best match first.
	GroupResults bool `toml:"group_results"`
	// Start says when the engine starts: with the launcher ("launch"), or when file search is first used and ends after it sat
	// idle ("search"), for someone who keeps files out of the default search and wants the model's video memory back meanwhile.
	Start string `toml:"start"`
	// UnloadAfterMinutes is how long the engine stays up after the last file search when Start is "search": one of
	// ChatUnloadMinutes, 0 meaning it stays until the launcher quits. Indexing in progress always keeps it.
	UnloadAfterMinutes int `toml:"unload_after_minutes"`
	// HoldIndexing keeps the folders from being indexed until the person presses "Start indexing": set when file search
	// is first downloaded, so the choices below are made before any picture is embedded. A file without the key (every
	// install made before it existed) indexes as it always did.
	HoldIndexing bool `toml:"hold_indexing,omitempty"`
	// DataDir is the folder the search engine, its models and the index are kept under (in engine and memory inside
	// it), chosen before file search is first downloaded. Empty means DataDir().
	DataDir string `toml:"data_dir,omitempty"`
	// PauseOnBattery holds indexing while the computer runs on its battery and goes on when it is plugged in. On by
	// default: a big sync would drain a laptop.
	PauseOnBattery bool `toml:"pause_on_battery"`
	// IndexBetween, as "22:00-07:00", limits indexing to those hours of the day (see Window); empty lets it work at any hour.
	IndexBetween string `toml:"index_between"`
	// Pace is how much of the time indexing may keep the GPU busy: one of Paces.
	Pace string `toml:"pace"`
	// PDFPages, Photos, Videos and Audio say what each kind of file is searched by: one of PDFPageModes, PhotoModes,
	// VideoModes and AudioModes, the first the default. Audio covers audio files and the soundtrack of videos.
	PDFPages string `toml:"pdf_pages"`
	Photos   string `toml:"photos"`
	Videos   string `toml:"videos"`
	Audio    string `toml:"audio"`
}

// StartModes are the allowed values of Search.Start, the default first.
var StartModes = []string{"launch", "search"}

// Paces are the allowed values of Search.Pace, from the most to the least demanding.
var Paces = []string{"fast", "balanced", "gentle"}

// The allowed values of the indexing choices, the default first. PDF pages: a page's picture is searched too when
// it looks visual (auto), always (all) or never (text). Photos and videos: by what they show (content) or by name.
// Audio: by what is said and played (content) or by name.
var (
	PDFPageModes = []string{"auto", "all", "text"}
	PhotoModes   = []string{"content", "name"}
	VideoModes   = []string{"name", "content"}
	AudioModes   = []string{"name", "content"}
)

type retiredSidecar struct {
	Dir string `toml:"dir"`
}

// Path is where the settings file lives for the current user.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locate the user config directory: %w", err)
	}
	return filepath.Join(dir, "Omni", "config.toml"), nil
}

// Load reads the settings file at path. If it does not exist it is created with the defaults.
func Load(path string) (Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		if err := cfg.Save(path); err != nil {
			return Config{}, err
		}
		return cfg, nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	decoder := toml.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("parse %s: %w", path, err)
	}
	cfg.Sidecar = nil
	cfg.UI.Lights, cfg.UI.BarAccent = nil, nil
	if cfg.UI.Theme == "glass2" { // the theme that replaced the first Glass kept its short name
		cfg.UI.Theme = "glass"
	}
	if slices.ContainsFunc(cfg.Roots, func(folder string) bool {
		return slices.ContainsFunc(cfg.Roots, func(root string) bool { return Inside(folder, root) })
	}) {
		cfg.UseRoots(cfg.Roots) // a file from before a folder inside a searched one was refused
	}
	if cfg.Search.Enabled && !bytes.Contains(data, []byte("in_launcher")) {
		cfg.Search.InLauncher = true
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("check %s: %w", path, err)
	}
	return cfg, nil
}

// Save writes the settings to path, creating the folder if needed. The file is written beside its
// final name and renamed over it, so a crash never leaves half a file.
func (c Config) Save(path string) error {
	body, err := toml.Marshal(c)
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create config folder: %w", err)
	}
	if err := atomicfile.Write(path, body); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

// Clone returns a copy that shares no slices with c.
func (c Config) Clone() Config {
	c.Roots = slices.Clone(c.Roots)
	c.Exclude = slices.Clone(c.Exclude)
	c.Off = slices.Clone(c.Off)
	c.Quicklinks = slices.Clone(c.Quicklinks)
	c.Clipboard.Ignore = slices.Clone(c.Clipboard.Ignore)
	c.Snippets = slices.Clone(c.Snippets)
	c.Shortcuts = slices.Clone(c.Shortcuts)
	c.Calendar.Feeds = slices.Clone(c.Calendar.Feeds)
	c.Timer.BlockSites = slices.Clone(c.Timer.BlockSites)
	c.Timer.BlockApps = slices.Clone(c.Timer.BlockApps)
	c.QuickOpen.Apps = slices.Clone(c.QuickOpen.Apps)
	return c
}

// Validate reports the first thing wrong with the settings.
func (c Config) Validate() error {
	if c.Hotkey == "" {
		return fmt.Errorf("hotkey must not be empty")
	}
	seen := map[string]string{}
	for _, root := range c.Roots {
		if !filepath.IsAbs(root) {
			return fmt.Errorf("root %q must be an absolute path", root)
		}
		id := SourceID(root)
		if other, dup := seen[id]; dup {
			return fmt.Errorf("root %q repeats %q", root, other)
		}
		seen[id] = root
		for _, outer := range c.Roots {
			if Inside(root, outer) {
				return fmt.Errorf("root %q is inside %q, which already searches it", root, outer)
			}
		}
	}
	for _, folder := range c.Off {
		if _, ok := seen[SourceID(folder)]; !ok {
			return fmt.Errorf("off %q is not a searched folder", folder)
		}
	}
	if c.Search.DataDir != "" && (!filepath.IsAbs(c.Search.DataDir) || strings.HasPrefix(filepath.VolumeName(c.Search.DataDir), `\\`)) {
		return fmt.Errorf("data_dir %q must be an absolute path on a local drive", c.Search.DataDir)
	}
	if _, err := ParseWindow(c.Search.IndexBetween); err != nil {
		return err
	}
	if err := c.validateWeb(); err != nil {
		return err
	}
	if q := c.QuickOpen; q.Count < QuickOpenMin || q.Count > QuickOpenMax || len(q.Apps) > QuickOpenMax {
		return fmt.Errorf("quick_open count must be %d to %d, with at most %d apps", QuickOpenMin, QuickOpenMax, QuickOpenMax)
	}
	for _, id := range c.QuickOpen.Apps {
		if id != "" && !strings.HasPrefix(id, "app:") {
			return fmt.Errorf("quick_open app %q must be an app id (app:...)", id)
		}
	}
	if !slices.Contains(Accents, c.UI.Accent) && !isHexColour(c.UI.Accent) {
		return fmt.Errorf("ui accent %q must be one of %s, or a colour written as #rrggbb", c.UI.Accent, strings.Join(Accents, ", "))
	}
	if err := c.validateSnippets(); err != nil {
		return err
	}
	if err := c.validateChat(); err != nil {
		return err
	}
	if err := c.validateHotkeys(); err != nil {
		return err
	}
	if err := c.validateDictation(); err != nil {
		return err
	}
	for _, program := range c.Clipboard.Ignore {
		if strings.TrimSpace(program) == "" {
			return fmt.Errorf("clipboard ignore: a program name must not be empty")
		}
	}
	for _, choice := range []struct {
		name, value string
		allowed     []string
	}{
		{"ui theme", c.UI.Theme, Themes},
		{"ui style", c.UI.Style, Styles},
		{"search pace", c.Search.Pace, Paces},
		{"search start", c.Search.Start, StartModes},
		{"pdf_pages", c.Search.PDFPages, PDFPageModes},
		{"photos", c.Search.Photos, PhotoModes},
		{"videos", c.Search.Videos, VideoModes},
		{"audio", c.Search.Audio, AudioModes},
	} {
		if !slices.Contains(choice.allowed, choice.value) {
			return fmt.Errorf("%s %q must be one of %s", choice.name, choice.value, strings.Join(choice.allowed, ", "))
		}
	}
	if !slices.Contains(ChatUnloadMinutes, c.Search.UnloadAfterMinutes) {
		return fmt.Errorf("search unload_after_minutes %d must be one of %v", c.Search.UnloadAfterMinutes, ChatUnloadMinutes)
	}
	for _, limit := range []struct {
		name          string
		value, lo, hi int
	}{
		{"timer focus_minutes", c.Timer.FocusMinutes, 1, 180},
		{"timer short_break_minutes", c.Timer.ShortBreakMinutes, 1, 60},
		{"timer long_break_minutes", c.Timer.LongBreakMinutes, 1, 120},
		{"timer rounds", c.Timer.Rounds, 1, 12},
	} {
		if limit.value < limit.lo || limit.value > limit.hi {
			return fmt.Errorf("%s %d must be between %d and %d", limit.name, limit.value, limit.lo, limit.hi)
		}
	}
	if len(c.Timer.PresetMinutes) > maxPresets {
		return fmt.Errorf("timer preset_minutes has %d lengths, at most %d", len(c.Timer.PresetMinutes), maxPresets)
	}
	for _, minutes := range c.Timer.PresetMinutes {
		if minutes < 1 || minutes > 24*60 {
			return fmt.Errorf("timer preset_minutes %d must be between 1 and %d", minutes, 24*60)
		}
	}
	ids := map[string]bool{}
	for _, feed := range c.Calendar.Feeds {
		switch {
		case feed.ID == "" || strings.ContainsAny(feed.ID, `/\. `):
			return fmt.Errorf("calendar feed id %q must be a plain word", feed.ID)
		case strings.TrimSpace(feed.Name) == "":
			return fmt.Errorf("calendar feed %q needs a name", feed.ID)
		case ids[feed.ID]:
			return fmt.Errorf("calendar feed id %q is used twice", feed.ID)
		}
		ids[feed.ID] = true
	}
	for _, folder := range c.Exclude {
		if !filepath.IsAbs(folder) {
			return fmt.Errorf("excluded folder %q must be an absolute path", folder)
		}
		inside := false
		for _, root := range c.Roots {
			inside = inside || len(ExcludedUnder(root, []string{folder})) > 0
		}
		if !inside {
			return fmt.Errorf("excluded folder %q is not inside any root", folder)
		}
	}
	return nil
}

// validateHotkeys refuses one combination for two jobs: the second job to claim it is named, so the message says which to change.
// Dictation's key counts too: it keeps its keys from the program in front, so a hotkey with the same keys would never fire.
// A dictation key that only begins a hotkey (Ctrl+Shift and Ctrl+Shift+V) is fine: it is cancelled at the next key, which
// goes through, and the pill waits long enough not to show.
func (c Config) validateHotkeys() error {
	jobs := []struct{ name, owner, keys string }{
		{"launcher", "the launcher's own", c.Hotkey},
		{"clipboard", "the clipboard's", c.Clipboard.Hotkey},
		{"chat", "the chat's", c.Chat.Hotkey},
		{"notes", "the notes'", c.Notes.Hotkey},
	}
	for _, s := range c.Shortcuts {
		switch {
		case strings.TrimSpace(s.Keys) == "":
			return fmt.Errorf("a shortcut needs a hotkey")
		case strings.TrimSpace(s.Target) == "":
			return fmt.Errorf("the shortcut %q needs something to run", s.Keys)
		}
		jobs = append(jobs, struct{ name, owner, keys string }{"shortcut", "another shortcut's", s.Keys})
	}
	jobs = append(jobs, struct{ name, owner, keys string }{"dictation", "dictation's", c.Dictation.Key})
	for i, job := range jobs {
		for _, earlier := range jobs[:i] {
			if job.keys != "" && sameKeys(job.keys, earlier.keys) {
				return fmt.Errorf("the %s hotkey %q is %s hotkey", job.name, job.keys, earlier.owner)
			}
		}
	}
	return nil
}

// sameKeys says whether two combinations hold the same keys, whatever their order, case and spelling ("Super" is Win), and
// whichever side of a modifier one of them names (RightCtrl+D is pressed as Ctrl+D).
func sameKeys(a, b string) bool {
	set := func(keys string) string {
		var parts []string
		for _, p := range strings.Split(strings.ReplaceAll(strings.ToLower(keys), " ", ""), "+") {
			if side := strings.TrimPrefix(strings.TrimPrefix(p, "left"), "right"); slices.Contains([]string{"ctrl", "shift", "alt", "win"}, side) {
				p = side // not the arrow keys Left and Right
			}
			switch p {
			case "control":
				p = "ctrl"
			case "super", "cmd", "meta", "windows":
				p = "win"
			case "option":
				p = "alt"
			}
			parts = append(parts, p)
		}
		slices.Sort(parts)
		return strings.Join(parts, "+")
	}
	return set(a) == set(b)
}

// validateDictation checks the dictation settings.
func (c Config) validateDictation() error {
	d := c.Dictation
	switch {
	case !slices.Contains(DictationModels, d.Model):
		return fmt.Errorf("dictation model %q must be one of %s", d.Model, strings.Join(DictationModels, ", "))
	case !slices.Contains(DictationDevices, d.Device):
		return fmt.Errorf("dictation device %q must be one of %s", d.Device, strings.Join(DictationDevices, ", "))
	case !slices.Contains(ChatUnloadMinutes, d.UnloadAfterMinutes):
		return fmt.Errorf("dictation unload_after_minutes %d must be one of %v", d.UnloadAfterMinutes, ChatUnloadMinutes)
	case d.HistoryDays < 0 || d.HistoryDays > maxHistoryDays:
		return fmt.Errorf("dictation history_days %d must be between 0 and %d", d.HistoryDays, maxHistoryDays)
	case d.APIPort < 1024 || d.APIPort > 65535:
		return fmt.Errorf("dictation api_port %d must be between 1024 and 65535", d.APIPort)
	}
	_, err := holdkey.Parse(d.Key)
	return err
}

// validateChat checks the Omni AI settings.
func (c Config) validateChat() error {
	chat := c.Chat
	switch {
	case !slices.Contains(ChatLoads, chat.Load):
		return fmt.Errorf("chat load %q must be one of %s", chat.Load, strings.Join(ChatLoads, ", "))
	case !slices.Contains(ChatUnloadMinutes, chat.UnloadAfterMinutes):
		return fmt.Errorf("chat unload_after_minutes %d must be one of %v", chat.UnloadAfterMinutes, ChatUnloadMinutes)
	case !slices.Contains(ChatContexts, chat.ContextTokens):
		return fmt.Errorf("chat context_tokens %d must be one of %v", chat.ContextTokens, ChatContexts)
	case chat.HistoryDays < 0 || chat.HistoryDays > maxHistoryDays:
		return fmt.Errorf("chat history_days %d must be between 0 and %d", chat.HistoryDays, maxHistoryDays)
	case chat.Custom && chat.CustomModel == "":
		return fmt.Errorf("chat custom_model must name the model to ask when custom is on")
	}
	if chat.Custom || chat.CustomURL != "" {
		if u, err := url.Parse(chat.CustomURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return fmt.Errorf("chat custom_url %q must be an http or https address", chat.CustomURL)
		}
	}
	return nil
}

// isHexColour says whether s is a colour written as "#rrggbb", the one form a colour picker gives and every page reads.
func isHexColour(s string) bool {
	if len(s) != 7 || s[0] != '#' {
		return false
	}
	for _, r := range s[1:] {
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			return false
		}
	}
	return true
}

// validateWeb checks the browser settings: a typo in a quicklink should fail loudly, not give a dead row.
func (c Config) validateWeb() error {
	if c.SearchURL != "" {
		if err := checkTemplate(c.SearchURL); err != nil {
			return fmt.Errorf("search_url: %w", err)
		}
	}
	seen := map[string]bool{}
	for _, link := range c.Quicklinks {
		switch {
		case link.Trigger == "" || strings.ContainsAny(link.Trigger, " \t:"):
			return fmt.Errorf("quicklink trigger %q must be one word without a colon", link.Trigger)
		case link.Title == "":
			return fmt.Errorf("quicklink %q needs a title", link.Trigger)
		case seen[strings.ToLower(link.Trigger)]:
			return fmt.Errorf("quicklink trigger %q is used twice", link.Trigger)
		}
		seen[strings.ToLower(link.Trigger)] = true
		if err := checkTemplate(link.URL); err != nil {
			return fmt.Errorf("quicklink %q: %w", link.Trigger, err)
		}
	}
	return nil
}

// validateSnippets checks the snippets: a name and a text each, and keywords that are one word, used once, and
// not a quicklink's trigger (both are typed in the same bar).
func (c Config) validateSnippets() error {
	names, keywords := map[string]bool{}, map[string]bool{}
	for _, link := range c.Quicklinks {
		keywords[strings.ToLower(link.Trigger)] = true
	}
	for _, snippet := range c.Snippets {
		name := strings.ToLower(strings.TrimSpace(snippet.Name))
		switch {
		case name == "":
			return fmt.Errorf("a snippet needs a name")
		case names[name]:
			return fmt.Errorf("snippet name %q is used twice", snippet.Name)
		case snippet.Text == "":
			return fmt.Errorf("snippet %q needs a text", snippet.Name)
		}
		names[name] = true
		if snippet.Keyword == "" {
			continue
		}
		word := strings.ToLower(snippet.Keyword)
		switch {
		case strings.ContainsAny(snippet.Keyword, " \t:"):
			return fmt.Errorf("snippet %q: the keyword %q must be one word without a colon", snippet.Name, snippet.Keyword)
		case keywords[word]:
			return fmt.Errorf("snippet %q: the keyword %q is already a quicklink trigger or another snippet's keyword", snippet.Name, snippet.Keyword)
		}
		keywords[word] = true
	}
	return nil
}

// checkTemplate says what is wrong with a web address template, if anything.
func checkTemplate(template string) error {
	if !strings.HasPrefix(template, "https://") && !strings.HasPrefix(template, "http://") {
		return fmt.Errorf("%q must start with https:// or http://", template)
	}
	if strings.Count(template, "{q}") != 1 {
		return fmt.Errorf("%q must contain {q} once, where the text goes", template)
	}
	return nil
}
