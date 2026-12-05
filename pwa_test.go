package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/png"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// Edge and Chrome install a web app only when its manifest has 192 and 512 icons and its service worker
// handles fetch. The installed app gets its own taskbar button, which is what can be pinned.
func TestInstallAssetsAreReachableFromAPhone(t *testing.T) {
	dir := t.TempDir()
	tr := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	h := tr.Handler(func() {})
	tr.SetRemote(true, true)

	get := func(path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "http://100.100.9.9:47811"+path, nil)
		r.RemoteAddr = "100.100.1.2:5555"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	// no session yet: the install files must still load, or the browser cannot install the app
	for _, p := range []string{"/manifest.webmanifest", "/sw.js", "/icon.png", "/icon-192.png", "/icon-512.png"} {
		if w := get(p); w.Code != http.StatusOK {
			t.Fatalf("%s must be public for the install, got %d", p, w.Code)
		}
	}
	if w := get("/api/state"); w.Code != http.StatusUnauthorized {
		t.Fatalf("state without a session must stay 401, got %d", w.Code)
	}

	sw := get("/sw.js")
	if !strings.HasPrefix(sw.Header().Get("Content-Type"), "text/javascript") || !strings.Contains(sw.Body.String(), "addEventListener('fetch'") {
		t.Fatal("the service worker must be JavaScript with a fetch handler")
	}

	mf := get("/manifest.webmanifest")
	if ct := mf.Header().Get("Content-Type"); ct != "application/manifest+json" {
		t.Fatalf("manifest content type is %q", ct)
	}
	var m struct {
		Name    string `json:"name"`
		Start   string `json:"start_url"`
		Display string `json:"display"`
		Icons   []struct {
			Src   string `json:"src"`
			Sizes string `json:"sizes"`
		} `json:"icons"`
	}
	if err := json.Unmarshal(mf.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	if m.Name == "" || m.Start == "" || m.Display != "standalone" {
		t.Fatalf("manifest needs a name, a start_url and standalone display: %+v", m)
	}
	for _, size := range []string{"192x192", "512x512"} {
		src := ""
		for _, ic := range m.Icons {
			if ic.Sizes == size {
				src = ic.Src
			}
		}
		if src == "" {
			t.Fatalf("manifest has no %s icon", size)
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(get(src).Body.Bytes()))
		if err != nil {
			t.Fatalf("%s is not a PNG: %v", src, err)
		}
		if got := fmt.Sprintf("%dx%d", cfg.Width, cfg.Height); got != size {
			t.Fatalf("%s is %s but the manifest says %s", src, got, size)
		}
	}
}
