package holdkey

import (
	"fmt"
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32                  = windows.NewLazySystemDLL("user32.dll")
	procSetWindowsHookEx    = user32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx = user32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx      = user32.NewProc("CallNextHookEx")
	procGetMessage          = user32.NewProc("GetMessageW")
	procPostThreadMessage   = user32.NewProc("PostThreadMessageW")
	procSendInput           = user32.NewProc("SendInput")
	procGetAsyncKeyState    = user32.NewProc("GetAsyncKeyState")
)

const (
	whKeyboardLL  = 13
	wmKeyDown     = 0x0100
	wmSysKeyDown  = 0x0104
	wmQuit        = 0x0012
	llkhfInjected = 0x10
	// vkMask is a key code Windows leaves unassigned: pressing it between Win's press and release keeps Start shut, and
	// Alt's keeps the menu bar unfocused.
	vkMask = 0xE8
)

// kbdHook is KBDLLHOOKSTRUCT.
type kbdHook struct {
	VK, Scan, Flags, Time uint32
	Extra                 uintptr
}

// hooked is what the running hook feeds each key to: dictation's machine, or the settings' recorder. Only the hook's own thread
// touches it: the system calls the callback on the thread that installed the hook, inside its GetMessage.
var hooked func(k Key, down bool) Result

// callback is made once: Go can make only a limited number of callbacks in a process's life.
var callback = windows.NewCallback(func(code int, wParam, lParam uintptr) uintptr {
	if code < 0 {
		return next(code, wParam, lParam)
	}
	k := *(**kbdHook)(unsafe.Pointer(&lParam)) // the system's memory, valid for this call
	if k.Flags&llkhfInjected != 0 {            // our own Ctrl+V and masks, and other programs' typing
		return next(code, wParam, lParam)
	}
	r := hooked(Key(k.VK), wParam == wmKeyDown || wParam == wmSysKeyDown)
	if r.Mask && mask(uint16(k.VK)) {
		return 1 // the release was sent again, after the mask
	}
	if r.Swallow {
		return 1
	}
	return next(code, wParam, lParam)
})

// isDown asks the system whether a key is down. Inside the hook it answers as of before the key being reported.
func isDown(k Key) bool {
	r, _, _ := procGetAsyncKeyState.Call(uintptr(k))
	return r&0x8000 != 0
}

func next(code int, wParam, lParam uintptr) uintptr {
	r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, lParam)
	return r
}

// Hook watches every key press in the system for the chord and sends what dictation must do to events, never waiting on
// it. stop removes the hook. One hook at a time: stop the old one before hooking a new chord.
func Hook(chord []Slot, events chan<- Event) (stop func(), err error) {
	m := New(chord)
	m.IsDown = isDown
	return install(func(k Key, down bool) Result {
		r := m.Key(k, down, time.Now())
		if r.Event != None {
			select {
			case events <- r.Event:
			default: // dictation is behind; dropping one event beats Windows dropping the hook
			}
		}
		return r
	})
}

// Capture records the next chord pressed anywhere for the settings (Recorder): the keys pressed meanwhile reach no program, so
// Win opens no Start menu. It ends with "" on Esc, when cancel closes, or after wait, so a forgotten recording never keeps the
// keyboard. Dictation's own hook must be stopped first.
func Capture(cancel <-chan struct{}, wait time.Duration) (string, error) {
	var r Recorder
	done := make(chan struct{})
	stop, err := install(func(k Key, down bool) Result {
		swallow, end := r.Key(k, down)
		if end {
			select {
			case <-done:
			default:
				close(done)
			}
		}
		return Result{Swallow: swallow}
	})
	if err != nil {
		return "", err
	}
	defer stop()
	select {
	case <-done: // the recorder writes nothing once done, and closing done published what it wrote
		return r.Chord()
	case <-cancel:
	case <-time.After(wait):
	}
	return "", nil
}

// install runs a keyboard hook that feeds every key to feed on a thread of its own, until stop.
func install(feed func(Key, bool) Result) (stop func(), err error) {
	started := make(chan error, 1)
	var thread uint32
	go func() {
		runtime.LockOSThread() // the hook belongs to this thread, and its messages arrive only here
		defer runtime.UnlockOSThread()
		thread = windows.GetCurrentThreadId()
		hooked = feed
		h, _, err := procSetWindowsHookEx.Call(whKeyboardLL, callback, 0, 0)
		if h == 0 {
			started <- fmt.Errorf("install keyboard hook: %w", err)
			return
		}
		defer procUnhookWindowsHookEx.Call(h)
		started <- nil
		var msg [48]byte // MSG; only WM_QUIT is ever posted here
		for {
			if r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&msg[0])), 0, 0, 0); int32(r) <= 0 {
				return
			}
		}
	}()
	if err := <-started; err != nil {
		return nil, err
	}
	return func() { procPostThreadMessage.Call(uintptr(thread), wmQuit, 0, 0) }, nil
}

// keyInput is INPUT for a keyboard event on 64-bit Windows (40 bytes).
type keyInput struct {
	Type  uint32
	_     uint32
	VK    uint16
	Scan  uint16
	Flags uint32
	Time  uint32
	_     uint32
	Extra uintptr
	_     [8]byte
}

// mask types the unassigned key and then the modifier's release, so the system sees Win+(nothing) instead of Win alone.
// false means nothing was typed and the original release must go through, or the modifier would stay down.
func mask(vk uint16) bool {
	const keyboard, extended, keyUp = 1, 0x1, 0x2
	flags := uint32(keyUp)
	if Key(vk) == LWin || Key(vk) == RWin || Key(vk) == RAlt {
		flags |= extended
	}
	events := []keyInput{
		{Type: keyboard, VK: vkMask},
		{Type: keyboard, VK: vkMask, Flags: keyUp},
		{Type: keyboard, VK: vk, Flags: flags},
	}
	sent, _, _ := procSendInput.Call(uintptr(len(events)), uintptr(unsafe.Pointer(&events[0])), unsafe.Sizeof(keyInput{}))
	return sent == uintptr(len(events))
}
