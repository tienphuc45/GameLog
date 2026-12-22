package main

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The public list of a game's achievements: names, pictures and how many players have each one. Steam keeps a list
// on this PC too (steam.go), but only for games it has started here lately, and without pictures. The request names
// the app id and the language, nothing else. A game's list is asked for when its page is opened, and kept a month.

type achInfo struct {
	API    string  `json:"a"`
	Name   string  `json:"n"`
	Desc   string  `json:"d,omitempty"`
	Icon   string  `json:"i,omitempty"` // file name; the picture is /api/ach/img?app=…&f=…
	Gray   string  `json:"g,omitempty"`
	Hidden bool    `json:"h,omitempty"`
	Pct    float64 `json:"p,omitempty"` // share of all players who have it
}

var achBase = "https://api.steampowered.com/IPlayerService/GetGameAchievements/v1/?appid="
var achImgBase = "https://shared.fastly.steamstatic.com/community_assets/images/apps/"

var reAchImg = regexp.MustCompile(`^[0-9a-f]{40}\.jpg$`)

type achStore struct {
	mu    sync.Mutex
	list  map[string][]achInfo // language/app
	tried map[string]time.Time
	built map[string]cacheEntry[*GameStats] // games that are no longer installed
}

func newAchStore() *achStore {
	return &achStore{list: map[string][]achInfo{}, tried: map[string]time.Time{}, built: map[string]cacheEntry[*GameStats]{}}
}

// steamGame: an app id Steam knows, not a program you added yourself and not a sample.
func steamGame(app string) bool {
	return reApp.MatchString(app) && !isShortcutID(app) && !strings.HasPrefix(app, "90000")
}

func (t *Tracker) achFile(app, lg string) string {
	return filepath.Join(t.env.DataDir, "ach", app+"_"+lg+".json")
}

// achKept is the list as kept on this PC; it never asks the internet.
func (t *Tracker) achKept(app, lg string) []achInfo {
	s := t.ach
	s.mu.Lock()
	defer s.mu.Unlock()
	k := lg + "/" + app
	if l, ok := s.list[k]; ok {
		return l
	}
	var l []achInfo
	if b, err := os.ReadFile(t.achFile(app, lg)); err == nil {
		_ = json.Unmarshal(b, &l)
	}
	s.list[k] = l
	return l
}

