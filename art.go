package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Cover art. Steam keeps a cover (300×450), a wide banner (1920×620) and a logo per game in appcache\librarycache,
// either as <app>\<file> or <app>\<hash>\<file>. The same address on Steam's image server with "_2x" holds the
// double-size original; it is fetched once and kept in GameLog's own art folder.
//
// Looked up in this order: a picture you put in art\<app>\custom_<kind>.jpg/png, the double-size copy, Steam's file.

var artNames = map[string][]string{
	"cover": {"library_600x900.jpg", "library_capsule.jpg", "library_600x900_english.jpg"},
	"hero":  {"library_hero.jpg"},
	"logo":  {"logo.png"},
	"head":  {"library_header.jpg", "header.jpg"},
}

// knownArt: pictures of the game themes for a PC whose Steam does not have them.
var knownArt = map[string]string{
	"1903340/logo":  "1903340/logo_2x.png",
	"1903340/hero":  "1903340/library_hero_2x.jpg",
	"1903340/cover": "1903340/library_600x900_2x.jpg",
	"3489700/logo":  "3489700/logo_2x.png",
	"3489700/hero":  "3489700/library_hero_2x.jpg",
	"3489700/cover": "3489700/library_600x900_2x.jpg",
	"2909400/logo":  "2909400/459032921d4e7feb869620bb4e861530e6c4db0a/logo_2x.png",
	"2909400/cover": "2909400/771d94cceea4bf97bd8afeee5e09e31f15bd0196/library_600x900_2x.jpg",
	"2909400/hero":  "2909400/38c7084026055fdf0e23c789645a70855da77d58/library_hero_2x.jpg",
}

const steamArt = "https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/"

var steamArtBase = steamArt // replaceable in tests

//go:embed web/demo/*.svg
var demoArt embed.FS

var artMu sync.Mutex
var artBusy = map[string]chan struct{}{}
var artGate = make(chan struct{}, 4)

func sniffImage(b []byte) string {
	switch {
	case bytes.HasPrefix(b, []byte{0xff, 0xd8, 0xff}):
		return ".jpg"
	case bytes.HasPrefix(b, []byte("\x89PNG")):
		return ".png"
	case len(b) > 12 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP":
		return ".webp"
	}
	return ""
}

// localArt finds Steam's own file for a picture and its path below the app folder ("" when there is none).
func localArt(steam, app, kind string) (file, rel string) {
	root := filepath.Join(steam, "appcache", "librarycache")
	for _, n := range artNames[kind] {
		p := filepath.Join(root, app, n)
		if fi, err := os.Stat(p); err == nil && fi.Size() > 500 {
			return p, n
		}
		ms, _ := filepath.Glob(filepath.Join(root, app, "*", n))
		sort.Slice(ms, func(i, j int) bool { return modTime(ms[i]).After(modTime(ms[j])) })
		for _, m := range ms {
			if fi, err := os.Stat(m); err == nil && fi.Size() > 500 {
				return m, filepath.Base(filepath.Dir(m)) + "/" + n
			}
		}
		if p := filepath.Join(root, app+"_"+n); fileExists(p) { // Steam before 2024
			return p, n
		}
	}
	return "", ""
}

func modTime(p string) time.Time {
	if fi, err := os.Stat(p); err == nil {
		return fi.ModTime()
	}
	return time.Time{}
}

func fileExists(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir()
}

func twoX(name string) string {
	ext := filepath.Ext(name)
	return strings.TrimSuffix(name, ext) + "_2x" + ext
}

