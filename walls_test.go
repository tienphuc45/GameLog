package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestWallTable(t *testing.T) {
	for app, ws := range walls {
		if len(ws) < 5 {
			t.Errorf("%s has only %d pictures", app, len(ws))
		}
		seen := map[string]bool{}
		for _, w := range ws {
			u := wallURL(w.src)
			if !strings.HasPrefix(u, "https://") || seen[u] || w.x < 0 || w.x > 100 || w.y < 0 || w.y > 100 {
				t.Errorf("%s: bad or double entry %q -> %q", app, w.src, u)
			}
			seen[u] = true
		}
	}
}

func TestOwnWalls(t *testing.T) {
	tr, dir := newTestTracker(t)
	list := func(app string) (out []wallInfo) {
		rec := httptest.NewRecorder()
		tr.wallsHandler(rec, httptest.NewRequest("GET", "/api/walls?app="+app, nil))
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return
	}
	post := func(url string, body []byte) error {
		r := httptest.NewRequest("POST", url, bytes.NewReader(body))
		r.RemoteAddr = "127.0.0.1:5000"
		r.Host = "127.0.0.1:47811"
		var err error
		if strings.Contains(url, "/add") {
			_, err = tr.wallAdd(r)
		} else {
			_, err = tr.wallRemove(r)
		}
		return err
	}
	if n := len(list("1")); n != 0 {
		t.Fatalf("Christmas starts without own pictures, got %d", n)
	}
	if post("/api/walls/add?app=1", png1) != nil || post("/api/walls/add?app=1", []byte("\x00\x00\x00\x18ftypmp42....")) != nil {
		t.Fatal("a PNG and an MP4 must be accepted")
	}
	l := list("1")
	if len(l) != 2 || l[0].C == "" || l[0].M == l[1].M {
		t.Fatalf("list after adding: %+v", l)
	}
	for _, bad := range []string{"/api/walls/add?app=..%2F..%2Fx", "/api/walls/add?app=", "/api/walls/add"} {
		if post(bad, png1) == nil {
			t.Error("accepted", bad)
		}
	}
	if post("/api/walls/add?app=1", []byte("<html>")) == nil {
		t.Error("accepted a file that is no picture")
	}
	if err := post("/api/walls/remove?app=1&c=..%2F..%2Fdaily.json", nil); err != nil || len(list("1")) != 2 {
		t.Error("removing an unknown name must change nothing")
	}
	if err := post("/api/walls/remove?app=1&c="+l[0].C, nil); err != nil || len(list("1")) != 1 {
		t.Error("remove", err, list("1"))
	}
	if ms, _ := filepath.Glob(filepath.Join(dir, "x", "*")); len(ms) != 0 {
		t.Error("wrote outside the art folder")
	}
}

func TestPicsServed(t *testing.T) {
	for _, n := range []string{"chess", "xmas0", "tet0", "f-t-dark-m"} {
		if b, err := webFS.ReadFile("web/pics/" + n + ".webp"); err != nil || len(b) < 1000 {
			t.Error(n, err)
		}
	}
}
