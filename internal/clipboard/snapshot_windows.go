package clipboard

import (
	"errors"
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procEnumClipboardFormats = user32.NewProc("EnumClipboardFormats")
	procEmptyClipboard       = user32.NewProc("EmptyClipboard")
	procSetClipboardData     = user32.NewProc("SetClipboardData")
	procGlobalAlloc          = kernel32.NewProc("GlobalAlloc")
	procGlobalFree           = kernel32.NewProc("GlobalFree")
)

// GDI formats hold handles to objects, not memory, and cannot be copied as bytes. Windows makes the bitmap again from the
// DIB a copied picture always carries, so leaving them out loses nothing.
var gdiFormats = map[uint32]bool{2: true, 3: true, 9: true, 14: true, 0x82: true, 0x8E: true} // BITMAP, METAFILEPICT, PALETTE, ENHMETAFILE, DSPBITMAP, DSPENHMETAFILE

// maxSnapshot is the most a snapshot copies of one format; a larger one fails the snapshot rather than lose part of it.
const maxSnapshot = 256 << 20

// Snapshot is what was on the clipboard, format by format, so dictation can paste through the clipboard and put the
// person's own copy back afterwards.
type Snapshot struct{ formats []savedFormat }

type savedFormat struct {
	id   uint32
	data []byte
}

// Save copies every format on the clipboard that lives in memory: text, pictures, HTML, rich text, files.
func Save() (Snapshot, error) {
	runtime.LockOSThread() // the clipboard is opened and closed by the same thread
	defer runtime.UnlockOSThread()
	if err := openClipboard(); err != nil {
		return Snapshot{}, err
	}
	defer closeClipboard()
	var s Snapshot
	for f := uint32(0); ; {
		r, _, _ := procEnumClipboardFormats.Call(uintptr(f))
		if f = uint32(r); f == 0 {
			break
		}
		if gdiFormats[f] {
			continue
		}
		data, present, err := globalBytes(f, maxSnapshot)
		if err != nil {
			return Snapshot{}, fmt.Errorf("save the clipboard: %w", err)
		}
		if present {
			s.formats = append(s.formats, savedFormat{id: f, data: data})
		}
	}
	return s, nil
}

// Restore puts the snapshot back, marked so clipboard histories (Windows' own and Omni's) do not keep it a second time.
func (s Snapshot) Restore() error {
	if len(s.formats) == 0 {
		return replace(nil)
	}
	return replace(append(s.formats, savedFormat{id: registerFormat(formatExclude)}))
}

// SetPrivateText puts text on the clipboard marked so clipboard histories do not keep it: dictated text is in dictation's
// own history, and a copy in Windows' clipboard history would outlive deleting it there.
func SetPrivateText(text string) error {
	u, err := windows.UTF16FromString(text)
	if err != nil {
		return fmt.Errorf("put the text on the clipboard: %w", err)
	}
	data := unsafe.Slice((*byte)(unsafe.Pointer(&u[0])), len(u)*2)
	return replace([]savedFormat{{id: cfUnicodeText, data: data}, {id: registerFormat(formatExclude)}})
}

// replace empties the clipboard and writes the formats; one with no data is a marker.
func replace(formats []savedFormat) error {
	runtime.LockOSThread() // the clipboard is opened and closed by the same thread
	defer runtime.UnlockOSThread()
	if err := openClipboard(); err != nil {
		return err
	}
	defer closeClipboard()
	if ok, _, err := procEmptyClipboard.Call(); ok == 0 {
		return fmt.Errorf("empty the clipboard: %w", err)
	}
	for _, f := range formats {
		if err := setFormat(f); err != nil {
			return err
		}
	}
	return nil
}

func setFormat(f savedFormat) error {
	const gmemMoveable = 0x0002
	size := max(len(f.data), 1)
	h, _, err := procGlobalAlloc.Call(gmemMoveable, uintptr(size))
	if h == 0 {
		return fmt.Errorf("clipboard memory: %w", err)
	}
	if len(f.data) > 0 {
		locked, _, _ := procGlobalLock.Call(h)
		if locked == 0 {
			procGlobalFree.Call(h)
			return errors.New("could not write the clipboard's memory")
		}
		// locked is the address of memory Windows owns, valid until the unlock.
		copy(unsafe.Slice((*byte)(*(*unsafe.Pointer)(unsafe.Pointer(&locked))), len(f.data)), f.data)
		procGlobalUnlock.Call(h)
	}
	if r, _, err := procSetClipboardData.Call(uintptr(f.id), h); r == 0 {
		procGlobalFree.Call(h) // the clipboard took ownership only on success
		return fmt.Errorf("write clipboard format %d: %w", f.id, err)
	}
	return nil
}
