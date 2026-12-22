package main

import (
	"log"
	"strconv"
	"strings"
	"time"
)

// What happens right now: the client's phase (lobby, queue, champion select, match), your rank the moment the
// client shows it, a match as soon as the client has filed it, and the running match itself from the game's own
// Live Client Data API, which Riot provides on 127.0.0.1 for this. Everything here only reads.

type lcuWatch struct {
	game  int64 // the match being played
	ended int64 // the match that just ended and is not in the list yet
	until time.Time
	rank  time.Time
}

// lcuNow is one look at the client.
func (t *Tracker) lcuNow(dir string, w *lcuWatch) {
	l := t.lol
	c, err := openLCU(dir)
	if err != nil {
		return
	}
	var phase string
	if c.getIn(4*time.Second, "/lol-gameflow/v1/gameflow-phase", &phase) != nil {
		return
	}
	l.mu.Lock()
	l.phase = phase
	busy := watched(l.seen) || time.Since(l.ended) < 10*time.Minute
	l.mu.Unlock()
	now := time.Now()
	switch playing := phase == "InProgress" || phase == "Reconnect"; {
	case playing && w.game == 0:
		var s struct {
			Data struct {
				ID int64 `json:"gameId"`
			} `json:"gameData"`
		}
		if c.getIn(4*time.Second, "/lol-gameflow/v1/session", &s) == nil {
			w.game = s.Data.ID
		}
	case !playing && w.game != 0:
		w.ended, w.game, w.until, w.rank = w.game, 0, now.Add(6*time.Minute), time.Time{}
	}
	every := 5 * time.Minute
	if busy {
		every = 15 * time.Second
	}
	if w.ended == 0 && now.Sub(w.rank) < every {
		return
	}
	id, region, _ := t.lolConfig()
	me, err := c.whoami()
	if err != nil || lolRegions[region] == "" || !me.is(id) {
		return
	}
	if w.ended != 0 {
		if t.lcuMatch(c, me, w.ended) || now.After(w.until) {
			w.ended, w.rank = 0, time.Time{}
		}
	}
	if now.Sub(w.rank) >= every {
		w.rank = now
		t.lcuRank(c, me, region, id)
	}
}

// lcuMatch reads the match that just ended; true when there is nothing more to wait for.
func (t *Tracker) lcuMatch(c *lcuClient, me lcuMe, game int64) bool {
	var g lcuGame
	if c.getIn(8*time.Second, "/lol-match-history/v1/games/"+strconv.FormatInt(game, 10), &g) != nil || len(g.Parts) < 2 || g.Dur == 0 {
		return false
	}
	if g.Type != "" && g.Type != "MATCHED_GAME" || g.Queue <= 0 {
		return true
	}
	l := t.lol
	l.mu.Lock()
	known := l.have[g.id("")]
	l.mu.Unlock()
	if known {
		return true
	}
	m, ok := g.slim(me.PUUID, g.Platform, t.lcuChamps(c))
	if !ok || g.Platform == "" {
		return true
	}
	if err := l.add(m); err != nil {
		log.Printf("league client: %v", err)
		return true
	}
	l.setStatus(func(s *LolStatus) { s.Client = time.Now().Unix() })
	t.push("lol", 0)
	return true
}

// lcuRank takes rank, level and picture from the client.
func (t *Tracker) lcuRank(c *lcuClient, me lcuMe, region, id string) {
	var x struct {
		Queues []struct {
			Q    string `json:"queueType"`
			Tier string `json:"tier"`
			Div  string `json:"division"`
			LP   int    `json:"leaguePoints"`
			W    int    `json:"wins"`
			L    int    `json:"losses"`
		} `json:"queues"`
	}
	if c.getIn(6*time.Second, "/lol-ranked/v1/current-ranked-stats", &x) != nil {
		return
	}
	var es []LolRank
	for _, q := range x.Queues {
		if q.Q != "RANKED_SOLO_5x5" && q.Q != "RANKED_FLEX_SR" || q.Tier == "" || q.Tier == "NONE" || q.Tier == "UNRANKED" {
			continue
		}
		if q.Div == "NA" || q.Div == "" {
			q.Div = "I"
		}
		es = append(es, LolRank{Q: q.Q, Tier: strings.ToUpper(q.Tier), Div: q.Div, LP: q.LP, W: q.W, L: q.L})
	}
	l := t.lol
	l.mu.Lock()
	l.open(region, id)
	moved := l.noteRanks(es, true)
	p := lolProfile{Name: me.Name, Tag: me.Tag, Region: region, Level: me.Level, Icon: me.Icon}
	if p.Level > 0 && p != l.prof {
		l.prof, moved = p, true
	}
	if moved {
		l.keepProfile()
	}
	l.status.Client = time.Now().Unix()
	l.mu.Unlock()
	if moved {
		t.push("lol", 0)
	}
}

