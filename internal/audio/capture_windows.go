package audio

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The WASAPI objects are used through their vtables; the indexes are the methods' order in the Windows SDK headers.
var (
	clsidMMDeviceEnumerator = windows.GUID{Data1: 0xBCDE0395, Data2: 0xE52F, Data3: 0x467C, Data4: [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}}
	iidIMMDeviceEnumerator  = windows.GUID{Data1: 0xA95664D2, Data2: 0x9614, Data3: 0x4F35, Data4: [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}}
	iidIAudioClient         = windows.GUID{Data1: 0x1CB9AD4C, Data2: 0xDBFA, Data3: 0x4C32, Data4: [8]byte{0xB1, 0x78, 0xC2, 0xF5, 0x68, 0xA7, 0x03, 0xB2}}
	iidIAudioCaptureClient  = windows.GUID{Data1: 0xC8ADBD64, Data2: 0xE71E, Data3: 0x48A0, Data4: [8]byte{0xA4, 0xDE, 0x18, 0x5C, 0x39, 0x5C, 0xD3, 0x17}}

	procCoCreateInstance = windows.NewLazySystemDLL("ole32.dll").NewProc("CoCreateInstance")
)

const (
	release                  = 2
	enumGetDefaultEndpoint   = 4
	deviceActivate           = 3
	clientInitialize         = 3
	clientStart              = 10
	clientStop               = 11
	clientReset              = 12
	clientSetEventHandle     = 13
	clientGetService         = 14
	captureGetBuffer         = 3
	captureReleaseBuffer     = 4
	captureGetNextPacketSize = 5

	eCapture, eConsole = 1, 0
	clsctxAll          = 0x17
	// Shared mode, an event per packet, and the system's converter to our format.
	streamFlags     = 0x00040000 | 0x80000000 | 0x08000000 // EVENTCALLBACK | AUTOCONVERTPCM | SRC_DEFAULT_QUALITY
	bufferDuration  = 200 * 10000                          // 200 ms in 100 ns units
	bufferSilent    = 0x2
	waveFormatFloat = 3
)

// waveFormat is WAVEFORMATEX; the system reads its first 18 bytes, cbSize 0.
type waveFormat struct {
	Tag, Channels       uint16
	Rate, BytesPerSec   uint32
	BlockAlign, Bits, _ uint16
}

// call invokes method i of a COM object and turns a failed HRESULT into an error.
func call(obj uintptr, i int, what string, args ...uintptr) error {
	// A COM object's first word points at its vtable. Reading obj through its address keeps vet quiet: this is COM's
	// memory, which Go's collector never moves.
	vtbl := *(**[16]uintptr)(unsafe.Pointer(*(**uintptr)(unsafe.Pointer(&obj))))
	hr, _, _ := syscall.SyscallN(vtbl[i], append([]uintptr{obj}, args...)...)
	if int32(hr) < 0 {
		return fmt.Errorf("%s: %w", what, windows.Errno(hr))
	}
	return nil
}

func releaseObj(obj uintptr) {
	if obj != 0 {
		call(obj, release, "release")
	}
}

// Mic is the default microphone, set up once so that a recording starts at once: setting a device up took 230-600 ms
// on the development machine, which cuts off the first word, while starting a set-up one takes milliseconds. A device
// that is set up but not started does not light Windows' microphone indicator.
type Mic struct {
	starts chan start
	closed chan struct{}
	done   chan struct{}
}

type start struct {
	r       *Recording
	onAudio func([]float32)
	started chan error
}

// Recording is the microphone being recorded until Stop.
type Recording struct {
	stop chan struct{}
	done chan error

	mu  sync.Mutex
	pcm []float32
}

// Open sets up the default microphone.
func Open() (*Mic, error) {
	m := &Mic{starts: make(chan start), closed: make(chan struct{}), done: make(chan struct{})}
	opened := make(chan error, 1)
	go m.run(opened)
	if err := <-opened; err != nil {
		return nil, err
	}
	return m, nil
}

// Start records until Stop and returns once the stream runs. One recording at a time: a second Start waits for the
// first to stop. onAudio, if not nil, hears each packet on the recording thread, must not
// block and must not change it.
func (m *Mic) Start(onAudio func([]float32)) (*Recording, error) {
	r := &Recording{stop: make(chan struct{}), done: make(chan error, 1)}
	s := start{r: r, onAudio: onAudio, started: make(chan error, 1)}
	select {
	case m.starts <- s:
	case <-m.done:
		return nil, errors.New("the microphone was closed")
	}
	if err := <-s.started; err != nil {
		return nil, err
	}
	return r, nil
}

// Close releases the microphone. A recording under way ends with it: what it heard is still what its Stop returns.
func (m *Mic) Close() {
	close(m.closed)
	<-m.done
}

// Stop ends the recording and returns everything it heard.
func (r *Recording) Stop() ([]float32, error) {
	close(r.stop)
	err := <-r.done
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.pcm, err
}

