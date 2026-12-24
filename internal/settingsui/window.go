package settingsui

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"omni/internal/dock"
)

// windowSpec is what tells the settings window, the setup guide, the notes window, the chat and the timer apart: all are the
// same page host, each opened on its own route.
type windowSpec struct {
	name, title, route  string
	width, height       int
	minWidth, minHeight int
	// onTop keeps the window above other windows.
	onTop bool
	// card makes a window with no frame, title bar or buttons: a clear window whose page draws its own rounded card, edge,
	// close button and the part that drags it. It stays resizable (the page's edges do that).
	card bool
	// overlay makes a small window with no frame and no taskbar button that sits at the right edge of the screen: the
	// timer. The page draws its own rounded outline on the clear window and says which part drags it.
	overlay bool
	// passive is dictation's pill: an overlay at the bottom middle of the screen that never takes the keyboard, since what is
	// dictated is pasted into the window that has it. It is made once and never hidden: it is cloaked while there is nothing to
	// show (Reveal), which hides it from sight and from the mouse, and showing it again does not activate it.
	passive bool
	// warm keeps a spare window, built and hidden, once the window has been opened: the next opening shows a page that is already
	// loaded (about 200 ms faster than building one). The spare costs a web view's memory for as long as the program runs.
	warm bool
}

var (
	settingsSpec = windowSpec{name: "settings", title: "Omni Settings", route: "settings", width: 860, height: 620, minWidth: 680, minHeight: 480, card: true, warm: true}
	setupSpec    = windowSpec{name: "setup", title: "Set up Omni", route: "setup", width: 720, height: 660, minWidth: 600, minHeight: 520, card: true}
	// A note is a window to keep in a corner while writing: small, and it can be made smaller. The notes' history is a page of its own.
	notesSpec        = windowSpec{name: "notes", title: "Omni Notes", route: "notes", width: 560, height: 460, minWidth: 300, minHeight: 200, onTop: true, card: true}
	notesHistorySpec = windowSpec{name: "notes-history", title: "Omni Notes history", route: "notes-history", width: 460, height: 560, minWidth: 340, minHeight: 300, card: true}
	// The chat is as wide as the search bar (720) and shorter than it is wide.
	chatSpec = windowSpec{name: "chat", title: "Omni AI", route: "chat", width: 720, height: 540, minWidth: 520, minHeight: 380, onTop: true, card: true}
	// The calendar shows a week: seven columns want more width than the notes.
	calendarSpec = windowSpec{name: "calendar", title: "Omni Calendar", route: "calendar", width: 980, height: 660, minWidth: 720, minHeight: 460, card: true, warm: true}
	// The map of the index: a card whose page is one canvas, larger than the calendar (more room, more map).
	mapSpec   = windowSpec{name: "map", title: "Omni Map", route: "map", width: 1100, height: 760, minWidth: 640, minHeight: 440, card: true}
	timerSpec = windowSpec{name: "timer", title: "Omni Timer", route: "timer", width: 280, height: 104, onTop: true, overlay: true}
	// Where a timer is set, by hand: it closes when the timer starts, and the overlay above takes over.
	timerSetSpec = windowSpec{name: "timer-set", title: "Set a timer", route: "timer-set", width: 560, height: 430, minWidth: 440, minHeight: 400, card: true}
	// Dictation's history is a list to search, like the notes' history, a little wider for where each one went.
	dictationHistorySpec = windowSpec{name: "dictation-history", title: "Omni Dictation history", route: "dictation-history", width: 560, height: 600, minWidth: 380, minHeight: 320, card: true}
	// The pill is wide enough for a short message when a dictation fails, and tall enough for a light round it (Pill.svelte).
	pillSpec = windowSpec{name: "pill", title: "Omni Dictation", route: "pill", width: 360, height: 112, onTop: true, overlay: true, passive: true}
)

// cardRadius is the corners of the card the page draws on a clear window (lib/Card.svelte, Timer.svelte); the blur behind it has the same.
const cardRadius = 26

// overlayMargin is the gap between the timer and the right edge of the screen, and its top is a fifth of the way down.
const overlayMargin = 16

// pillMargin is the gap between the pill's window and the bottom of the work area (above the taskbar); the pill stands 34 above the
// window's own bottom.
const pillMargin = 20

