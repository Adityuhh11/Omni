// Command omni is the launcher: a global hotkey opens a search bar over the memory engine's index.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"omni"
	"omni/internal/aitools"
	"omni/internal/apps"
	"omni/internal/asr"
	"omni/internal/atlas"
	"omni/internal/autostart"
	"omni/internal/browsers"
	"omni/internal/calendar"
	"omni/internal/chat"
	"omni/internal/clipboard"
	"omni/internal/config"
	"omni/internal/dictation"
	"omni/internal/enginesetup"
	"omni/internal/files"
	"omni/internal/focus"
	"omni/internal/glass"
	"omni/internal/hotkey"
	"omni/internal/indexing"
	"omni/internal/llm"
	"omni/internal/mcp"
	"omni/internal/mcpconnect"
	"omni/internal/notes"
	"omni/internal/palette"
	"omni/internal/panel"
	"omni/internal/power"
	"omni/internal/scripts"
	"omni/internal/search"
	"omni/internal/secrets"
	"omni/internal/settings"
	"omni/internal/settingsui"
	"omni/internal/sidecar"
	"omni/internal/snippets"
	"omni/internal/soundoffer"
	"omni/internal/speechapi"
	"omni/internal/state"
	"omni/internal/status"
	"omni/internal/survey"
	"omni/internal/system"
	"omni/internal/timer"
	"omni/internal/tray"
	"omni/internal/update"
	"omni/internal/watcher"
	"omni/internal/web"
	"omni/internal/websearch"
)

