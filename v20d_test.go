package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// every ping the page names has a picture, under an id the image address accepts
func TestLolPingArt(t *testing.T) {
	js, err := os.ReadFile("web/lol.js")
	if err != nil {
		t.Fatal(err)
	}
	line := regexp.MustCompile(`const LPING=\{(.*)\};`).FindSubmatch(js)
	if line == nil {
		t.Fatal("LPING not found")
	}
	ids := []string{}
	for _, m := range regexp.MustCompile(`(\w+):'`).FindAllSubmatch(line[1], -1) {
		ids = append(ids, "ping"+string(m[1]))
	}
	for k := range lolTokenArt {
		ids = append(ids, k)
	}
	for _, id := range ids {
		if lolUI[id].path == "" || !reChamp.MatchString(id) {
			t.Error("no picture for", id)
		}
	}
}

// an enlarged picture is taken for a picture of the list only, listed, served, and dropped when the original is newer
func TestSharpWall(t *testing.T) {
	tr, _ := newTestTracker(t)
	art := filepath.Join(tr.env.DataDir, "art", "3489700")
	if err := os.MkdirAll(art, 0o755); err != nil {
		t.Fatal(err)
	}
	jpg := func(w, h int) []byte {
		var b bytes.Buffer
		_ = jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, w, h)), nil)
		return b.Bytes()
	}
	x := walls["3489700"][1]
	name := wallName(x)
	small, big := jpg(64, 36), jpg(128, 72)
	for n, b := range map[string][]byte{name + ".jpg": small, "wall_old.jpg": small, "small_wall_old_600.jpg": small, "small_" + name + "_600.jpg": small, "up_wall_old.jpg": small, "custom_back1.jpg": small, "small_hero_600.jpg": small} {
		if err := os.WriteFile(filepath.Join(art, n), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	list := func() (out []wallInfo) {
		rec := httptest.NewRecorder()
		tr.wallsHandler(rec, httptest.NewRequest("GET", "/api/walls?app=3489700", nil))
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return
	}
	if l := list(); len(l) != 1+len(walls["3489700"]) || l[2].S || l[2].V != name {
		t.Fatalf("list %+v", l)
	}
	for n, want := range map[string]bool{name + ".jpg": true, "wall_old.jpg": false, "small_wall_old_600.jpg": false, "small_" + name + "_600.jpg": true, "up_wall_old.jpg": false, "custom_back1.jpg": true, "small_hero_600.jpg": true} {
		if fileExists(filepath.Join(art, n)) != want {
			t.Error("after tidying", n, "should be there:", want)
		}
	}
	send := func(v string, b []byte) error {
		_, err := tr.wallSharp(httptest.NewRequest("POST", "/api/walls/sharp?app=3489700&v="+v, bytes.NewReader(b)))
		return err
	}
	if send("nosuch", big) == nil || send(name, []byte("<html>")) == nil || send(name, png1) == nil || send(name, big[:len(big)-200]) == nil || send("..%2Fx", big) == nil {
		t.Error("took what it should not")
	}
	if err := send(name, big); err != nil {
		t.Fatal(err)
	}
	if l := list(); !l[2].S || l[1].S {
		t.Errorf("not listed: %+v", l[:3])
	}
	get := func(q string) (*httptest.ResponseRecorder, int) {
		rec := httptest.NewRecorder()
		tr.serveWall(rec, httptest.NewRequest("GET", "/api/art?app=3489700&kind=back&"+q, nil), "3489700")
		return rec, rec.Body.Len()
	}
	if _, n := get("i=2&v=" + name); n != len(small) {
		t.Error("the original has", len(small), "got", n)
	}
	if r, n := get("i=9&s=1&v=" + name); n != len(big) || !strings.Contains(r.Header().Get("Cache-Control"), "2592000") {
		t.Error("the enlarged one has", len(big), "got", n, r.Header())
	}
	if r, _ := get("i=2&v=wall_old"); strings.Contains(r.Header().Get("Cache-Control"), "2592000") {
		t.Error("a name that is gone must not stay in the browser's cache")
	}
	later := time.Now().Add(time.Hour)
	_ = os.Chtimes(filepath.Join(art, name+".jpg"), later, later)
	if list()[2].S {
		t.Error("the enlarged copy of an older picture is still used")
	}
}