// Window opens one of the program's windows. It is built the first time it is asked for, so the hotkey path never
// pays for it, and a second request brings the open one forward. The lock only guards which window is open: calls into Wails
// are made without it, because a window closing runs a handler that takes the lock too.
type Window struct {
	app  *application.App
	spec windowSpec
	// onTop, when set, decides whether the window is above other windows each time it is built; the default otherwise.
	onTop func() bool

	build sync.Mutex // one window is made at a time, so two requests at once cannot make two

	mu    sync.Mutex
	win   *application.WebviewWindow
	spare *application.WebviewWindow // built and hidden, for the next opening (see windowSpec.warm); guarded by build
	count int                        // Wails wants every window name to be new
	glass bool                       // the system's blur is behind the page (the Glass theme)
}

// SetGlass puts the system's blur behind the page of a window drawn as a card (the Glass theme), or takes it away: on the window
// in use and on the hidden spare, so the next opening has it too. A window built later starts with it. Windows with a frame of
// their own are left alone.
func (w *Window) SetGlass(on bool) {
	if !w.spec.card && !w.spec.overlay {
		return
	}
	w.mu.Lock()
	w.glass = on
	win := w.win
	w.mu.Unlock()
	if win != nil {
		setGlass(win.NativeWindow(), on, cardRadius)
	}
	w.build.Lock()
	spare := w.spare
	w.build.Unlock()
	if spare != nil {
		setGlass(spare.NativeWindow(), on, cardRadius)
	}
}

// NewWindow returns a Window for app.
func NewWindow(app *application.App) *Window { return &Window{app: app, spec: settingsSpec} }

// NewSetupWindow returns the Window of the first-run guide.
func NewSetupWindow(app *application.App) *Window { return &Window{app: app, spec: setupSpec} }

// NewNotesWindow returns the Window of the notes: small, resizable and above other windows until the person says otherwise.
func NewNotesWindow(app *application.App) *Window { return &Window{app: app, spec: notesSpec} }

// NewNotesHistoryWindow returns the Window that lists every note.
func NewNotesHistoryWindow(app *application.App) *Window {
	return &Window{app: app, spec: notesHistorySpec}
}

// NewChatWindow returns the Window of Omni AI: resizable and above other windows until the person says otherwise.
func NewChatWindow(app *application.App, onTop func() bool) *Window {
	return &Window{app: app, spec: chatSpec, onTop: onTop}
}

// NewCalendarWindow returns the Window of the calendar.
func NewCalendarWindow(app *application.App) *Window { return &Window{app: app, spec: calendarSpec} }

// NewMapWindow returns the Window of the map of the index.
func NewMapWindow(app *application.App) *Window { return &Window{app: app, spec: mapSpec} }

// NewTimerWindow returns the Window of the timer overlay.
func NewTimerWindow(app *application.App) *Window { return &Window{app: app, spec: timerSpec} }

// NewTimerSetWindow returns the Window where a timer is set.
func NewTimerSetWindow(app *application.App) *Window { return &Window{app: app, spec: timerSetSpec} }

// NewDictationHistoryWindow returns the Window of the dictation history.
func NewDictationHistoryWindow(app *application.App) *Window {
	return &Window{app: app, spec: dictationHistorySpec}
}

// NewPillWindow returns the Window of dictation's pill.
func NewPillWindow(app *application.App) *Window { return &Window{app: app, spec: pillSpec} }

func (w *Window) current() *application.WebviewWindow {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.win
}

// Open shows the window.
func (w *Window) Open() { w.OpenAt("") }

// OpenAt shows the window on the section (or note) with this id, the first one if it is empty. An open window switches
// to it through its address (the page listens for the change), so a page opened from the bar is never the wrong one.
func (w *Window) OpenAt(section string) {
	w.build.Lock()
	defer w.build.Unlock()
	if win := w.current(); win != nil {
		win.Show()
		win.UnMinimise()
		if !w.spec.overlay {
			win.Focus()
		}
		w.goTo(win, section)
		return
	}
	win := w.spare
	if win != nil { // a page that is already loaded: showing it is all that is left
		w.spare = nil
	} else {
		win = w.create(section, false)
	}
	w.adopt(win)
	if w.spec.passive {
		keepForeground(func() { win.Show() })
		makePassive(win.NativeWindow())
	} else {
		win.Show()
	}
	if !w.spec.overlay {
		win.Focus() // the timer must not take the keyboard from whatever is being worked in
	}
	if w.spec.warm {
		w.goTo(win, section)                  // a new window was made on its section; a spare was made on none
		time.AfterFunc(time.Second, w.refill) // after the window in use has settled
	}
}

// goTo points an open window at a section (or note): the page listens for the change of address.
func (w *Window) goTo(win *application.WebviewWindow, section string) {
	if section != "" {
		win.ExecJS(fmt.Sprintf("location.hash = %q", "#"+w.spec.route+"/"+section))
	}
}