// version is the build's version, set by scripts/release.ps1 with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if runHelper() {
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "mcp" { // an AI app started us to reach the running Omni: stdout is the protocol, no log
		if err := runMCPRelay(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) == 3 && os.Args[1] == asr.Command { // the launcher started us as its speech child: stdin and stdout are the protocol
		if err := asr.Serve(os.Stdin, os.Stdout, os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) == 2 && os.Args[1] == removeDataFlag {
		if err := runRemoveData(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := migrateEarlierVersions(); err != nil {
		fmt.Fprintln(os.Stderr, err) // the log is not open yet; the program still starts, with settings of its own
	}
	closeLog := setUpLog()
	defer closeLog()
	if err := run(finishUpdate()); err != nil {
		log.Print(err)
		closeLog()
		os.Exit(1)
	}
}

// runMCPRelay relays an AI app's MCP messages to the running Omni (internal/mcp).
func runMCPRelay() error {
	dir, err := config.DataDir()
	if err != nil {
		return err
	}
	return mcp.Relay(os.Stdin, os.Stdout, mcp.DefaultFile(dir))
}

const maxLogBytes = 5 << 20

// setUpLog sends the log to the file omni.log in config.LogDir() as well as to the
// console, if there is one: the release build has no console window, so the file is the only record.
func setUpLog() (closeLog func()) {
	logDir, err := config.LogDir()
	if err != nil {
		return func() {}
	}
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return func() {}
	}
	// One earlier log is kept, so the file never grows past about twice this.
	if info, err := os.Stat(filepath.Join(logDir, "omni.log")); err == nil && info.Size() > maxLogBytes {
		_ = os.Rename(filepath.Join(logDir, "omni.log"), filepath.Join(logDir, "omni.old.log"))
	}
	file, err := os.OpenFile(filepath.Join(logDir, "omni.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return func() {}
	}
	log.SetOutput(io.MultiWriter(file, bestEffort{os.Stderr}))
	log.Printf("omni starting (pid %d)", os.Getpid())
	return func() { _ = file.Close() }
}

// bestEffort ignores write errors: without a console (the release build) stderr is not a valid
// handle, and io.MultiWriter would otherwise stop before reaching the log file.
type bestEffort struct{ w io.Writer }

func (b bestEffort) Write(p []byte) (int, error) {
	_, _ = b.w.Write(p)
	return len(p), nil
}

// finishUpdate is the start of a launcher that an update has just put in place: it was started with "--wait-for <the
// old launcher's process id>", and waits for that one to end (a second launcher while the first still runs would only hand
// over to it and exit). It also deletes the program the update moved aside. It says whether this start follows an update.
func finishUpdate() (afterUpdate bool) {
	if pid, ok := update.WaitForArg(os.Args[1:]); ok {
		afterUpdate = true
		if !update.WaitForExit(pid, 15*time.Second) {
			log.Printf("update: the earlier launcher (process %d) was still running after 15 s; starting anyway", pid)
		}
		log.Print("update: started as the new launcher")
	}
	if exe, err := os.Executable(); err == nil {
		if err := update.RemoveOld(exe); err != nil {
			log.Printf("update: could not delete the earlier program: %v", err)
		}
	}
	return afterUpdate
}

func run(afterUpdate bool) error {
	path, err := config.Path()
	if err != nil {
		return err
	}
	_, statErr := os.Stat(path)
	firstRun := os.IsNotExist(statErr) // no settings file yet: this is the first start on this machine
	store, err := settings.Open(path)
	if err != nil {
		return err
	}
	cfg := store.Get()
	assets, err := fs.Sub(omni.Frontend, "frontend/dist")
	if err != nil {
		return err
	}

	// A second launch (the shortcut clicked again) does not start a second launcher or engine: it
	// exits right inside application.New and the running one shows the search bar instead.
	dataDir, err := config.DataDir()
	if err != nil {
		return err
	}
	logDir, err := config.LogDir()
	if err != nil {
		return err
	}
	var bar *panel.Panel
	iconDir := filepath.Join(dataDir, "icons")
	catalog := apps.NewCatalog(filepath.Join(dataDir, "apps.json"), iconDir)
	// Everything below that needs the indexed folders asks the store when it needs them, so folders
	// added in the settings count at once.
	roots := func() []string { return store.Get().Roots }
	// A folder switched off in the settings is left out here, so search drops its files.
	// ponytail: filtered after the engine answers, so many hits in an off folder thin the list; an engine filter on several sources fixes that.
	sourceRoots := func() map[string]string {
		cfg := store.Get()
		byID := map[string]string{}
		for _, root := range cfg.Roots {
			if !slices.Contains(cfg.Off, root) {
				byID[config.SourceID(root)] = root
			}
		}
		return byID
	}
	thumbnails := files.Thumbnails(roots, filepath.Join(dataDir, "thumbs"))
	icons := apps.Icons(catalog.Index, iconDir)
	options := application.Options{
		Name: "Omni",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
			// /thumb serves picture thumbnails, /icon the icons of apps; anything else is the page.
			Middleware: func(next http.Handler) http.Handler {
				return thumbnails(icons(next))
			},
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:               instanceID(),
			OnSecondInstanceLaunch: func(application.SecondInstanceData) { bar.Show() },
		},
	}
	platformOptions(&options)
	app := application.New(options)
	platformSetup(app)

	// The engine dies with the launcher, even if the launcher is killed from the task manager; apps it opens do not.
	if err := sidecar.KillWithLauncher(); err != nil {
		log.Printf("the search engine will not be tied to the launcher's lifetime: %v", err)
	}
	// The tray line is rebuilt whenever the engine, the indexing or the hotkey changes. These
	// variables are all assigned before the goroutines that call refresh start.
	var (
		icon    *tray.Tray
		indexer *indexing.Manager
		engine  *sidecar.Supervisor
		// The engine's start at launch waits engineStartDelay (startEngineLate); a file search before then starts it at once.
		startPending atomic.Bool
	)
	refresh := func() {
		search := store.Get().Search
		icon.SetStatus(statusLine(bar.HotkeyError(), engine.Status(), indexer.Status(), search.HoldIndexing, search.Enabled && (search.Start == "search" || startPending.Load())))
		icon.SetPaused(indexer.Status().Paused)
	}
	layout, err := enginesetup.Locate(cfg.Search.DataDir)
	if err != nil {
		return err
	}
	engineSource, err := fs.Sub(omni.EngineSource, "sidecar")
	if err != nil {
		return err
	}
	// Turning file search on installs the engine in the background; when that has worked, file search is
	// switched on, which starts the engine (the store's subscriber below).
	var engineSwitch *sidecar.Switch // set below; an install that ends before the app has started finds it nil
	var demand *sidecar.OnDemand     // set below with the switch; nil until then
	var surveys *survey.Manager      // set below, before the engine runs
	// wake starts the engine for what the person just asked of file search, when it starts on demand (and does nothing otherwise).
	wake := func() {
		if demand != nil {
			demand.Use()
		}
	}
	setup := enginesetup.NewManager(enginesetup.NewInstaller(layout, engineSource), func(err error) {
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				log.Printf("installing file search failed: %v", err)
			}
			return
		}
		log.Print("file search is installed")
		if err := store.Update(func(c *config.Config) { c.Search.Enabled = true }); err != nil {
			log.Printf("switching file search on: %v", err)
		}
		if engineSwitch != nil && store.Get().Search.Enabled {
			engineSwitch.On() // an update at startup leaves the setting as it was, so the store's subscriber does not fire
		}
	})
	engine, err = sidecar.New(sidecar.Options{
		// Asked at each start: the folder can still be chosen until file search is first downloaded.
		Locate: func() (string, string, []string) {
			l := setup.Layout()
			return l.App(), l.Python(), l.Env()
		},
		Log: log.Writer(), OnChange: func(sidecar.Status) {
			refresh()
			if surveys != nil {
				surveys.Wake() // the engine may now be able to count
			}
		},
	})
	if err != nil {
		return err
	}
	var wasStopped atomic.Bool // indexing was paused, on battery or outside its hours at the last report
	indexer = indexing.New(engine.Client(), cfg.Roots,
		// A first download waits for "Start indexing" so the choices come before any picture is embedded.
		func() bool { return engine.Status().State == sidecar.StateReady && !store.Get().Search.HoldIndexing },
		func(indexing.Status) {
			refresh()
			st := indexer.Status() // with the pause, which the manager's own reports leave out
			// A stopped job does not keep an on-demand engine, so going on again needs it: the sync waits for it.
			if wasStopped.Swap(indexingStopped(st)) && !indexingStopped(st) && st.State == indexing.Waiting {
				wake()
			}
		})
	// Counting folders needs no model (POST /survey answers while it loads), so the guide's estimates need not wait for it.
	surveys = survey.New(engine.Client(), func() bool {
		state := engine.Status().State
		return state == sidecar.StateReady || state == sidecar.StateWarming
	})
	surveys.Set(cfg.Roots, cfg.Exclude)
	indexer.SetExclude(cfg.Exclude)
	indexer.SetPace(cfg.Search.Pace)
	indexer.SetOptions(indexOptions(cfg.Search))
	browser := web.New(cfg.Browser, cfg.SearchURL, cfg.Quicklinks)

	// What the bar has learned about its user (what was launched, and after typing what) lives beside the
	// settings.
	history, err := state.Open(filepath.Join(filepath.Dir(path), "state.json"))
	if err != nil {
		return err
	}
	// Pinned from the start, once: the two modes that nothing else in the bar leads to. They can be unpinned.
	if _, err := history.SeedPins("cmd:clipboard", "cmd:snippets"); err != nil {
		log.Printf("could not pin the clipboard and the snippets: %v", err)
	}

	bar = panel.New(app, cfg.Hotkey)
	opener := files.New(roots, bar.HideForLaunch) // opens files and shows them in Explorer
	bar.OnHotkeyError = refresh

	// What was copied is kept only while the history is switched on in the settings. Its own copies (a paste,
	// "copy path") carry this program's name and are not kept.
	clipStore, err := clipboard.OpenStore(filepath.Join(dataDir, "clipboard.json"))
	if err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate this program: %w", err)
	}
	clipEnabled := func() bool { return store.Get().Clipboard.Enabled }
	clips := clipboard.NewManager(clipStore,
		clipboard.NewWatcher(clipboard.NewSource(), clipStore, clipEnabled,
			func() []string { return store.Get().Clipboard.Ignore }, strings.TrimSuffix(filepath.Base(self), ".exe")),
		clipboard.NewPaster(app.Clipboard.SetText, bar.Previous, bar.Hide),
		clipEnabled)
	bar.OnShow = func() {
		// a copy a moment before the bar opened is in the list
		clips.Poll()
		// the setup guide's "try it now" notices the bar opening
		app.Event.Emit("bar:shown")
	}
	snips := snippets.New(func() []config.Snippet { return store.Get().Snippets },
		clipboard.NewPaster(app.Clipboard.SetText, bar.Previous, bar.Hide),
		func() string { clip, _ := clipboard.NewSource().Read(); return clip.Text })
	settingsWindow := settingsui.NewWindow(app)
	setupWindow := settingsui.NewSetupWindow(app)
	notesWindow := settingsui.NewNotesWindow(app)
	notesHistoryWindow := settingsui.NewNotesHistoryWindow(app)
	timerWindow := settingsui.NewTimerWindow(app)
	timerSetWindow := settingsui.NewTimerSetWindow(app)
	calendarWindow := settingsui.NewCalendarWindow(app)
	mapWindow := settingsui.NewMapWindow(app)
	dictationHistoryWindow := settingsui.NewDictationHistoryWindow(app)
	speech := newDictation(store, dataDir, self, settingsui.NewPillWindow(app), func(event string, data any) { app.Event.Emit(event, data) })
	transcription := &speechAPI{srv: &speechapi.Server{Transcribe: speech.Transcribe, Model: func() string { return store.Get().Dictation.Model }, Logf: log.Printf}}
	indexMap := atlas.New(atlas.Options{
		Engine: engine.Client(),
		Running: func() bool {
			state := engine.Status().State
			return state == sidecar.StateReady || state == sidecar.StateWarming
		},
		Install: func(ctx context.Context) error { return setup.InstallExtra(ctx, "map") },
		// Only offered while the engine runs, so it is started again whatever happened.
		Uninstall: func(ctx context.Context) error {
			engineSwitch.Off()
			defer engineSwitch.On()
			return setup.RemoveExtras(ctx)
		},
		Open: opener.Open,
		Show: mapWindow.Open,
	})
	// Calendars, read only: a feed's subscription address is a secret, so it is in the credential store, not config.toml.
	calendarAddress := func(id string) string { return "calendar-" + id }
	calendars := calendar.New(filepath.Join(dataDir, "calendar"), func() []config.CalendarFeed { return store.Get().Calendar.Feeds },
		func(id string) (string, error) { return secrets.Get(calendarAddress(id)) }, log.Printf)
	chatWindow := settingsui.NewChatWindow(app, func() bool { return store.Get().Chat.OnTop })
	// The Glass theme's card windows have the system's blur behind them, as the bar does.
	setGlass := func(on bool) {
		for _, w := range []*settingsui.Window{settingsWindow, notesWindow, notesHistoryWindow, chatWindow, timerWindow, timerSetWindow, calendarWindow, mapWindow, dictationHistoryWindow} {
			w.SetGlass(on)
		}
	}
	setGlass(store.Get().UI.Theme == "glass")
	// A notes folder that cannot be opened (read-only, a strange profile) costs the notes, not the launcher.
	noteStore, err := notes.Open(filepath.Join(filepath.Dir(path), "notes"))
	var noteBook palette.NoteBook
	if err != nil {
		log.Printf("notes are off: %v", err)
		noteStore = nil
	} else {
		noteBook = noteStore // not assigned when nil: a nil *Store inside the interface would not look nil to the bar
	}
	// Omni AI: the model's files and server (internal/llm) and the conversations (internal/chat). It is separate from file
	// search and needs nothing of it. A chats folder that cannot be opened costs the history, not the chat.
	chatLayout, err := llm.Locate(cfg.Search.DataDir)
	if err != nil {
		return err
	}
	var chatSvc *chat.Service // set below; the model reports to it once the app runs
	chatSetup := llm.NewSetup(chatLayout, func(err error) {
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				log.Printf("installing Omni AI failed: %v", err)
			}
			return
		}
		log.Print("Omni AI is installed")
		if err := store.Update(func(c *config.Config) { c.Chat.Enabled = true }); err != nil {
			log.Printf("switching Omni AI on: %v", err)
		}
	})
	chatModel := llm.NewServer(llm.Options{
		Layout:        chatSetup.Layout,
		ContextTokens: func() int { return store.Get().Chat.ContextTokens },
		IdleMinutes:   func() int { return store.Get().Chat.UnloadAfterMinutes },
		OnChange: func(st llm.Status) {
			if chatSvc != nil {
				chatSvc.ModelChanged(st)
			}
		},
		Logf: log.Printf,
	})
	chatStore, err := chat.Open(filepath.Join(filepath.Dir(path), "chats"))
	var chatHistory settingsui.ChatHistory
	if err != nil {
		log.Printf("conversations are not kept: %v", err)
		chatStore = nil
	} else {
		chatHistory = chatStore // not assigned when nil: a nil *Store inside the interface would not look nil
	}
	fileSearch := search.New(engine.Client(), sourceRoots, engine.Status) // the bar's and Omni AI's
	scriptFolder, err := scripts.Open(filepath.Join(filepath.Dir(path), "scripts"))
	if err != nil {
		log.Printf("scripts are off: %v", err)
	} else {
		speech.Svc.Rewrite = func(text string) (string, string, error) { // set before dictation's key is watched (speech.Apply, below)
			s, input, ok := scripts.ForDictation(scriptFolder.List(), text)
			if !ok {
				return "", "", nil
			}
			out, err := scripts.Run(context.Background(), s, input)
			return out, s.Title, err
		}
	}
	localTools := aitools.Deps{
		Files: fileSearch, Clips: clips, Browser: browsers.Search, Calendar: calendars,
		DictationHistory: speech.Svc.History, Transcribe: speech.Transcribe,
		Launches: func(since time.Time) []aitools.Launch {
			var out []aitools.Launch
			for _, u := range history.Since(since) {
				if app, ok := catalog.Index.Find(strings.TrimPrefix(u.ID, "app:")); ok {
					out = append(out, aitools.Launch{Name: app.Name, At: u.At})
				}
			}
			return out
		},
	}
	if noteStore != nil { // a nil *Store inside the interface would not look nil, and the notes tools would be offered
		localTools.Notes = noteStore
	}
	var scriptBox palette.ScriptBox
	if scriptFolder != nil { // not assigned when nil: a nil *Folder inside an interface would not look nil
		localTools.Scripts, scriptBox = scriptFolder, scriptFolder
	}
	mcpServer := &mcp.Server{Version: version, File: mcp.DefaultFile(dataDir), Tools: func() []chat.Local {
		var on []chat.Local
		for _, t := range localTools.Tools() {
			if slices.Contains(store.Get().Chat.MCPTools, t.Group) {
				on = append(on, t)
			}
		}
		return on
	}}
	setMCP := func(on bool) {
		if !on {
			mcpServer.Stop()
		} else if err := mcpServer.Start(); err != nil {
			log.Printf("MCP server: %v", err)
		}
	}
	setMCP(cfg.Chat.MCP)
	// The chat asks the bundled model, or the one the person pointed it at (a server of their own, or a service with a key).
	const customKeyName = "chat-custom-key"
	customKey := func() string { key, _ := secrets.Get(customKeyName); return key } // not stored: no key
	chatAsks := llm.Switch{Bundled: chatModel, Key: customKey, Custom: func() (string, string, bool) {
		c := store.Get().Chat
		return c.CustomURL, c.CustomModel, c.Custom
	}}
	chatSvc = chat.NewService(chat.Options{
		Store:        chatStore,
		Model:        chatAsks,
		Settings:     func() config.Chat { return store.Get().Chat },
		SetThinking:  func(on bool) error { return store.Update(func(c *config.Config) { c.Chat.Thinking = on }) },
		SetWebSearch: func(on bool) error { return store.Update(func(c *config.Config) { c.Chat.WebSearch = on }) },
		Web:          websearch.New(),
		Locals:       localTools.Tools,
		UpdateTools: func(change func(on, always []string) ([]string, []string)) error {
			return store.Update(func(c *config.Config) { c.Chat.Tools, c.Chat.AlwaysRun = change(c.Chat.Tools, c.Chat.AlwaysRun) })
		},
		Installed:    func() bool { return store.Get().Chat.Custom || chatSetup.Layout().Installed() },
		Emit:         func(event string, data any) { app.Event.Emit(event, data) },
		OpenSettings: func(section string) { settingsWindow.OpenAt(section) },
		Logf:         log.Printf,
	})
	openChat := func() {
		chatWindow.Open()
		chatSvc.Warm()
	}
	// The chat's own hotkey shows the window and closes it again when it is the one in use.
	chatKey := hotkey.NewSlot(app.GlobalShortcut)
	toggleChat := func() {
		chatWindow.Toggle()
		chatSvc.Warm()
	}
	// The notes hotkey works the same way: it shows the window and closes it again when it is the one in use.
	notesKey := hotkey.NewSlot(app.GlobalShortcut)
	// The hotkeys the person made for apps, scripts and the like each run a row of the bar, as Enter on it would. The bar's
	// service is made below; a hotkey is only pressed after the program has started.
	var paletteSvc *palette.Service
	keepPalette := func(s *palette.Service) *palette.Service { paletteSvc = s; return s }
	shortcuts := hotkey.NewSet(app.GlobalShortcut, func(target string) {
		go func() { // the hotkey arrives on the main thread, and launching waits for another program
			if err := paletteSvc.Do(target, "open", ""); err != nil {
				log.Printf("hotkey for %s: %v", target, err)
			}
		}()
	})
	// The timer lives here, not in its window: the window opens when one starts and closes when it ends.
	countdown := timer.New(
		func() config.Timer { return store.Get().Timer },
		func(timer.State) { system.Beep() },
		func(active bool) {
			if active {
				timerWindow.Open()
			} else {
				timerWindow.Close()
			}
		})
	// During a focus period the window in front is hidden if it is a site or program the person listed, and the timer shows.
	focusGuard := &focus.Guard{
		Focusing: countdown.Focusing,
		Running:  countdown.WhenRunning,
		Rules:    func() config.Timer { return store.Get().Timer },
		OnBlock:  func(string) { timerWindow.Open() },
		Logf:     log.Printf,
	}
	var checker *update.Checker
	checker = update.NewChecker(version, func() bool { return store.Get().BetaUpdates }, func() {
		release, _ := checker.Found()
		icon.SetUpdate(release.Version)
	})
	togglePause := func() {
		if indexer.Status().Paused {
			indexer.Resume()
		} else {
			indexer.Pause()
		}
	}
	icon = tray.New(app, bar.Show, notesWindow.Open, openChat, settingsWindow.Open, setupWindow.Open, func() { wake(); indexer.Rescan() }, togglePause)
	for _, service := range []application.Service{
		application.NewService(panel.NewService(bar)),
		application.NewService(&glass.Service{}),
		application.NewService(status.New(store.Get, bar.HotkeyError, engine.Status, indexer.Status)),
		application.NewService(fileSearch),
		application.NewService(indexMap),
		application.NewService(opener),
		application.NewService(keepPalette(palette.With(palette.New(catalog, history, browser, opener, clips, snips, func(section string) { settingsWindow.OpenAt(section) }, bar.HideForLaunch), palette.Extras{
			QuickOpen: func() config.QuickOpen { return store.Get().QuickOpen },
			Copy: func(text string) error {
				if !clipboard.OwnCopy(func() bool { return app.Clipboard.SetText(text) }) { // the history must not keep what this program copied
					return errors.New("the clipboard is in use by another program; try again")
				}
				return nil
			},
			RunSystem: system.Run,
			Notes:     noteBook,
			OpenNote:  notesWindow.OpenAt,
			Assistant: chatSvc,
			AskChat: func(text string) {
				chatSvc.Ask(text)
				chatWindow.OpenAt("new")
			},
			OpenChat:             chatWindow.OpenAt,
			Timer:                countdown,
			OpenTimer:            timerSetWindow.Open,
			Calendar:             calendars,
			OpenCalendar:         calendarWindow.Open,
			OpenDictationHistory: dictationHistoryWindow.Open,
			Join:                 browser.Open,
			Scripts:              scriptBox,
			RunScript:            scripts.Run,
			Paste:                clipboard.NewPaster(app.Clipboard.SetText, bar.Previous, bar.Hide).Paste,
			Sound: &soundoffer.Service{
				Settings: store, Surveys: surveys, Waivers: history, Now: time.Now,
				// An engine from before audio search would refuse the sync the choice starts: it is offered after the update.
				Ready: func() bool { return engine.Status().State == sidecar.StateReady && !setup.State().NeedsUpdate },
				OnCPU: func() bool { return engine.Status().Device == "cpu" },
			},
		}))),
		application.NewService(notes.NewService(noteStore, notes.Windows{SetOnTop: notesWindow.SetAlwaysOnTop, OpenNote: notesWindow.OpenAt, OpenHistory: notesHistoryWindow.Open})),
		application.NewService(timer.NewService(countdown)),
		application.NewService(calendar.NewService(calendars, browser.Open, func() { settingsWindow.OpenAt("calendar") })),
		application.NewService(settingsui.NewCalendar(settingsui.CalendarOptions{
			Store:         store,
			Calendar:      calendars,
			SetAddress:    func(id, address string) error { return secrets.Set(calendarAddress(id), address) },
			DeleteAddress: func(id string) error { return secrets.Delete(calendarAddress(id)) },
			Open:          calendarWindow.Open,
			SaveFile: func(name string) (string, error) {
				return app.Dialog.SaveFile().SetFilename(name).AddFilter("Calendar", "*.ics").PromptForSingleSelection()
			},
		})),
		application.NewService(chatSvc),
		application.NewService(settingsui.NewOmniAI(settingsui.OmniAIOptions{
			Store:        store,
			Setup:        chatSetup,
			Model:        chatModel,
			History:      chatHistory,
			ClearHistory: func() error { _, err := chatSvc.ClearHistory(); return err },
			RebindHotkey: func(accelerator string) error { return chatKey.Rebind(accelerator, toggleChat) },
			HotkeyError:  chatKey.Error,
			OpenFolder:   openFolder,
			Tools:        func() []chat.ToolGroup { return chatSvc.Info().Tools },
			SetTool:      chatSvc.SetTool,
			SetAlwaysRun: chatSvc.SetAlwaysRun,
			ScriptsDir:   filepath.Join(filepath.Dir(path), "scripts"),
			AddScript: func(n scripts.New) (string, error) {
				if scriptFolder == nil {
					return "", errors.New("the scripts folder could not be opened")
				}
				return scriptFolder.Add(n)
			},
			PickScript: func() (string, error) {
				return app.Dialog.OpenFile().CanChooseFiles(true).CanChooseDirectories(false).SetTitle("Choose a script to add").PromptForSingleSelection()
			},
			CustomKey:    customKey,
			SetCustomKey: func(key string) error { return secrets.Set(customKeyName, key) },
		})),
		application.NewService(settingsui.NewDictation(settingsui.DictationOptions{
			Store: store, Setup: speech.Setup, Loaded: speech.Engine.Device, Unload: speech.Engine.Stop,
			Count: speech.Count, ClearHistory: speech.ClearHistory, OpenHistory: dictationHistoryWindow.Open,
			Problem: speech.Problem, Supported: dictationSupported, Capture: speech.Capture,
			APIKey: transcription.Key, APIProblem: transcription.Problem,
			NewAPIKey: func() (string, error) { return transcription.NewKey(store.Get().Dictation) },
		})),
		application.NewService(&dictation.HistoryService{History: speech.History}),
		application.NewService(settingsui.NewMCP(settingsui.MCPOptions{Store: store, Tools: localTools.Tools, Self: self, Apps: mcpconnect.Apps, Connect: mcpconnect.Connect, Disconnect: mcpconnect.Disconnect})),
		application.NewService(settingsui.New(settingsui.Options{
			Store:    store,
			Setup:    setup,
			Indexing: indexer,
			Surveys:  surveys,
			Rebind:   bar.Rebind,
			PickFolder: func() (string, error) {
				return app.Dialog.OpenFile().CanChooseDirectories(true).CanChooseFiles(false).
					SetTitle("Choose a folder to search").PromptForSingleSelection()
			},
			Browsers:    web.Installed,
			Shortcuts:   shortcuts,
			ForgetUsage: history.ForgetUses,
			Apps: func() []settingsui.AppChoice {
				var choices []settingsui.AppChoice
				for _, a := range catalog.Index.All() {
					choices = append(choices, settingsui.AppChoice{ID: "app:" + a.ID, Name: a.Name, Program: apps.Program(a)})
				}
				slices.SortFunc(choices, func(a, b settingsui.AppChoice) int {
					return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
				})
				return choices
			},
			OpenFolder:           openFolder,
			Clipboard:            clips,
			RebindClipboard:      func(accelerator string) error { return bar.RebindFill(accelerator, "clip: ") },
			ClipboardHotkeyError: bar.FillError,
			RebindNotes:          func(accelerator string) error { return notesKey.Rebind(accelerator, notesWindow.Toggle) },
			NotesHotkeyError:     notesKey.Error,
			Updates:              checker,
			Installer:            update.NewInstaller(filepath.Join(dataDir, "update")),
			ExePath:              self,
			Restart: func() error {
				if err := update.StartNew(self, os.Getpid()); err != nil {
					return err
				}
				app.Quit()
				return nil
			},
			OpenURL:      browser.Open,
			Open:         settingsWindow.Open,
			OpenSetup:    setupWindow.Open,
			Autostart:    autostart.Enabled,
			SetAutostart: autostart.Set,
			Engine:       engine.Status,
			LogDir:       logDir,
			Place:        setup,
			Version:      version,
		})),
	} {
		app.RegisterService(service)
	}

	// The engine and the indexer report to the tray, which only exists once the app is running.
	ctx, stop := context.WithCancel(context.Background())
	engineSwitch = sidecar.NewSwitch(ctx, engine)
	// An engine from an older version is never started: its API no longer matches what this launcher sends.
	engineWanted := func(c config.Config) bool {
		st := setup.State()
		return c.Search.Enabled && st.Installed && !st.NeedsUpdate && !st.Installing
	}
	// With "start when I search", the engine (and the video memory its model holds) waits for the first file search and ends after
	// the idle minutes the person chose ([search] unload_after_minutes); indexing in progress keeps it, and a restart finds the folders' changes by syncing on the way up.
	demand = sidecar.NewOnDemand(engineSwitch,
		// Until the delayed start at launch has run, a file search starts the engine as "start when I search" would.
		func() bool {
			c := store.Get()
			return (c.Search.Start == "search" || startPending.Load()) && engineWanted(c)
		},
		func() bool { return engine.Status().State != sidecar.StateOff },
		func() bool { return engine.Status().State == sidecar.StateFailed },
		// A paused job waits (it can be all day, outside the hours chosen) without holding the model; it is redone when it goes on.
		func() bool { st := indexer.Status(); return st.State == indexing.Indexing && !indexingStopped(st) },
		func() time.Duration { return time.Duration(store.Get().Search.UnloadAfterMinutes) * time.Minute })
	fileSearch.OnDemand(demand.Use)
	go demand.Watch(ctx)

	// The watcher follows the folders: it is started again whenever they change.
	var watchMu sync.Mutex
	var stopWatching context.CancelFunc
	watchFolders := func(folders []string) {
		watchMu.Lock()
		defer watchMu.Unlock()
		if stopWatching != nil {
			stopWatching()
		}
		var watchCtx context.Context
		watchCtx, stopWatching = context.WithCancel(ctx)
		// A file that appears, moves or goes is in the index a few seconds after the folder goes
		// quiet (and within 30 s even if it never does).
		go watcher.Watch(watchCtx, folders, 3*time.Second, 30*time.Second, indexer.Changed)
	}

	// What the settings window changes takes effect here. The hotkey is not here: the window rebinds it
	// first and only saves the change if that worked.
	store.Subscribe(func(old, updated config.Config) {
		browser.Update(updated.Browser, updated.SearchURL, updated.Quicklinks)
		if old.UI != updated.UI {
			app.Event.Emit("ui:look", updated.UI) // every open window repaints
		}
		if old.UI.Theme != updated.UI.Theme {
			setGlass(updated.UI.Theme == "glass")
		}
		if old.Search.Pace != updated.Search.Pace {
			indexer.SetPace(updated.Search.Pace)
		}
		if old.Search.PauseOnBattery != updated.Search.PauseOnBattery {
			indexer.SetPauseOnBattery(updated.Search.PauseOnBattery)
		}
		if old.Search.IndexBetween != updated.Search.IndexBetween {
			indexer.SetWindow(indexWindow(updated.Search.IndexBetween))
		}
		if old.Search.HoldIndexing != updated.Search.HoldIndexing {
			refresh() // the tray says whether file search waits to be started
			wake()    // "Start indexing" needs the engine
		}
		if old.Search.Start != updated.Search.Start {
			refresh()
		}
		if indexOptions(old.Search) != indexOptions(updated.Search) {
			indexer.SetOptions(indexOptions(updated.Search))
			indexer.Rescan() // the engine processes again only the kinds of file whose choice changed
			wake()
		}
		if !slices.Equal(old.Roots, updated.Roots) || !slices.Equal(old.Exclude, updated.Exclude) {
			indexer.SetFolders(updated.Roots, updated.Exclude)
			surveys.Set(updated.Roots, updated.Exclude)
			watchFolders(updated.Roots)
			wake()
		}
		if !reflect.DeepEqual(old.Chat, updated.Chat) {
			chatSvc.Refresh()
			if old.Chat.MCP != updated.Chat.MCP {
				setMCP(updated.Chat.MCP)
			}
			icon.SetChat(updated.Chat.Enabled)
			if old.Chat.UnloadAfterMinutes != updated.Chat.UnloadAfterMinutes {
				chatModel.Rearm()
			}
			if old.Chat.Enabled && !updated.Chat.Enabled {
				chatModel.Unload()
			}
			if old.Chat.OnTop != updated.Chat.OnTop {
				chatWindow.SetAlwaysOnTop(updated.Chat.OnTop)
			}
			if updated.Chat.Enabled && updated.Chat.Load == "at_start" && (!old.Chat.Enabled || old.Chat.Load != "at_start") {
				chatSvc.Warm()
			}
		}
		if old.Dictation != updated.Dictation {
			go speech.Apply(old.Dictation, updated.Dictation) // setting the microphone up takes up to a second
		}
		if old.Dictation.API != updated.Dictation.API || old.Dictation.APIPort != updated.Dictation.APIPort {
			go transcription.Apply(updated.Dictation) // the credential store can be slow
		}
		if old.Search.DataDir != updated.Search.DataDir { // the folder chosen for the downloads holds the chat model as well
			if layout, err := llm.Locate(updated.Search.DataDir); err != nil {
				log.Print(err)
			} else if err := chatSetup.Move(layout); err != nil {
				log.Printf("Omni AI stays where it is: %v", err)
			}
		}
		if want := engineWanted(updated); want != engineWanted(old) {
			if !want {
				engineSwitch.Off()
			} else if updated.Search.Start != "search" {
				engineSwitch.On()
			}
		} else if want && old.Search.Start != updated.Search.Start && updated.Search.Start != "search" {
			engineSwitch.On() // back to starting with the launcher; the other way, the idle check ends the engine within a minute
		}
	})

	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		if firstRun {
			// The launcher has no window of its own, so a first start would show nothing at all: open the setup
			// guide, which says what this is and where the hotkey is.
			go func() {
				time.Sleep(time.Second)
				setupWindow.Open()
			}()
		} else if afterUpdate {
			// The window the update was started from went with the old launcher: show the new version on its About page.
			go func() {
				time.Sleep(time.Second)
				settingsWindow.OpenAt("about")
			}()
		}
		if st := setup.State(); cfg.Search.Enabled && st.Installed && st.NeedsUpdate {
			// Updating the launcher leaves the engine of the old version on disk; bring it up to date before it runs.
			log.Print("file search is from an older version; updating it")
			engineSwitch.Off()
			if err := setup.Start(); err != nil {
				log.Printf("updating file search: %v", err)
			}
		} else if engineWanted(cfg) && cfg.Search.Start != "search" {
			startPending.Store(true)
			go startEngineLate(ctx, &startPending, func() bool { c := store.Get(); return engineWanted(c) && c.Search.Start != "search" }, engineSwitch.On)
		} else {
			engineSwitch.Off()
		}
		if hotkey := cfg.Clipboard.Hotkey; hotkey != "" {
			// Registering a hotkey asks the main thread, which is the thread running this handler: from a goroutine, like
			// the panel's own hotkey, or the launcher would wait for itself.
			go func() {
				if err := bar.RebindFill(hotkey, "clip: "); err != nil {
					log.Print(err)
					bar.SetFillError(err.Error())
				}
			}()
		}
		icon.SetChat(cfg.Chat.Enabled)
		go chatSvc.Housekeeping()
		go speech.Apply(config.Dictation{Model: cfg.Dictation.Model, Device: cfg.Dictation.Device}, cfg.Dictation)
		if cfg.Dictation.API {
			go transcription.Apply(cfg.Dictation)
		}
		go speech.Prune()
		if len(cfg.Shortcuts) > 0 {
			go shortcuts.Apply(settingsui.ShortcutBindings(cfg.Shortcuts)) // like the others: registering asks the main thread, which is running this handler
		}
		if hk := cfg.Notes.Hotkey; hk != "" {
			go func() {
				if err := notesKey.Rebind(hk, notesWindow.Toggle); err != nil {
					log.Print(err)
					notesKey.SetError(err.Error())
				}
			}()
		}
		if hk := cfg.Chat.Hotkey; hk != "" {
			go func() { // like the other hotkeys: registering asks the main thread, which is running this handler
				if err := chatKey.Rebind(hk, toggleChat); err != nil {
					log.Print(err)
					chatKey.SetError(err.Error())
				}
			}()
		}
		if cfg.Chat.Enabled && cfg.Chat.Load == "at_start" {
			go func() {
				time.Sleep(15 * time.Second) // never on the way to the first bar
				chatSvc.Warm()
			}()
		}
		// Set here, not with the other indexer settings: being unplugged reports a change, and the tray is not made yet there.
		indexer.WatchBattery(power.OnBattery)
		indexer.SetPauseOnBattery(cfg.Search.PauseOnBattery)
		indexer.SetWindow(indexWindow(cfg.Search.IndexBetween))
		go indexer.Run(ctx)
		go countdown.Run(ctx)
		go focusGuard.Run(ctx)
		go calendars.Run(ctx)
		go surveys.Run(ctx)
		go clips.Run(ctx)
		go checker.Run(ctx, func() bool { return store.Get().CheckUpdates })
		// The list of installed apps is served from its cache at once and rebuilt in the background,
		// again whenever a program is installed or removed.
		go catalog.Run(ctx)
		go watcher.Watch(ctx, apps.WatchedFolders(), 3*time.Second, 30*time.Second, func(string) { catalog.Refresh() })
		watchFolders(cfg.Roots)
	})

	runErr := app.Run()

	stop()
	mcpServer.Stop()
	chatModel.Unload()
	stopped := make(chan struct{})
	go func() { engineSwitch.Wait(); close(stopped) }()
	select {
	case <-stopped:
	case <-time.After(10 * time.Second):
		log.Print("the search engine did not stop in time")
	}
	return runErr
}