// artFile is the best picture for an app. The double-size one is fetched when that is allowed; if that takes
// long, Steam's own file is given for now (final = false) and the next look gets the sharp one.
func (t *Tracker) artFile(app, kind string) (file string, final bool) {
	dir := filepath.Join(t.env.DataDir, "art", app)
	for _, ext := range []string{".jpg", ".png", ".webp", ".jpeg"} {
		if p := filepath.Join(dir, "custom_"+kind+ext); fileExists(p) {
			return p, true
		}
	}
	have := func() string {
		for _, ext := range []string{".jpg", ".png", ".webp"} {
			if p := filepath.Join(dir, kind+ext); fileExists(p) {
				return p
			}
		}
		return ""
	}
	if p := have(); p != "" {
		return p, true
	}
	local, rel := localArt(t.envCopy().Steam, app, kind)
	none := filepath.Join(dir, kind+".none") // asked before and not there: ask again after a week
	if !t.online() || time.Since(modTime(none)) < 7*24*time.Hour {
		return local, true
	}
	key := app + "/" + kind
	artMu.Lock()
	done, busy := artBusy[key]
	if !busy && time.Since(artDown) > time.Minute {
		done = make(chan struct{})
		artBusy[key] = done
		go func() {
			artGate <- struct{}{}
			ok := t.fetchArt(app, kind, rel, dir, none)
			<-artGate
			artMu.Lock()
			if !ok {
				artDown = time.Now()
			}
			delete(artBusy, key)
			artMu.Unlock()
			close(done)
		}()
	}
	artMu.Unlock()
	if done == nil {
		return local, false
	}
	wait := artPatience
	if local == "" {
		wait = 20 * time.Second
	}
	select {
	case <-done:
		if p := have(); p != "" {
			return p, true
		}
		return local, fileExists(none)
	case <-time.After(wait):
		return local, false
	}
}

var artPatience = 2500 * time.Millisecond // how long a page waits for the sharp picture when there is another one
var artDown time.Time                     // when the image server could not be reached

// fetchArt reports whether the image server could be reached at all.
func (t *Tracker) fetchArt(app, kind, rel, dir, none string) bool {
	var try []string
	switch {
	case rel == "" && knownArt[app+"/"+kind] != "":
		try = []string{knownArt[app+"/"+kind]}
	case rel != "":
		try = []string{app + "/" + twoX(rel)}
		if strings.HasSuffix(rel, "library_capsule.jpg") {
			try = append(try, app+"/"+strings.Replace(twoX(rel), "library_capsule", "library_600x900", 1))
		}
	default: // Steam has no copy on this PC (uninstalled long ago, another account)
		for _, n := range artNames[kind][:1] {
			try = append(try, app+"/"+twoX(n), app+"/"+n)
		}
	}
	reached := false
	for _, p := range try {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		a, err := fetchURL(ctx, steamArtBase+p, nil, 24<<20)
		cancel()
		if err != nil {
			continue
		}
		reached = true
		ext := sniffImage(a.Body)
		if a.Code != 200 || ext == "" {
			continue
		}
		if os.MkdirAll(dir, 0o755) == nil && writeFileAtomic(filepath.Join(dir, kind+ext), a.Body) == nil {
			return true
		}
	}
	if reached { // the server answered "no": remember that; a dead connection is tried again next time
		_ = os.MkdirAll(dir, 0o755)
		_ = os.WriteFile(none, nil, 0o644)
		now := time.Now()
		_ = os.Chtimes(none, now, now)
	}
	return reached
}

func writeFileAtomic(p string, b []byte) error {
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, p); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

var reApp = regexp.MustCompile(`^[0-9]{1,12}$`)

// artHandler: GET /api/art?app=<id>&kind=cover|hero|logo|head, or kind=back&i=<n> for a theme's backdrop (walls.go)
func (t *Tracker) artHandler(w http.ResponseWriter, r *http.Request) {
	app, kind := r.URL.Query().Get("app"), r.URL.Query().Get("kind")
	if !reApp.MatchString(app) || (artNames[kind] == nil && kind != "back") {
		http.Error(w, "bad request", 400)
		return
	}
	if strings.HasPrefix(app, "90000") { // the sample games
		n := "web/demo/" + app + ".svg"
		if kind == "hero" || kind == "back" {
			if b, err := demoArt.ReadFile("web/demo/" + app + "_hero.svg"); err == nil {
				w.Header().Set("Content-Type", "image/svg+xml")
				_, _ = w.Write(b)
				return
			}
		}
		b, err := demoArt.ReadFile(n)
		if err != nil || kind == "logo" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/svg+xml")
		_, _ = w.Write(b)
		return
	}
	if kind == "back" {
		t.serveWall(w, r, app)
		return
	}
	p, final := t.artFile(app, kind)
	age := "max-age=3600"
	if !final {
		age = "max-age=20"
	}
	if p == "" {
		w.Header().Set("Cache-Control", "max-age=60")
		http.NotFound(w, r)
		return
	}
	if n, _ := strconv.Atoi(r.URL.Query().Get("w")); n >= 40 && n <= 1600 {
		p = t.smallArt(p, app, kind, n)
	}
	w.Header().Set("Cache-Control", age)
	http.ServeFile(w, r, p)
}

