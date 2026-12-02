// Package speechapi serves Omni's speech model to programs on this computer, in the shape of OpenAI's transcription API
// (POST /v1/audio/transcriptions), so a tool written for that API transcribes with the local model by changing its base
// address. It listens on the loopback address only, is off until the person switches it on, and every request needs the key
// shown in Omni's settings. A browser page cannot use it: it sends an Origin, and such requests are refused.
package speechapi

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"omni/internal/audio"
)

// maxUpload is the largest recording taken: about three hours of 16 kHz 16-bit mono, or forty minutes of CD audio.
const maxUpload = 400 << 20

// Server is the transcription endpoint inside the running Omni.
type Server struct {
	// Transcribe turns 16 kHz mono audio into text; Model names the model, as /v1/models lists it.
	Transcribe func(ctx context.Context, pcm []float32) (string, error)
	Model      func() string
	Logf       func(format string, args ...any)

	mu   sync.Mutex
	srv  *http.Server
	port int
	key  string
}

// Start serves on 127.0.0.1:port with key, or moves there if it serves already on another port or with another key.
func (s *Server) Start(port int, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.srv != nil && s.port == port && s.key == key {
		return nil
	}
	s.stop()
	if len(key) < 16 {
		return errors.New("the transcription key is missing")
	}
	ln, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
	if err != nil {
		return fmt.Errorf("listen on port %d (is another program using it?): %w", port, err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/audio/transcriptions", s.transcribe)
	mux.HandleFunc("GET /v1/models", s.models)
	s.srv = &http.Server{Handler: guard(key, mux), ReadHeaderTimeout: 10 * time.Second}
	s.port, s.key = port, key
	go func(srv *http.Server) {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.Logf("speech api: %v", err)
		}
	}(s.srv)
	return nil
}

// Stop ends the server.
func (s *Server) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stop()
}

func (s *Server) stop() {
	if s.srv == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = s.srv.Shutdown(ctx)
	s.srv = nil
}

// Running says whether the server is serving.
func (s *Server) Running() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.srv != nil
}

// guard lets through only requests with the key and without an Origin: a web page could reach a loopback port, but it cannot
// know the key, and the browser always says where a request came from.
func guard(key string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if r.Header.Get("Origin") != "" || subtle.ConstantTimeCompare([]byte(got), []byte(key)) != 1 {
			fail(w, http.StatusUnauthorized, "invalid_api_key", "a request needs the key from Omni's settings, Dictation, as: Authorization: Bearer <key>")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) transcribe(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload)
	file, _, err := r.FormFile("file")
	if err != nil {
		fail(w, http.StatusBadRequest, "invalid_request_error", "send the recording as multipart/form-data in the field file: "+err.Error())
		return
	}
	defer file.Close()
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll() // the parts kept on disk
		}
	}()
	format := r.FormValue("response_format")
	if format == "" {
		format = "json"
	}
	if format != "json" && format != "text" && format != "verbose_json" {
		fail(w, http.StatusBadRequest, "invalid_request_error", "response_format "+format+" is not offered: use json, text or verbose_json")
		return
	}
	pcm, err := audio.DecodeWAV(file)
	if errors.Is(err, audio.ErrNotWAV) {
		fail(w, http.StatusUnsupportedMediaType, "invalid_request_error", err.Error())
		return
	}
	if err != nil {
		fail(w, http.StatusBadRequest, "invalid_request_error", "read the recording: "+err.Error())
		return
	}
	start := time.Now()
	text, err := s.Transcribe(r.Context(), pcm)
	if err != nil {
		s.Logf("speech api: transcribe: %v", err)
		fail(w, http.StatusInternalServerError, "server_error", err.Error())
		return
	}
	seconds := float64(len(pcm)) / audio.SampleRate
	s.Logf("speech api: %.1f s of audio in %d ms", seconds, time.Since(start).Milliseconds())
	switch format {
	case "text":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte(text))
	case "verbose_json":
		reply(w, map[string]any{"task": "transcribe", "duration": seconds, "text": text})
	default:
		reply(w, map[string]any{"text": text})
	}
}

func (s *Server) models(w http.ResponseWriter, _ *http.Request) {
	reply(w, map[string]any{"object": "list", "data": []map[string]any{{"id": s.Model(), "object": "model", "owned_by": "omni"}}})
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// fail answers as OpenAI's API does, so a client shows the message.
func fail(w http.ResponseWriter, status int, kind, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": message, "type": kind}})
}
