package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The head of the player page: name, picture, frame and background of a Steam account, from its public profile.
// Your own build shows the main account; the copy for friends shows the account Steam is signed in with.

type SteamFace struct {
	ID    string `json:"id"` // account id, the short form
	Name  string `json:"name"`
	Level int    `json:"level,omitempty"`
	At    int64  `json:"at"` // when it was read
	// addresses on Steam's picture server; the page only learns whether there is one
	Avatar string `json:"avatar,omitempty"`
	Moving string `json:"moving,omitempty"` // animated avatar
	Frame  string `json:"frame,omitempty"`
	Back   string `json:"back,omitempty"`
	Video  string `json:"video,omitempty"`
}

var faceMu sync.Mutex
var faceBusy = map[string]chan struct{}{}
var steamWeb = "https://steamcommunity.com"

func (t *Tracker) faceID() string {
	st, _ := t.State()
	main := ""
	if st != nil {
		main = st.MainAccountID
	}
	if shareEdition() || main == "" {
		if a := activeSteamAccount(); a != "" {
			return a
		}
		if main == "" && st != nil {
			for id, a := range st.Accounts {
				if a.Recent {
					return id
				}
			}
		}
	}
	return main
}

func (t *Tracker) faceDir(id string) string { return filepath.Join(t.env.DataDir, "steam", id) }

func (t *Tracker) loadFace(id string) *SteamFace {
	b, err := os.ReadFile(filepath.Join(t.faceDir(id), "face.json"))
	var f SteamFace
	if err != nil || json.Unmarshal(b, &f) != nil || f.ID != id {
		return nil
	}
	return &f
}

var (
	reBackVideo  = regexp.MustCompile(`(?s)class="profile_animated_background">\s*<video[^>]*?poster="([^"]+)"[^>]*>(.*?)</video>`)
	reWebm       = regexp.MustCompile(`src="([^"]+\.webm)[^"]*"`)
	reBackStatic = regexp.MustCompile(`(?s)class="[^"]*has_profile_background[^"]*"[^>]*style="[^"]*url\(\s*['"]?([^'")\s]+)`)
)

func steamPic(u string) string { // only pictures from Steam's own servers
	u = strings.ReplaceAll(strings.TrimSpace(u), "&amp;", "&")
	if i := strings.IndexByte(u, '?'); i >= 0 {
		u = u[:i]
	}
	if strings.HasPrefix(u, "https://") && netHostAllowed(hostOf(u)) || testNet {
		return u
	}
	return ""
}

func hostOf(u string) string {
	h := strings.TrimPrefix(u, "https://")
	if i := strings.IndexByte(h, '/'); i >= 0 {
		h = h[:i]
	}
	return h
}

func (t *Tracker) fetchFace(id string) *SteamFace {
	n, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	a, err := fetchURL(ctx, steamWeb+"/miniprofile/"+id+"/json/", nil, 1<<20)
	var m struct {
		Level  int    `json:"level"`
		Avatar string `json:"avatar_url"`
		Name   string `json:"persona_name"`
		Frame  string `json:"avatar_frame"`
		Moving string `json:"animated_avatar"`
	}
	if err != nil || a.Code != 200 || json.Unmarshal(a.Body, &m) != nil || m.Name == "" {
		return nil
	}
	f := &SteamFace{ID: id, Name: m.Name, Level: m.Level, At: time.Now().Unix(), Avatar: steamPic(m.Avatar), Frame: steamPic(m.Frame), Moving: steamPic(m.Moving)}
	if p, err := fetchURL(ctx, steamWeb+"/profiles/"+strconv.FormatUint(steamID64Base+n, 10)+"/", nil, 8<<20); err == nil && p.Code == 200 {
		f.Back, f.Video = faceBack(p.Body)
	}
	_ = os.MkdirAll(t.faceDir(id), 0o755)
	if b, err := json.Marshal(f); err == nil {
		_ = writeFileAtomic(filepath.Join(t.faceDir(id), "face.json"), b)
	}
	return f
}

// faceBack finds the profile background: a still picture, and the moving one when there is one.
func faceBack(html []byte) (back, video string) {
	if m := reBackVideo.FindSubmatch(html); m != nil {
		back = steamPic(string(m[1]))
		if v := reWebm.FindSubmatch(m[2]); v != nil {
			video = steamPic(string(v[1]))
		}
		return
	}
	if m := reBackStatic.FindSubmatch(html); m != nil {
		back = steamPic(string(m[1]))
	}
	return
}

