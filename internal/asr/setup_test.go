package asr

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"

	"omni/internal/enginesetup"
)

func artifact(t *testing.T, srv *httptest.Server, name string, body []byte) enginesetup.Artifact {
	t.Helper()
	sum := sha256.Sum256(body)
	return enginesetup.Artifact{Name: name, URL: srv.URL + "/" + name, Size: int64(len(body)), SHA256: hex.EncodeToString(sum[:]), Strip: true}
}

// runtimeArchive is a .tar.gz shaped like transcribe.cpp's release: one folder holding the library.
func runtimeArchive(t *testing.T) []byte {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, f := range []string{"native/", "native/" + libName} {
		h := &tar.Header{Name: f, Mode: 0o755, Typeflag: tar.TypeDir}
		if f[len(f)-1] != '/' {
			h.Typeflag, h.Size, h.Mode = tar.TypeReg, 3, 0o644
		}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if h.Typeflag == tar.TypeReg {
			tw.Write([]byte("dll"))
		}
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

func TestAnInstallFetchesTheRuntimeAndTheModelThenWarmsItAndRemoveTakesTheModelAway(t *testing.T) {
	files := map[string][]byte{"runtime.tar.gz": runtimeArchive(t), "model.gguf": []byte("weights")}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(files[r.URL.Path[1:]])
	}))
	defer srv.Close()

	oldRuntime, oldModels := Runtime, Models
	defer func() { Runtime, Models = oldRuntime, oldModels }()
	Runtime = artifact(t, srv, "runtime.tar.gz", files["runtime.tar.gz"])
	c := Choice{ID: "test", Name: "Test", File: artifact(t, srv, "model.gguf", files["model.gguf"])}
	Models = []Choice{c}

	var warmed string
	s := &Setup{Download: enginesetup.Downloader{Client: srv.Client()}, Layout: Layout{Root: t.TempDir()},
		Warm: func(c Choice) error { warmed = c.ID; return nil }}
	done := make(chan error, 1)
	if err := s.Install("test", func(err error) { done <- err }); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !s.Layout.Installed(c) || warmed != "test" {
		t.Fatalf("installed %v, warmed %q; want both", s.Layout.Installed(c), warmed)
	}
	if st := s.State(); st.Installing || st.Error != "" {
		t.Errorf("state after a good install: %+v", st)
	}
	if err := s.Remove("test"); err != nil {
		t.Fatal(err)
	}
	if s.Layout.Installed(c) {
		t.Error("the model is still installed after Remove")
	}
}

func TestAnUnknownModelIsRefused(t *testing.T) {
	if err := (&Setup{}).Install("nope", nil); err == nil {
		t.Fatal("want an error")
	}
}