// achFetch renews the list when it is older than a month; true when there is something new.
func (t *Tracker) achFetch(app, lg string) bool {
	if !steamGame(app) || time.Since(modTime(t.achFile(app, lg))) < 30*24*time.Hour || !t.online() {
		return false
	}
	s, k := t.ach, lg+"/"+app
	s.mu.Lock()
	wait := time.Since(s.tried[k]) < time.Hour
	s.tried[k] = time.Now()
	s.mu.Unlock()
	if wait {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	a, err := fetchURL(ctx, achBase+app+"&language="+map[string]string{"vi": "vietnamese", "de": "german"}[lg], nil, 8<<20)
	if err != nil || a.Code != 200 {
		return false
	}
	l, ok := parseAchList(a.Body)
	if !ok {
		return false
	}
	if b, err := json.Marshal(l); err == nil && os.MkdirAll(filepath.Join(t.env.DataDir, "ach"), 0o755) == nil {
		_ = writeFileAtomic(t.achFile(app, lg), b)
	}
	s.mu.Lock()
	s.list[k] = l
	s.mu.Unlock()
	return len(l) > 0
}

func parseAchList(b []byte) ([]achInfo, bool) {
	var x struct {
		Response *struct {
			List []struct {
				API    string `json:"internal_name"`
				Name   string `json:"localized_name"`
				Desc   string `json:"localized_desc"`
				Icon   string `json:"icon"`
				Gray   string `json:"icon_gray"`
				Hidden bool   `json:"hidden"`
				Pct    string `json:"player_percent_unlocked"`
				Old    bool   `json:"archived"`
			} `json:"achievements"`
		} `json:"response"`
	}
	if json.Unmarshal(b, &x) != nil || x.Response == nil {
		return nil, false
	}
	out := []achInfo{}
	img := func(s string) string {
		if reAchImg.MatchString(s) {
			return s
		}
		return ""
	}
	for _, a := range x.Response.List {
		if a.API == "" || a.Old {
			continue
		}
		p, _ := strconv.ParseFloat(a.Pct, 64)
		if math.IsNaN(p) || p < 0 || p > 100 {
			p = 0
		}
		out = append(out, achInfo{API: a.API, Name: strings.TrimSpace(a.Name), Desc: strings.TrimSpace(a.Desc), Icon: img(a.Icon), Gray: img(a.Gray), Hidden: a.Hidden, Pct: p})
	}
	return out, true
}

// statsFromList stands in for Steam's own file when this PC has none for the game.
func statsFromList(l []achInfo) *GameStats {
	if len(l) == 0 {
		return nil
	}
	gs := &GameStats{Total: len(l)}
	for _, a := range l {
		gs.Achievements = append(gs.Achievements, Achievement{API: a.API, Name: a.Name, Desc: a.Desc, Hidden: a.Hidden, Cat: classifyAch(a.Name, a.Desc)})
	}
	return gs
}

// goneStats: the achievements of a game that is not installed any more. Steam leaves its files here for a while;
// they do not change, so they are read again only when a file, the list or your play time did.
func (t *Tracker) goneStats(app string, sessions []Session, accounts map[string]Account) *GameStats {
	if !steamGame(app) {
		return nil
	}
	dir := filepath.Join(t.env.Steam, "appcache", "stats")
	key := lang() + strconv.Itoa(len(sessions)) + "/" + strconv.Itoa(len(accounts)) + "/" + strconv.FormatInt(modTime(filepath.Join(dir, "UserGameStatsSchema_"+app+".bin")).Unix(), 36)
	fs, _ := filepath.Glob(filepath.Join(dir, "UserGameStats_*_"+app+".bin"))
	for _, f := range fs {
		key += "/" + strconv.FormatInt(modTime(f).Unix(), 36)
	}
	kept := t.achKept(app, lang())
	key += "/" + strconv.Itoa(len(kept))
	t.ach.mu.Lock()
	c, ok := t.ach.built[app]
	t.ach.mu.Unlock()
	if !ok || c.key != key {
		gs := LoadGameStats(t.env, app, sessions, accounts)
		if gs == nil || gs.Total == 0 {
			gs = statsFromList(kept)
		}
		c = cacheEntry[*GameStats]{key, gs}
		t.ach.mu.Lock()
		t.ach.built[app] = c
		t.ach.mu.Unlock()
	}
	if c.v == nil {
		return nil
	}
	cp := *c.v // the caller marks what is yours
	cp.Achievements = append([]Achievement(nil), c.v.Achievements...)
	cp.Stats = append([]StatVal(nil), c.v.Stats...)
	return &cp
}

func noAch(gs *GameStats) bool { return gs == nil || gs.Total == 0 }

// fillAch gets the lists of games Steam's own files say nothing about, a dozen at a time, most played first.
func (t *Tracker) fillAch(stop <-chan struct{}) {
	st, _ := t.State()
	if st == nil {
		return
	}
	n, got := 0, false
	for i := range st.Games {
		g := &st.Games[i]
		if !noAch(g.Stats) || !steamGame(g.ID) || fileExists(t.achFile(g.ID, lang())) {
			continue
		}
		if n++; n > 12 {
			break
		}
		got = t.achFetch(g.ID, lang()) || got
		select {
		case <-stop:
			return
		case <-time.After(1500 * time.Millisecond):
		}
	}
	if got {
		t.Rebuild()
	}
}

// achHandler: GET /api/ach?app=<id> gives pictures and shares for one game's page.
func (t *Tracker) achHandler(w http.ResponseWriter, r *http.Request) {
	app := r.URL.Query().Get("app")
	if !reApp.MatchString(app) {
		http.Error(w, "bad request", 400)
		return
	}
	lg := lang()
	if t.achFetch(app, lg) {
		if st, _ := t.State(); st != nil { // a game without a list until now
			for i := range st.Games {
				if st.Games[i].ID == app && noAch(st.Games[i].Stats) {
					go t.Rebuild()
				}
			}
		}
	}
	l := t.achKept(app, lg)
	if l == nil {
		l = []achInfo{}
	}
	writeJSON(w, r, l)
}

// achImage: GET /api/ach/img?app=<id>&f=<file>, kept on this PC after the first time
func (t *Tracker) achImage(w http.ResponseWriter, r *http.Request) {
	app, f := r.URL.Query().Get("app"), r.URL.Query().Get("f")
	if !steamGame(app) || !reAchImg.MatchString(f) {
		http.Error(w, "bad request", 400)
		return
	}
	file := filepath.Join(t.env.DataDir, "ach", app, f)
	if !fileExists(file) {
		if !t.online() {
			http.NotFound(w, r)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		artGate <- struct{}{}
		a, err := fetchURL(ctx, achImgBase+app+"/"+f, nil, 2<<20)
		<-artGate
		if err != nil || a.Code != 200 || sniffImage(a.Body) == "" {
			w.Header().Set("Cache-Control", "max-age=300")
			http.NotFound(w, r)
			return
		}
		_ = os.MkdirAll(filepath.Dir(file), 0o755)
		_ = writeFileAtomic(file, a.Body)
	}
	w.Header().Set("Cache-Control", "max-age=2592000")
	http.ServeFile(w, r, file)
}