// ---------- the running match ----------

type lolLivePlayer struct {
	C    string `json:"c"`
	Name string `json:"n"`
	Me   bool   `json:"me,omitempty"`
	Dead bool   `json:"dead,omitempty"`
	Lv   int    `json:"lv"`
	K    int    `json:"k"`
	D    int    `json:"d"`
	A    int    `json:"a"`
	CS   int    `json:"cs"`
}

type lolLive struct {
	T     int             `json:"t"` // seconds played
	Mode  string          `json:"mode"`
	Map   int             `json:"map"`
	Gold  int             `json:"gold"`
	Items []int           `json:"items"`
	Al    []lolLivePlayer `json:"al"` // your team, you included
	En    []lolLivePlayer `json:"en"`
	at    time.Time
}

type liveData struct {
	Active struct {
		ID   string  `json:"riotId"`
		Old  string  `json:"summonerName"`
		Gold float64 `json:"currentGold"`
	} `json:"activePlayer"`
	All []struct {
		Champ string `json:"championName"`
		Raw   string `json:"rawChampionName"` // game_character_displayname_MissFortune
		Dead  bool   `json:"isDead"`
		Level int    `json:"level"`
		ID    string `json:"riotId"`
		Old   string `json:"summonerName"`
		Team  string `json:"team"`
		Items []struct {
			ID int `json:"itemID"`
		} `json:"items"`
		Scores struct {
			K  int `json:"kills"`
			D  int `json:"deaths"`
			A  int `json:"assists"`
			CS int `json:"creepScore"`
		} `json:"scores"`
	} `json:"allPlayers"`
	Game struct {
		Mode string  `json:"gameMode"`
		Time float64 `json:"gameTime"`
		Map  int     `json:"mapNumber"`
	} `json:"gameData"`
}

func (d *liveData) live() *lolLive {
	mine := d.Active.ID
	if mine == "" {
		mine = d.Active.Old
	}
	team := ""
	for _, p := range d.All {
		if mine != "" && (p.ID == mine || p.ID == "" && p.Old == mine) {
			team = p.Team
		}
	}
	if team == "" || d.Game.Time <= 0 { // watching somebody else's match, or still loading
		return nil
	}
	o := &lolLive{T: int(d.Game.Time), Mode: d.Game.Mode, Map: d.Game.Map, Gold: int(d.Active.Gold), Items: []int{}, Al: []lolLivePlayer{}, En: []lolLivePlayer{}, at: time.Now()}
	for _, p := range d.All {
		c := p.Raw[strings.LastIndex(p.Raw, "_")+1:]
		if c == "" {
			c = strings.NewReplacer(" ", "", "'", "", ".", "").Replace(p.Champ)
		}
		x := lolLivePlayer{C: c, Name: p.ID, Me: p.ID == mine || p.ID == "" && p.Old == mine, Dead: p.Dead, Lv: p.Level, K: p.Scores.K, D: p.Scores.D, A: p.Scores.A, CS: p.Scores.CS}
		if x.Name == "" {
			x.Name = p.Old
		}
		if x.Me {
			for _, it := range p.Items {
				o.Items = append(o.Items, it.ID)
			}
		}
		if p.Team == team {
			o.Al = append(o.Al, x)
		} else {
			o.En = append(o.En, x)
		}
	}
	return o
}

var liveBase = "https://127.0.0.1:2999"

// liveLoop reads the running match every three seconds, only while a match runs here and its page is open.
func (t *Tracker) liveLoop(stop <-chan struct{}) {
	l := t.lol
	for {
		select {
		case <-stop:
			return
		case <-time.After(3 * time.Second):
		}
		l.mu.Lock()
		on := l.playing && watched(l.seen)
		if !on || l.live != nil && time.Since(l.live.at) > 20*time.Second {
			l.live = nil
		}
		l.mu.Unlock()
		if !on {
			continue
		}
		var d liveData
		if (&lcuClient{base: liveBase, hc: lcuHTTP}).getIn(3*time.Second, "/liveclientdata/allgamedata", &d) != nil {
			continue
		}
		if g := d.live(); g != nil {
			l.mu.Lock()
			l.live = g
			l.mu.Unlock()
		}
	}
}