// indexWindow is the hours indexing may work in; the settings were validated, so a text that does not parse cannot be here.
func indexWindow(text string) *config.Window {
	w, _ := config.ParseWindow(text)
	return w
}

// indexingStopped says indexing waits for the person, the charger or its hours.
func indexingStopped(st indexing.Status) bool {
	return st.Paused || st.WaitingForPower || st.WaitingForWindow != ""
}

// indexOptions are the indexing choices of the settings in the engine's terms.
func indexOptions(s config.Search) sidecar.IndexOptions {
	return sidecar.IndexOptions{PDFPages: s.PDFPages, Photos: s.Photos, Videos: s.Videos, Audio: s.Audio}
}

// statusLine is the one sentence the tray shows about the launcher, most urgent problem first.
func statusLine(hotkeyError string, engine sidecar.Status, index indexing.Status, held, asleep bool) string {
	switch {
	case hotkeyError != "":
		return hotkeyError
	case engine.State == sidecar.StateOff && asleep:
		return "File search starts when you search for a file."
	case engine.State == sidecar.StateOff:
		return "File search is off. Open Settings to turn it on."
	case engine.State == sidecar.StateFailed:
		return engine.Message
	case engine.State != sidecar.StateReady:
		return "Search is starting up..."
	case held:
		return "File search is ready. Open Settings to choose what to index."
	}
	return index.String()
}

// instanceID is what makes a second launcher hand over to the first one. OMNI_INSTANCE (for checks in a clean profile,
// beside the launcher in use, with APPDATA and LOCALAPPDATA pointed at an empty folder) gives the second its own.
func instanceID() string {
	id := "com.adityuhh11.omni.launcher"
	if other := os.Getenv("OMNI_INSTANCE"); other != "" {
		id += "." + other
	}
	return id
}
