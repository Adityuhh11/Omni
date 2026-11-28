package settingsui

import (
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
)

// platformWindow adds what only Windows needs to a window's options: a dark title bar for a window that has one, and no frame decorations for the
// ones the page draws itself (the cards and the timer, which also has no taskbar button).
func platformWindow(options *application.WebviewWindowOptions, spec windowSpec) {
	options.Windows = application.WindowsWindow{Theme: application.Dark}
	if spec.card {
		options.Windows = application.WindowsWindow{DisableFramelessWindowDecorations: true}
	}
	if spec.overlay {
		options.Windows = application.WindowsWindow{HiddenOnTaskbar: true, DisableFramelessWindowDecorations: true}
	}
	if spec.passive {
		// The whole extended style, since Wails takes this in place of its own: no activation, above everything, no taskbar
		// button, and the mouse goes through (layered and transparent, as IgnoreMouseEvents sets them).
		const controlParent, topmost, toolWindow, noActivate, layered, transparent = 0x10000, 0x8, 0x80, 0x8000000, 0x80000, 0x20
		options.Windows.ExStyle = controlParent | topmost | toolWindow | noActivate | layered | transparent
	}
}

var (
	user32                  = windows.NewLazySystemDLL("user32.dll")
	procGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
)

// keepForeground runs show and gives the keyboard back to the window that had it, if showing took it. Wails shows a window
// with SW_SHOW, which activates it even with WS_EX_NOACTIVATE set; the pill is shown once, when dictation is switched on.
func keepForeground(show func()) {
	before, _, _ := procGetForegroundWindow.Call()
	show()
	if before == 0 {
		return
	}
	for range 10 { // the activation can arrive a moment after Show returns
		if now, _, _ := procGetForegroundWindow.Call(); now != before {
			procSetForegroundWindow.Call(before) // we are the foreground process now, so Windows allows it
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
}