// run owns the COM objects on one thread, as COM requires, for the Mic's whole life.
func (m *Mic) run(opened chan<- error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(m.done)
	// S_FALSE (1) means COM was already started on this thread, which is fine.
	if err := windows.CoInitializeEx(0, windows.COINIT_MULTITHREADED); err != nil && !errors.Is(err, syscall.Errno(1)) {
		opened <- fmt.Errorf("start COM: %w", err)
		return
	}
	defer windows.CoUninitialize()
	var d device
	defer d.close()
	if err := d.open(); err != nil {
		opened <- err
		return
	}
	opened <- nil
	for {
		select {
		case s := <-m.starts:
			s.r.done <- d.record(s, m.closed)
		case <-m.closed:
			return
		}
	}
}

// device is the set-up stream of one microphone.
type device struct {
	enum, dev, client, capture uintptr
	event                      windows.Handle
}

func (d *device) open() error {
	if hr, _, _ := procCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)), 0, clsctxAll,
		uintptr(unsafe.Pointer(&iidIMMDeviceEnumerator)), uintptr(unsafe.Pointer(&d.enum))); int32(hr) < 0 {
		return fmt.Errorf("list audio devices: %w", windows.Errno(hr))
	}
	if err := call(d.enum, enumGetDefaultEndpoint, "find the microphone", eCapture, eConsole, uintptr(unsafe.Pointer(&d.dev))); err != nil {
		return err
	}
	if err := call(d.dev, deviceActivate, "open the microphone", uintptr(unsafe.Pointer(&iidIAudioClient)), clsctxAll, 0, uintptr(unsafe.Pointer(&d.client))); err != nil {
		return err
	}
	f := waveFormat{Tag: waveFormatFloat, Channels: 1, Rate: SampleRate, BytesPerSec: SampleRate * 4, BlockAlign: 4, Bits: 32}
	if err := call(d.client, clientInitialize, "set up the microphone", 0, streamFlags, bufferDuration, 0, uintptr(unsafe.Pointer(&f)), 0); err != nil {
		return err
	}
	var err error
	if d.event, err = windows.CreateEvent(nil, 0, 0, nil); err != nil {
		return fmt.Errorf("create event: %w", err)
	}
	if err := call(d.client, clientSetEventHandle, "set the microphone's event", uintptr(d.event)); err != nil {
		return err
	}
	return call(d.client, clientGetService, "open the capture stream", uintptr(unsafe.Pointer(&iidIAudioCaptureClient)), uintptr(unsafe.Pointer(&d.capture)))
}

func (d *device) close() {
	releaseObj(d.capture)
	releaseObj(d.client)
	releaseObj(d.dev)
	releaseObj(d.enum)
	if d.event != 0 {
		windows.CloseHandle(d.event)
	}
	*d = device{}
}

// errInvalidated is AUDCLNT_E_DEVICE_INVALIDATED: the microphone was unplugged, or another became the default.
const errInvalidated = windows.Errno(0x88890004)

func (d *device) record(s start, closed <-chan struct{}) error {
	err := call(d.client, clientStart, "start the microphone")
	if errors.Is(err, errInvalidated) { // set up the device that is the default now, once
		d.close()
		if err = d.open(); err == nil {
			err = call(d.client, clientStart, "start the microphone")
		}
	}
	if err != nil {
		s.started <- err
		return err
	}
	s.started <- nil
	defer func() {
		call(d.client, clientStop, "stop the microphone")
		call(d.client, clientReset, "reset the microphone") // so the next recording does not begin with this one's tail
	}()
	for {
		select {
		case <-s.r.stop:
			return s.r.drain(d.capture, s.onAudio)
		case <-closed: // switched off mid-recording: nothing would ever call Stop before Close
			return s.r.drain(d.capture, s.onAudio)
		default:
		}
		if ev, err := windows.WaitForSingleObject(d.event, 100); err != nil {
			return fmt.Errorf("wait for the microphone: %w", err)
		} else if ev == uint32(windows.WAIT_TIMEOUT) {
			continue // a quiet or unplugged device; the stop check runs again
		}
		if err := s.r.drain(d.capture, s.onAudio); err != nil {
			return err
		}
	}
}

// drain copies every packet waiting in the stream.
func (r *Recording) drain(capture uintptr, onAudio func([]float32)) error {
	for {
		var n uint32
		if err := call(capture, captureGetNextPacketSize, "read the microphone", uintptr(unsafe.Pointer(&n))); err != nil {
			return err // AUDCLNT_E_DEVICE_INVALIDATED when it was unplugged; what was heard so far is kept
		}
		if n == 0 {
			return nil
		}
		var data uintptr
		var frames, flags uint32
		if err := call(capture, captureGetBuffer, "read the microphone", uintptr(unsafe.Pointer(&data)),
			uintptr(unsafe.Pointer(&frames)), uintptr(unsafe.Pointer(&flags)), 0, 0); err != nil {
			return err
		}
		chunk := make([]float32, frames)
		if flags&bufferSilent == 0 {
			copy(chunk, unsafe.Slice(*(**float32)(unsafe.Pointer(&data)), frames))
		}
		if err := call(capture, captureReleaseBuffer, "read the microphone", uintptr(frames)); err != nil {
			return err
		}
		r.mu.Lock()
		r.pcm = append(r.pcm, chunk...)
		r.mu.Unlock()
		if onAudio != nil {
			onAudio(chunk)
		}
	}
}