// refill makes the spare window, hidden, unless there is one or the window is not one that keeps a spare.
func (w *Window) refill() {
	w.build.Lock()
	defer w.build.Unlock()
	if w.spare == nil {
		w.spare = w.create("", true)
	}
}

// create builds a window on the section, shown unless hidden. It is not the window in use until adopt.
func (w *Window) create(section string, hidden bool) *application.WebviewWindow {
	w.mu.Lock()
	w.count++
	name := fmt.Sprintf("%s-%d", w.spec.name, w.count)
	w.mu.Unlock()
	url := "/#" + w.spec.route
	if section != "" {
		url += "/" + section
	}
	options := application.WebviewWindowOptions{
		Name:             name,
		Title:            w.spec.title,
		Width:            w.spec.width,
		Height:           w.spec.height,
		MinWidth:         w.spec.minWidth,
		MinHeight:        w.spec.minHeight,
		AlwaysOnTop:      w.spec.onTop && (w.onTop == nil || w.onTop()),
		URL:              url,
		BackgroundColour: application.NewRGBA(0, 0, 0, 255),
		Hidden:           hidden,
	}
	if w.spec.card {
		options.Frameless = true
		options.BackgroundType = application.BackgroundTypeTransparent
		options.BackgroundColour = application.NewRGBA(0, 0, 0, 0)
	}
	if w.spec.overlay {
		options.Frameless = true
		options.DisableResize = true
		options.BackgroundType = application.BackgroundTypeTransparent
		options.BackgroundColour = application.NewRGBA(0, 0, 0, 0)
		if screen := w.app.Screen.GetPrimary(); screen != nil {
			options.Screen = screen
			options.InitialPosition = application.WindowXY
			options.X = screen.WorkArea.Width - w.spec.width - overlayMargin
			options.Y = screen.WorkArea.Height / 5
			if w.spec.passive { // ponytail: the primary screen; the screen in use if people dictate on another
				options.X = (screen.WorkArea.Width - w.spec.width) / 2
				options.Y = screen.WorkArea.Height - w.spec.height - pillMargin
			}
		}
	}
	platformWindow(&options, w.spec)
	return w.app.Window.NewWithOptions(options)
}

// adopt makes win the window in use: it counts as open until it closes.
func (w *Window) adopt(win *application.WebviewWindow) {
	if !w.spec.overlay { // the timer is a small overlay, not a window to switch to
		dock.Counter.Opened()
	}
	win.OnWindowEvent(events.Common.WindowClosing, func(*application.WindowEvent) {
		if !w.spec.overlay {
			dock.Counter.Closed()
		}
		w.mu.Lock()
		if w.win == win { // not a newer window that replaced this one
			w.win = nil
		}
		w.mu.Unlock()
	})
	// The native window exists once it is shown; the blur goes under it then.
	win.OnWindowEvent(events.Common.WindowShow, func(*application.WindowEvent) {
		w.mu.Lock()
		on := w.glass && w.win == win
		w.mu.Unlock()
		if on {
			setGlass(win.NativeWindow(), true, cardRadius)
		}
	})
	w.mu.Lock()
	w.win = win
	on := w.glass
	w.mu.Unlock()
	if on { // a spare built before the Glass theme was chosen, or one whose native window is already there
		setGlass(win.NativeWindow(), true, cardRadius)
	}
}

// Reveal shows a passive window, or cloaks it: it stays where it is, out of sight and out of the mouse's way, and showing it
// again does not take the keyboard.
func (w *Window) Reveal(on bool) {
	win := w.current()
	if win == nil {
		if on {
			log.Printf("%s: nothing to show, the window is not open", w.spec.name)
		}
		return
	}
	if err := setCloaked(win.NativeWindow(), !on); err != nil {
		log.Printf("%s: %v", w.spec.name, err)
	}
}

// Close closes the window if it is open. It is forgotten at once, so opening again straight after builds a new one instead of
// reusing the one that is closing.
func (w *Window) Close() {
	w.mu.Lock()
	win := w.win
	w.win = nil
	w.mu.Unlock()
	if win != nil {
		win.Close()
	}
}

// Toggle is what a hotkey does: it closes the window when it is the one in use, and opens it otherwise.
func (w *Window) Toggle() {
	if win := w.current(); win != nil && win.IsFocused() {
		w.Close()
		return
	}
	w.Open()
}

// SetAlwaysOnTop keeps the window above other windows, or lets them cover it. Without an open window it does nothing.
func (w *Window) SetAlwaysOnTop(on bool) {
	if win := w.current(); win != nil {
		win.SetAlwaysOnTop(on)
	}
}
