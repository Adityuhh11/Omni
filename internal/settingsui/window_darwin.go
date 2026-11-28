package settingsui

import (
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// platformWindow adds what only a Mac needs to a window's options: the windows the page draws itself (the cards and the timer) are on a clear
// window, which a Mac only gives when asked (a transparent backdrop, and a borderless window rather than a titled one with its title bar hidden),
// or there is an opaque plate behind the page's rounded edge.
func platformWindow(options *application.WebviewWindowOptions, spec windowSpec) {
	if spec.card || spec.overlay {
		options.Mac = application.MacWindow{Backdrop: application.MacBackdropTransparent, CornerType: application.MacWindowCornerTypeSquare}
	}
}

// keepForeground shows the window. ponytail: dictation's Mac milestone makes the pill a non-activating panel.
func keepForeground(show func()) { show() }

// makePassive and setCloaked do nothing yet: the pill comes to the Mac with dictation's milestone.
func makePassive(unsafe.Pointer) {}

func setCloaked(unsafe.Pointer, bool) error { return nil }
