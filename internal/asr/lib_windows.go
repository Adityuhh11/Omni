package asr

import (
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// lib is transcribe.dll, called through its C API without cgo: every call passes only integers and pointers.
type lib struct {
	statusString, abiStructSize, initBackends             *windows.Proc
	loadParamsInit, loadFile, modelFree                   *windows.Proc
	sessionInit, sessionFree, run, fullText, modelBackend *windows.Proc

	acceptsExt, runParamsInit, streamParamsInit, streamExtInit *windows.Proc
	streamBegin, streamFeed, streamReset, nTokens, getToken    *windows.Proc
}

var (
	loadOnce sync.Once
	loaded   *lib
	loadErr  error
)

// openLib loads transcribe.dll from dir, with its ggml backends beside it. Once per process: the library's backend registry
// is global and cannot be rescanned.
func openLib(dir string) (*lib, error) {
	loadOnce.Do(func() { loaded, loadErr = load(dir) })
	return loaded, loadErr
}

func load(dir string) (*lib, error) {
	path := filepath.Join(dir, libName)
	// The altered search path makes Windows look for ggml*.dll next to transcribe.dll, not next to omni.exe.
	h, err := windows.LoadLibraryEx(path, 0, windows.LOAD_WITH_ALTERED_SEARCH_PATH)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", path, err)
	}
	d := &windows.DLL{Name: path, Handle: h}
	l := &lib{}
	for name, p := range map[string]**windows.Proc{
		"transcribe_status_string":          &l.statusString,
		"transcribe_abi_struct_size":        &l.abiStructSize,
		"transcribe_init_backends":          &l.initBackends,
		"transcribe_model_load_params_init": &l.loadParamsInit,
		"transcribe_model_load_file":        &l.loadFile,
		"transcribe_model_free":             &l.modelFree,
		"transcribe_session_init":           &l.sessionInit,
		"transcribe_session_free":           &l.sessionFree,
		"transcribe_run":                    &l.run,
		"transcribe_full_text":              &l.fullText,
		"transcribe_model_backend":          &l.modelBackend,

		"transcribe_model_accepts_ext_kind":            &l.acceptsExt,
		"transcribe_run_params_init":                   &l.runParamsInit,
		"transcribe_stream_params_init":                &l.streamParamsInit,
		"transcribe_parakeet_buffered_stream_ext_init": &l.streamExtInit,
		"transcribe_stream_begin":                      &l.streamBegin,
		"transcribe_stream_feed":                       &l.streamFeed,
		"transcribe_stream_reset":                      &l.streamReset,
		"transcribe_n_tokens":                          &l.nTokens,
		"transcribe_get_token":                         &l.getToken,
	} {
		if *p, err = d.FindProc(name); err != nil {
			return nil, fmt.Errorf("transcribe.dll: %w", err)
		}
	}
	for which, want := range map[int]uintptr{
		abiModelLoadParams: unsafe.Sizeof(loadParams{}), abiRunParams: unsafe.Sizeof(runParams{}),
		abiStreamParams: unsafe.Sizeof(streamParams{}), abiToken: unsafe.Sizeof(token{}),
	} {
		if got := l.abiSize(which); got != want {
			return nil, fmt.Errorf("transcribe.dll: struct %d is %d bytes, Omni expects %d: wrong library version", which, got, want)
		}
	}
	cdir := cstr(dir)
	if err := l.check(l.initBackends.Call(uintptr(unsafe.Pointer(&cdir[0])))); err != nil {
		return nil, fmt.Errorf("init backends in %s: %w", dir, err)
	}
	return l, nil
}

// The structs Omni shares with the library, as its enum transcribe_abi_struct numbers them.
const (
	abiModelLoadParams = 0
	abiRunParams       = 2
	abiStreamParams    = 3
	abiToken           = 8
)

// loadParams mirrors struct transcribe_model_load_params; load refuses a library whose size differs.
type loadParams struct {
	structSize uint64
	backend    int32
	device     uintptr
	noMmap     bool
}

func (l *lib) abiSize(which int) uintptr {
	r, _, _ := l.abiStructSize.Call(uintptr(which))
	return r
}

// check turns a transcribe_status (the low 32 bits of r) into an error carrying the library's own message.
func (l *lib) check(r, _ uintptr, _ error) error {
	status := int32(r)
	if status == 0 {
		return nil
	}
	msg, _, _ := l.statusString.Call(uintptr(status))
	return fmt.Errorf("transcribe status %d: %s", status, gostr(msg))
}

// Model is a loaded model with one session. Not safe for concurrent use: a session is single-threaded.
type Model struct {
	l    *lib
	m, s uintptr
	// Backend names where the model runs, as the library reports it ("Vulkan0", "CPU").
	Backend string

	live   bool // a live transcription is under way
	warmed bool // one has run since the model was loaded
}

// Open loads the model at path on b, with transcribe.dll and its ggml backends from libDir.
func Open(libDir, path string, b Backend) (*Model, error) {
	l, err := openLib(libDir)
	if err != nil {
		return nil, err
	}
	var p loadParams
	l.loadParamsInit.Call(uintptr(unsafe.Pointer(&p)))
	p.backend = int32(b)
	cpath := cstr(path)
	var m uintptr
	if err := l.check(l.loadFile.Call(uintptr(unsafe.Pointer(&cpath[0])), uintptr(unsafe.Pointer(&p)), uintptr(unsafe.Pointer(&m)))); err != nil {
		return nil, fmt.Errorf("load model %s: %w", path, err)
	}
	var s uintptr
	if err := l.check(l.sessionInit.Call(m, 0, uintptr(unsafe.Pointer(&s)))); err != nil {
		l.modelFree.Call(m)
		return nil, fmt.Errorf("start session: %w", err)
	}
	be, _, _ := l.modelBackend.Call(m)
	return &Model{l: l, m: m, s: s, Backend: gostr(be)}, nil
}

// Transcribe runs 16 kHz mono float32 samples in [-1, 1] through the model and returns the clean text.
func (m *Model) Transcribe(pcm []float32) (string, error) {
	if len(pcm) == 0 {
		return "", errors.New("transcribe: no audio")
	}
	m.endLive()
	if err := m.l.check(m.l.run.Call(m.s, uintptr(unsafe.Pointer(&pcm[0])), uintptr(len(pcm)), 0)); err != nil {
		return "", fmt.Errorf("transcribe: %w", err)
	}
	t, _, _ := m.l.fullText.Call(m.s)
	return gostr(t), nil
}

// Close frees the session and the model.
func (m *Model) Close() {
	m.l.sessionFree.Call(m.s)
	m.l.modelFree.Call(m.m)
}

func cstr(s string) []byte { return append([]byte(s), 0) }

// gostr copies a NUL-terminated string the library owns.
func gostr(p uintptr) string {
	if p == 0 {
		return ""
	}
	// Reading the uintptr through its address keeps vet quiet; the memory is the library's, never Go's, so the GC is not involved.
	return windows.BytePtrToString(*(**byte)(unsafe.Pointer(&p)))
}