var artWidths = []int{120, 300, 600, 1200}

// smallArt is a picture scaled down for a phone or its widget, made once; the original when that is small enough.
func (t *Tracker) smallArt(p, app, kind string, want int) string {
	width := artWidths[len(artWidths)-1]
	for _, x := range artWidths {
		if x >= want {
			width = x
			break
		}
	}
	out := filepath.Join(t.env.DataDir, "art", app, fmt.Sprintf("small_%s_%d%s", kind, width, map[bool]string{true: ".png", false: ".jpg"}[kind == "logo"]))
	if fileExists(out) && modTime(out).After(modTime(p)) {
		return out
	}
	f, err := os.Open(p)
	if err != nil {
		return p
	}
	img, _, err := image.Decode(f)
	f.Close()
	if err != nil || img.Bounds().Dx() <= width {
		return p
	}
	small := shrink(img, width)
	var buf bytes.Buffer
	if kind == "logo" {
		err = png.Encode(&buf, small)
	} else {
		err = jpeg.Encode(&buf, small, &jpeg.Options{Quality: 86})
	}
	if err != nil || os.MkdirAll(filepath.Dir(out), 0o755) != nil || writeFileAtomic(out, buf.Bytes()) != nil {
		return p
	}
	_ = os.Chtimes(out, time.Now(), modTime(p).Add(time.Second))
	return out
}

// shrink averages all source pixels under each new pixel.
func shrink(src image.Image, w int) *image.NRGBA {
	b := src.Bounds()
	h := max(1, b.Dy()*w/b.Dx())
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		y0, y1 := b.Min.Y+y*b.Dy()/h, b.Min.Y+max((y+1)*b.Dy()/h, y*b.Dy()/h+1)
		for x := 0; x < w; x++ {
			x0, x1 := b.Min.X+x*b.Dx()/w, b.Min.X+max((x+1)*b.Dx()/w, x*b.Dx()/w+1)
			var r, g, bl, a, n uint64
			for yy := y0; yy < y1; yy++ {
				for xx := x0; xx < x1; xx++ {
					cr, cg, cb, ca := src.At(xx, yy).RGBA()
					r, g, bl, a, n = r+uint64(cr), g+uint64(cg), bl+uint64(cb), a+uint64(ca), n+1
				}
			}
			if a == 0 {
				continue
			}
			dst.SetNRGBA(x, y, color.NRGBA{uint8(r * 255 / a), uint8(g * 255 / a), uint8(bl * 255 / a), uint8(a / n >> 8)})
		}
	}
	return dst
}

// fillNames looks up the names of games Steam no longer knows on this PC ("App 1182480"), once each.
func (t *Tracker) fillNames() {
	if !t.online() {
		return
	}
	st, _ := t.State()
	if st == nil {
		return
	}
	n := 0
	for _, g := range st.Games {
		folder := !g.Installed && !strings.Contains(g.Name, " ") && len(g.Name) > 7 // only the install folder's name is known
		if (g.Name != "App "+g.ID && !folder) || n >= 20 {
			continue
		}
		t.dbmu.Lock()
		_, known := t.db.StoreNames[g.ID]
		tried := t.nameTried[g.ID]
		t.nameTried[g.ID] = true
		t.dbmu.Unlock()
		if known || tried {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		a, err := fetchURL(ctx, "https://store.steampowered.com/api/appdetails?filters=basic&appids="+g.ID, nil, 4<<20)
		cancel()
		if err != nil || a.Code != 200 {
			continue
		}
		if name := storeName(a.Body, g.ID); name != "" {
			t.dbmu.Lock()
			if t.db.StoreNames == nil {
				t.db.StoreNames = map[string]string{}
			}
			t.db.StoreNames[g.ID] = name
			t.save()
			t.dbmu.Unlock()
			n++
		}
		time.Sleep(1500 * time.Millisecond)
	}
	if n > 0 {
		t.Rebuild()
	}
}

func storeName(b []byte, app string) string {
	var x map[string]struct {
		Success bool `json:"success"`
		Data    struct {
			Name string `json:"name"`
		} `json:"data"`
	}
	if json.Unmarshal(b, &x) != nil || !x[app].Success {
		return ""
	}
	return strings.TrimSpace(x[app].Data.Name)
}
