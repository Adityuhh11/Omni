package settingsui

import (
	"fmt"
	"log"
	"time"
	"unsafe"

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
}

var (
	user32                    = windows.NewLazySystemDLL("user32.dll")
	procGetForegroundWindow   = user32.NewProc("GetForegroundWindow")
	procSetForegroundWindow   = user32.NewProc("SetForegroundWindow")
	procGetWindowLongW        = user32.NewProc("GetWindowLongW")
	procSetWindowLongW        = user32.NewProc("SetWindowLongW")
	procSetWindowPos          = user32.NewProc("SetWindowPos")
	procDwmSetWindowAttribute = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
)

// makePassive keeps a click from ever activating the window and cloaks it until Reveal. The extended style is added to
// Wails' own after the window exists: replacing it (WindowsWindow.ExStyle) made a layered window, which Wails' frameless
// drawing does not support, and it showed as a white box with a tool window's close button.
func makePassive(hwnd unsafe.Pointer) {
	const gwlExStyle, noActivate = ^uintptr(19), 0x8000000 // GWL_EXSTYLE is -20
	style, _, _ := procGetWindowLongW.Call(uintptr(hwnd), gwlExStyle)
	procSetWindowLongW.Call(uintptr(hwnd), gwlExStyle, style|noActivate)
	if err := setCloaked(hwnd, true); err != nil {
		log.Printf("pill: %v", err)
	}
}

// setCloaked hides the window from sight and input through DWM, as the search bar is hidden, or shows it again; neither
// changes which window has the keyboard. Shown again, the window is also put back on top of the windows that stay on top,
// without activating it: one that appeared since would otherwise cover it, and a window that only stops being cloaked
// neither moves nor changes, so WebView2 may go on treating its page as hidden and leave it unpainted.
func setCloaked(hwnd unsafe.Pointer, on bool) error {
	const dwmwaCloak = 13
	var value uint32
	if on {
		value = 1
	}
	if hr, _, _ := procDwmSetWindowAttribute.Call(uintptr(hwnd), dwmwaCloak, uintptr(unsafe.Pointer(&value)), 4); int32(hr) < 0 {
		return fmt.Errorf("cloak the window: %w", windows.Errno(hr))
	}
	if on {
		return nil
	}
	const noSize, noMove, noActivate, showWindow = 0x1, 0x2, 0x10, 0x40
	hwndTopmost := ^uintptr(0) // HWND_TOPMOST is -1
	if ok, _, err := procSetWindowPos.Call(uintptr(hwnd), hwndTopmost, 0, 0, 0, 0, noSize|noMove|noActivate|showWindow); ok == 0 {
		return fmt.Errorf("bring the window to the top: %w", err)
	}
	return nil
}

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
