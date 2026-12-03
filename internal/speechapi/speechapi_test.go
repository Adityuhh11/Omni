package speechapi

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

const key = "0123456789abcdef0123456789abcdef"

func start(t *testing.T) (string, *int) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	heard := new(int)
	s := &Server{
		Transcribe: func(_ context.Context, pcm []float32) (string, error) { *heard = len(pcm); return "hello there", nil },
		Model:      func() string { return "parakeet-light" },
		Logf:       t.Logf,
	}
	if err := s.Start(port, key); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Stop)
	return "http://127.0.0.1:" + strconv.Itoa(port), heard
}

// upload is a request as OpenAI's clients send it: the recording in the field file, the rest as fields.
func upload(url string, fields map[string]string, wav []byte) *http.Request {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, _ := mw.CreateFormFile("file", "speech.wav")
	_, _ = part.Write(wav)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	_ = mw.Close()
	req, _ := http.NewRequest(http.MethodPost, url+"/v1/audio/transcriptions", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+key)
	return req
}

func secondOfSilence() []byte {
	var b bytes.Buffer
	for _, v := range []any{[]byte("RIFF"), uint32(0), []byte("WAVEfmt "), uint32(16), uint16(1), uint16(1), uint32(16000), uint32(32000),
		uint16(2), uint16(16), []byte("data"), uint32(32000), make([]int16, 16000)} {
		_ = binary.Write(&b, binary.LittleEndian, v)
	}
	return b.Bytes()
}

func TestARecordingIsTranscribedAsOpenAIsAPIAnswers(t *testing.T) {
	url, heard := start(t)
	for format, want := range map[string]string{"": `{"text":"hello there"}`, "text": "hello there", "verbose_json": `"duration":1`} {
		resp, err := http.DefaultClient.Do(upload(url, map[string]string{"model": "whisper-1", "response_format": format}, secondOfSilence()))
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 || !strings.Contains(string(body), want) || *heard != 16000 {
			t.Errorf("format %q: %d %s (heard %d samples)", format, resp.StatusCode, body, *heard)
		}
	}
}

func TestOnlyAProgramWithTheKeyIsAnswered(t *testing.T) {
	url, heard := start(t)
	for name, change := range map[string]func(*http.Request){
		"no key":      func(r *http.Request) { r.Header.Del("Authorization") },
		"a wrong key": func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+strings.Repeat("x", len(key))) },
		"a web page":  func(r *http.Request) { r.Header.Set("Origin", "https://evil.example") },
	} {
		req := upload(url, nil, secondOfSilence())
		change(req)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized || *heard != 0 {
			t.Errorf("%s: %d, heard %d", name, resp.StatusCode, *heard)
		}
	}
}

func TestWhatCannotBeTranscribedSaysWhy(t *testing.T) {
	url, _ := start(t)
	resp, err := http.DefaultClient.Do(upload(url, nil, []byte("ID3 an mp3")))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var got struct{ Error struct{ Message string } }
	_ = json.NewDecoder(resp.Body).Decode(&got)
	if resp.StatusCode != http.StatusUnsupportedMediaType || !strings.Contains(got.Error.Message, "ffmpeg") {
		t.Errorf("%d %q", resp.StatusCode, got.Error.Message)
	}
}
