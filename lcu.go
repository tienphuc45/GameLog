package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Matches read from the League client on this PC. Riot's API leaves some modes out (ARAM: Mayhem above all), but
// the client itself shows them in its match history. While it is open, GameLog asks it, read only, on 127.0.0.1
// with the password the client writes into its own "lockfile". The same way fills the list when there is no valid
// API key; such matches carry fewer numbers and are replaced once the API gives them.

// queues only the client knows: ARAM: Mayhem and its later variants
func mayhemQueue(q int, mode string) bool { return mode == "KIWI" || q == 2400 || q == 2450 }

type lcuClient struct {
	base string // https://127.0.0.1:port
	pass string
	hc   *http.Client
}

var lcuHTTP = &http.Client{
	Timeout: 50 * time.Second,
	Transport: &http.Transport{
		Proxy:           nil,
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // the client signs its own certificate; only ever used for 127.0.0.1
	},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// openLCU reads "LeagueClient:pid:port:password:https" from the client's folder.
func openLCU(dir string) (*lcuClient, error) {
	b, err := os.ReadFile(filepath.Join(dir, "lockfile"))
	if err != nil {
		return nil, err
	}
	p := strings.Split(strings.TrimSpace(string(b)), ":")
	if len(p) != 5 {
		return nil, errors.New("lockfile not understood")
	}
	if port, err := strconv.Atoi(p[2]); err != nil || port < 1 || port > 65535 || (p[4] != "https" && !testNet) {
		return nil, errors.New("lockfile not understood")
	}
	return &lcuClient{base: p[4] + "://127.0.0.1:" + p[2], pass: p[3], hc: lcuHTTP}, nil
}

func (c *lcuClient) get(path string, out any) error { return c.getIn(50*time.Second, path, out) }

func (c *lcuClient) getIn(d time.Duration, path string, out any) error {
	ctx, cancel := context.WithTimeout(context.Background(), d)
	defer cancel()
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+path, nil)
	if err != nil {
		return err
	}
	if c.pass != "" {
		r.SetBasicAuth("riot", c.pass)
	}
	r.Header.Set("Accept", "application/json")
	a, err := c.hc.Do(r)
	if err != nil {
		return errors.New("the League client does not answer") // never the address or password
	}
	defer a.Body.Close()
	if a.StatusCode != 200 {
		return fmt.Errorf("the League client answered %d", a.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(a.Body, 64<<20)).Decode(out)
}

type lcuGame struct {
	ID       int64  `json:"gameId"`
	Platform string `json:"platformId"`
	Created  int64  `json:"gameCreation"` // milliseconds
	Dur      int    `json:"gameDuration"`
	Queue    int    `json:"queueId"`
	Map      int    `json:"mapId"`
	Mode     string `json:"gameMode"`
	Type     string `json:"gameType"`
	Who      []struct {
		PID    int `json:"participantId"`
		Player struct {
			PUUID string `json:"puuid"`
			Name  string `json:"gameName"`
			Tag   string `json:"tagLine"`
			Old   string `json:"summonerName"`
		} `json:"player"`
	} `json:"participantIdentities"`
	Parts []struct {
		PID   int            `json:"participantId"`
		Champ int            `json:"championId"`
		Team  int            `json:"teamId"`
		S1    int            `json:"spell1Id"`
		S2    int            `json:"spell2Id"`
		Stats map[string]any `json:"stats"`
	} `json:"participants"`
	Teams []struct {
		ID     int `json:"teamId"`
		Tower  int `json:"towerKills"`
		Inhib  int `json:"inhibitorKills"`
		Dragon int `json:"dragonKills"`
		Baron  int `json:"baronKills"`
		Herald int `json:"riftHeraldKills"`
		Horde  int `json:"hordeKills"`
	} `json:"teams"`
}

type lcuPage struct {
	Platform string `json:"platformId"`
	Games    struct {
		Count int       `json:"gameCount"`
		From  int       `json:"gameIndexBegin"`
		Games []lcuGame `json:"games"`
	} `json:"games"`
}

func (g *lcuGame) id(platform string) string {
	if g.Platform != "" {
		platform = g.Platform
	}
	return strings.ToUpper(platform) + "_" + strconv.FormatInt(g.ID, 10) // as the API writes it
}

// slim turns the client's copy of a match into GameLog's; champs maps champion numbers to Riot's names for them.
func (g *lcuGame) slim(puuid, platform string, champs map[int]string) (LolMatch, bool) {
	who := map[int][2]string{} // participant -> puuid, name#tag
	for _, w := range g.Who {
		n := w.Player.Name
		if n == "" {
			n = w.Player.Old
		}
		if w.Player.Tag != "" {
			n += "#" + w.Player.Tag
		}
		who[w.PID] = [2]string{w.Player.PUUID, n}
	}
	me := -1
	for i, p := range g.Parts {
		if who[p.PID][0] == puuid {
			me = i
		}
	}
	if me < 0 || g.ID == 0 {
		return LolMatch{}, false
	}
	p := g.Parts[me]
	s := p.Stats
	i := func(k string) int { return int(numOf(s, k)) }
	m := LolMatch{ID: g.id(platform), Src: "client", Q: g.Queue, Map: g.Map, Mode: g.Mode, T: g.Created / 1000, Dur: g.Dur, Win: numOf(s, "win") == 1,
		Champ: champs[p.Champ], Lv: i("champLevel"), Side: p.Team, K: i("kills"), D: i("deaths"), A: i("assists"),
		Multi: [4]int{i("doubleKills"), i("tripleKills"), i("quadraKills"), i("pentaKills")}, N: map[string]float64{}}
	if m.Champ == "" {
		m.Champ = strconv.Itoa(p.Champ)
	}
	for _, k := range lolKeep {
		if v := numOf(s, k); v != 0 {
			m.N[k] = v
		}
	}
	for k, v := range map[string]float64{"summoner1Id": float64(p.S1), "summoner2Id": float64(p.S2), "detectorWardsPlaced": numOf(s, "visionWardsBoughtInGame"),
		"totalTimeCCDealt": numOf(s, "totalTimeCrowdControlDealt"), "placement": numOf(s, "subteamPlacement")} {
		if v != 0 {
			m.N[k] = v
		}
	}
	for n := 0; n < 7; n++ {
		if v := i("item" + strconv.Itoa(n)); v > 0 {
			m.Items = append(m.Items, v)
		}
	}
	for n := 1; n <= 6; n++ {
		if v := i("playerAugment" + strconv.Itoa(n)); v > 0 {
			m.Aug = append(m.Aug, v)
		}
	}
	if numOf(s, "gameEndedInEarlySurrender") == 1 && g.Dur < 330 {
		m.Skip = true
	} else if numOf(s, "gameEndedInSurrender") == 1 && !m.Win {
		m.Sur = 1
		if g.Dur < 20*60 {
			m.Sur = 2
		}
	}
	kills := 0.0
	for j, q := range g.Parts {
		if q.Team == p.Team {
			kills += numOf(q.Stats, "kills")
		}
		if j == me {
			continue
		}
		c := champs[q.Champ]
		if c == "" {
			c = strconv.Itoa(q.Champ)
		}
		if q.Team == p.Team && numOf(q.Stats, "playerSubteamId") == numOf(s, "playerSubteamId") {
			m.Al = append(m.Al, [2]string{c, who[q.PID][1]})
		} else {
			m.En = append(m.En, [2]string{c, who[q.PID][1]})
		}
	}
	if kills > 0 && len(g.Parts) > 1 {
		m.N["killParticipation"] = float64(int((float64(m.K+m.A)/kills)*1000)) / 1000
	}
	for _, tm := range g.Teams {
		if tm.ID != p.Team {
			continue
		}
		m.Obj = map[string]int{}
		for k, v := range map[string]int{"tower": tm.Tower, "inhibitor": tm.Inhib, "dragon": tm.Dragon, "baron": tm.Baron, "riftHerald": tm.Herald, "horde": tm.Horde} {
			if v > 0 {
				m.Obj[k] = v
			}
		}
	}
	return m, true
}

type lcuMe struct {
	PUUID string `json:"puuid"`
	Name  string `json:"gameName"`
	Tag   string `json:"tagLine"`
	Level int    `json:"summonerLevel"`
	Icon  int    `json:"profileIconId"`
}

func (m lcuMe) is(id string) bool { return m.PUUID != "" && strings.EqualFold(m.Name+"#"+m.Tag, id) }

func (c *lcuClient) whoami() (me lcuMe, err error) {
	err = c.getIn(8*time.Second, "/lol-summoner/v1/current-summoner", &me)
	return
}

// lcuChamps maps champion numbers to Riot's names for them; asked once per run.
func (t *Tracker) lcuChamps(c *lcuClient) map[int]string {
	l := t.lol
	l.mu.Lock()
	m := l.champIDs
	l.mu.Unlock()
	if len(m) > 0 {
		return m
	}
	m = map[int]string{}
	var cs []struct {
		ID    int    `json:"id"`
		Alias string `json:"alias"`
	}
	if c.get("/lol-game-data/assets/v1/champion-summary.json", &cs) == nil {
		for _, x := range cs {
			m[x.ID] = x.Alias
		}
	}
	l.mu.Lock()
	l.champIDs = m
	l.mu.Unlock()
	return m
}

const lcuPageSize = 200

// lcuSync reads the client's match history. The newest page every time; the older pages once, a page each time
// (the client keeps its last page for some minutes and then answers with that one whatever was asked).
func (t *Tracker) lcuSync(dir string) error {
	id, region, key := t.lolConfig()
	l := t.lol
	if id == "" || lolRegions[region] == "" {
		return nil
	}
	c, err := openLCU(dir)
	if err != nil {
		return err
	}
	me, err := c.whoami()
	if err != nil {
		return err
	}
	if !me.is(id) {
		return nil // somebody else is signed in: their matches are not yours
	}
	l.mu.Lock()
	l.open(region, id)
	apiOK := key != "" && l.status.Error == "" && l.status.At > 0
	have := l.loaded
	l.mu.Unlock()
	read := func(from int) (n int, same bool, err error) {
		var p lcuPage
		if err = c.get(fmt.Sprintf("/lol-match-history/v1/products/lol/%s/matches?begIndex=%d&endIndex=%d", me.PUUID, from, from+lcuPageSize-1), &p); err != nil {
			return
		}
		same = p.Games.From == from
		added := 0
		for i := range p.Games.Games {
			g := &p.Games.Games[i]
			n++
			if g.Type != "" && g.Type != "MATCHED_GAME" || g.Queue <= 0 {
				continue
			}
			mid := g.id(p.Platform)
			l.mu.Lock()
			known := l.have[mid]
			l.mu.Unlock()
			if known || (apiOK && !mayhemQueue(g.Queue, g.Mode)) {
				continue
			}
			full := *g
			var d lcuGame // the list holds only you; the match itself holds all ten
			if c.get("/lol-match-history/v1/games/"+strconv.FormatInt(g.ID, 10), &d) == nil && len(d.Parts) > 1 {
				full = d
			}
			if m, ok := full.slim(me.PUUID, p.Platform, t.lcuChamps(c)); ok {
				if err = l.add(m); err != nil {
					return
				}
				added++
			}
		}
		if added > 0 {
			log.Printf("league client: %d new matches", added)
			l.setStatus(func(s *LolStatus) { s.Client = time.Now().Unix() })
			t.push("lol", 0)
		}
		return
	}
	n, _, err := read(0)
	if err != nil {
		return err
	}
	l.setStatus(func(s *LolStatus) { s.Client = time.Now().Unix() })
	// older pages, remembered in a small file
	mark := filepath.Join(have, "client_pages")
	b, _ := os.ReadFile(mark)
	next, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	if next < 0 { // all read
		return nil
	}
	if next == 0 {
		next = lcuPageSize
		if n < lcuPageSize && n > 2 {
			return os.WriteFile(mark, []byte("-1"), 0o644)
		}
	}
	n, same, err := read(next)
	if err != nil || !same { // still the kept page: another time
		return err
	}
	if n < lcuPageSize {
		next = -1
	} else {
		next += lcuPageSize
	}
	return os.WriteFile(mark, []byte(strconv.Itoa(next)), 0o644)
}

// lcuDirs: where the client runs from, or its usual place.
func lcuDir(paths []string) string {
	for _, p := range paths {
		if d := filepath.Dir(p); fileExists(filepath.Join(d, "lockfile")) {
			return d
		}
	}
	if d := `C:\Riot Games\League of Legends`; len(paths) > 0 && fileExists(filepath.Join(d, "lockfile")) {
		return d
	}
	return ""
}

// lcuLoop asks the client while it is open: at once, every five minutes, and a few times right after a match.
// What changes from second to second (lollive.go) is asked every five seconds.
func (t *Tracker) lcuLoop(stop <-chan struct{}) {
	l := t.lol
	var next time.Time
	var after []time.Time
	var w lcuWatch
	for {
		select {
		case <-stop:
			return
		case <-time.After(5 * time.Second):
		}
		l.mu.Lock()
		dir, ended := l.client, l.ended
		if dir == "" {
			l.phase = ""
		}
		l.mu.Unlock()
		if dir == "" {
			next, w = time.Time{}, lcuWatch{}
			continue
		}
		t.lcuNow(dir, &w)
		if !ended.IsZero() && (len(after) == 0 || !slices.Contains(after, ended)) {
			after = append(after[max(0, len(after)-3):], ended)
			next = ended.Add(20 * time.Second)
		}
		now := time.Now()
		if now.Before(next) {
			continue
		}
		if err := t.lcuSync(dir); err != nil {
			log.Printf("league client: %v", err)
			next = now.Add(time.Minute)
			continue
		}
		next = now.Add(5 * time.Minute)
		if len(after) > 0 && now.Sub(after[len(after)-1]) < 8*time.Minute {
			next = now.Add(time.Minute)
		}
	}
}