// face gives what is known; an old or missing one is read again (waiting only when there is nothing yet).
func (t *Tracker) face(id string) *SteamFace {
	f := t.loadFace(id)
	if id == "" || !t.online() || f != nil && time.Since(time.Unix(f.At, 0)) < 3*time.Hour {
		return f
	}
	faceMu.Lock()
	done, busy := faceBusy[id]
	if !busy {
		done = make(chan struct{})
		faceBusy[id] = done
		go func() {
			ok := t.fetchFace(id) != nil
			if ok {
				close(done)
			}
			time.Sleep(time.Minute) // not more than once a minute
			faceMu.Lock()
			delete(faceBusy, id)
			faceMu.Unlock()
			if !ok {
				close(done)
			}
		}()
	}
	faceMu.Unlock()
	if f == nil {
		select {
		case <-done:
		case <-time.After(9 * time.Second):
		}
		f = t.loadFace(id)
	}
	return f
}

// faceHandler: GET /api/steam/me, and /api/steam/img?k=avatar|frame|back|video
func (t *Tracker) faceHandler(w http.ResponseWriter, r *http.Request) {
	id := t.faceID()
	if t.isDemo(r) || id == "" {
		writeJSON(w, r, map[string]any{"id": ""})
		return
	}
	f := t.face(id)
	out := map[string]any{"id": id}
	st, _ := t.State()
	if st != nil {
		out["name"] = acctDisplay(st.Accounts, id)
	}
	if f != nil {
		out["name"], out["level"], out["v"] = f.Name, f.Level, f.At
		out["frame"], out["back"], out["video"] = f.Frame != "", f.Back != "", f.Video != ""
	}
	out["avatar"] = f != nil && f.Avatar != "" || t.localAvatar(id) != ""
	writeJSON(w, r, out)
}

func (t *Tracker) localAvatar(id string) string {
	n, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return ""
	}
	p := filepath.Join(t.envCopy().Steam, "config", "avatarcache", strconv.FormatUint(steamID64Base+n, 10)+".png")
	if fileExists(p) {
		return p
	}
	return ""
}

func (t *Tracker) faceImage(w http.ResponseWriter, r *http.Request) {
	id, k := t.faceID(), r.URL.Query().Get("k")
	f := t.loadFace(id)
	u := ""
	if f != nil {
		u = map[string]string{"avatar": f.Avatar, "frame": f.Frame, "back": f.Back, "video": f.Video}[k]
		if k == "avatar" && f.Moving != "" {
			u = f.Moving
		}
	}
	if u != "" {
		if p := t.keepFile(t.faceDir(id), u, 40<<20); p != "" {
			w.Header().Set("Cache-Control", "max-age=86400")
			http.ServeFile(w, r, p)
			return
		}
	}
	if k == "avatar" {
		if p := t.localAvatar(id); p != "" {
			http.ServeFile(w, r, p)
			return
		}
	}
	w.Header().Set("Cache-Control", "max-age=60")
	http.NotFound(w, r)
}

var keepMu sync.Mutex // one download at a time: these files are few and some are large

// keepFile downloads a file once into dir and gives its path ("" when it cannot be had).
func (t *Tracker) keepFile(dir, u string, max int64) string {
	name := badPathChars.ReplaceAllString(u[strings.LastIndex(u, "/")+1:], "_")
	p := filepath.Join(dir, name)
	if fileExists(p) {
		return p
	}
	if !t.online() {
		return ""
	}
	keepMu.Lock()
	defer keepMu.Unlock()
	if fileExists(p) {
		return p
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	a, err := fetchURL(ctx, u, nil, max)
	if err != nil || a.Code != 200 || len(a.Body) < 100 || !mediaFile(name, a.Body) {
		return ""
	}
	if os.MkdirAll(dir, 0o755) != nil || writeFileAtomic(p, a.Body) != nil {
		return ""
	}
	return p
}

// mediaFile: the bytes are what the name says (a server's error page is not a picture).
func mediaFile(name string, b []byte) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".gif":
		return strings.HasPrefix(string(b[:6]), "GIF8")
	case ".webm":
		return b[0] == 0x1a && b[1] == 0x45
	case ".svg":
		return strings.Contains(string(b[:min(len(b), 600)]), "<svg")
	}
	return sniffImage(b) != ""
}
