package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// League of Legends: every match of one Riot ID, read from Riot's own API with your key and kept on this PC.
// A match never changes, so each one is asked for once; the page works out all figures from the kept list.
// PUUIDs are encrypted per key, so none is stored: the player is found again by Riot ID.

type LolMatch struct {
	ID    string             `json:"id"`
	Src   string             `json:"src,omitempty"` // "client": read from the League client, fewer numbers
	Q     int                `json:"q"`             // queue
	Map   int                `json:"map"`           // 11 Rift, 12 Howling Abyss, 30 Arena
	Mode  string             `json:"mode"`
	T     int64              `json:"t"` // start, unix seconds
	Dur   int                `json:"dur"`
	Win   bool               `json:"w"`
	Skip  bool               `json:"skip,omitempty"` // remake: not counted
	Champ string             `json:"c"`
	Lv    int                `json:"lv"`
	Pos   string             `json:"pos,omitempty"`
	Side  int                `json:"side"` // 100 blue, 200 red
	K     int                `json:"k"`
	D     int                `json:"d"`
	A     int                `json:"a"`
	Multi [4]int             `json:"mk"` // double, triple, quadra, penta
	N     map[string]float64 `json:"n"`  // every other number, by Riot's name for it; zeros left out
	Pings map[string]int     `json:"p,omitempty"`
	Obj   map[string]int     `json:"obj,omitempty"` // your team's objectives
	Sur   int                `json:"sur,omitempty"` // 1 surrendered, 2 before minute 20
	Items []int              `json:"it,omitempty"`
	Aug   []int              `json:"aug,omitempty"`
	Al    [][2]string        `json:"al,omitempty"` // allies: champion, name#tag
	En    [][2]string        `json:"en,omitempty"`
}

type LolRank struct {
	T    int64  `json:"t"`
	Q    string `json:"q"` // RANKED_SOLO_5x5, RANKED_FLEX_SR
	Tier string `json:"tier"`
	Div  string `json:"div"`
	LP   int    `json:"lp"`
	W    int    `json:"w"`
	L    int    `json:"l"`
}

type LolStatus struct {
	Running bool   `json:"running"`
	Done    int    `json:"done"`
	Total   int    `json:"total"`
	Error   string `json:"error,omitempty"`
	At      int64  `json:"at"`               // last finished sync
	Client  int64  `json:"client,omitempty"` // last time the League client on this PC answered
}

type lolProfile struct {
	Name   string `json:"name"`
	Tag    string `json:"tag"`
	Region string `json:"region"`
	Level  int    `json:"level"`
	Icon   int    `json:"icon"`
}

type lolStore struct {
	dir     string
	mu      sync.Mutex
	loaded  string // which player's files are in memory
	matches []LolMatch
	have    map[string]bool
	blocked map[string]bool // matches Riot does not give out (403), such as ARAM: Mayhem
	puuid   string
	ranks   []LolRank
	prof    lolProfile
	status  LolStatus
	calls   []time.Time // for Riot's limit of 100 calls in 2 minutes
	kick    chan struct{}
	dd      ddragon
	playing bool      // a match is running on this PC
	ended   time.Time // when the last one stopped
	client  string    // folder of the running League client
	seen    time.Time // last time a page asked for the matches
	base    string    // tests: replaces https://<host>

	champIDs map[int]string
	phase    string    // what the client is doing (Lobby, ChampSelect, InProgress, …)
	live     *lolLive  // the running match
	rankAt   time.Time // last time the API was asked for rank and level
	failAt   time.Time // last sync that failed
	badKey   bool      // Riot refused the key: nothing to ask until there is a new one
}

func newLolStore(dir string) *lolStore {
	return &lolStore{dir: dir, have: map[string]bool{}, kick: make(chan struct{}, 1)}
}

var lolRegions = map[string]string{ // platform -> routing value
	"euw1": "europe", "eun1": "europe", "tr1": "europe", "ru": "europe", "me1": "europe",
	"na1": "americas", "br1": "americas", "la1": "americas", "la2": "americas",
	"kr": "asia", "jp1": "asia",
	"vn2": "sea", "sg2": "sea", "tw2": "sea", "oc1": "sea",
}

func splitRiotID(id string) (name, tag string, ok bool) {
	i := strings.LastIndex(id, "#")
	if i < 0 {
		return "", "", false
	}
	name, tag = strings.TrimSpace(id[:i]), strings.TrimSpace(id[i+1:])
	return name, tag, name != "" && tag != "" && len([]rune(name)) <= 32 && len([]rune(tag)) <= 10
}

// regionNames: how profile sites and players write the servers.
var regionNames = map[string]string{"euw": "euw1", "eune": "eun1", "na": "na1", "vn": "vn2", "sg": "sg2", "sea": "sg2",
	"ph": "sg2", "th": "sg2", "tw": "tw2", "jp": "jp1", "br": "br1", "lan": "la1", "las": "la2", "oce": "oc1", "tr": "tr1", "me": "me1"}

// parseRiotID reads a Riot ID (Name#TAG) or a profile link such as op.gg/lol/summoners/euw/Name-TAG; a server
// named in the link wins over the chosen one. An empty id stays empty.
func parseRiotID(s, region string) (id, reg string, err error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", region, nil
	}
	if i := strings.Index(s, "://"); i >= 0 || strings.Count(s, "/") >= 2 {
		if i >= 0 {
			s = s[i+3:]
		}
		if j := strings.IndexAny(s, "?#"); j >= 0 {
			s = s[:j]
		}
		parts := strings.Split(strings.Trim(s, "/"), "/")
		s = ""
		for i := 1; i < len(parts); i++ {
			p, e := url.PathUnescape(strings.ReplaceAll(parts[i], "+", " "))
			if e != nil {
				p = parts[i]
			}
			low := strings.ToLower(p)
			if r := regionNames[low]; r != "" {
				region = r
			} else if lolRegions[low] != "" {
				region = low
			} else if j := strings.LastIndex(p, "-"); s == "" && j > 0 && j < len(p)-1 {
				s = p[:j] + "#" + p[j+1:]
			}
		}
	}
	name, tag, ok := splitRiotID(s)
	if !ok {
		return "", region, errors.New(T("Riot ID phải có dạng Tên#TAG"))
	}
	if lolRegions[region] == "" {
		return "", region, errors.New(T("Hãy chọn máy chủ"))
	}
	return name + "#" + tag, region, nil
}

func (l *lolStore) playerDir(region, id string) string {
	return filepath.Join(l.dir, region+"_"+badPathChars.ReplaceAllString(strings.ToLower(strings.ReplaceAll(id, "#", "-")), "_"))
}

// open loads a player's files (matches.jsonl, ranks.json, profile.json). Must be called with mu held.
func (l *lolStore) open(region, id string) {
	dir := l.playerDir(region, id)
	if l.loaded == dir {
		return
	}
	l.loaded, l.matches, l.have, l.ranks, l.prof, l.puuid = dir, nil, map[string]bool{}, nil, lolProfile{}, ""
	l.blocked = map[string]bool{}
	eachLine(filepath.Join(dir, "blocked.txt"), func(b []byte) { l.blocked[string(b)] = true })
	at := map[string]int{}
	if b, err := os.ReadFile(filepath.Join(dir, "matches.jsonl")); err == nil {
		for _, ln := range strings.Split(string(b), "\n") {
			var m LolMatch
			if ln == "" || json.Unmarshal([]byte(ln), &m) != nil || m.ID == "" {
				continue
			}
			if i, ok := at[m.ID]; ok {
				if l.matches[i].Src != "" && m.Src == "" { // the API's copy came later and holds more
					l.matches[i] = m
				}
				continue
			}
			l.have[m.ID] = true
			at[m.ID] = len(l.matches)
			l.matches = append(l.matches, m)
		}
	}
	if b, err := os.ReadFile(filepath.Join(dir, "ranks.json")); err == nil {
		_ = json.Unmarshal(b, &l.ranks)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "profile.json")); err == nil {
		_ = json.Unmarshal(b, &l.prof)
	}
	sort.Slice(l.matches, func(i, j int) bool { return l.matches[i].T > l.matches[j].T })
}

func (l *lolStore) block(id string) {
	f, err := os.OpenFile(filepath.Join(l.loaded, "blocked.txt"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err == nil {
		_, _ = f.WriteString(id + "\n")
		f.Close()
	}
}

func (l *lolStore) add(m LolMatch) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	old := -1
	if l.have[m.ID] {
		for i := range l.matches {
			if l.matches[i].ID == m.ID && l.matches[i].Src != "" && m.Src == "" {
				old = i
			}
		}
		if old < 0 {
			return nil
		}
	}
	if err := os.MkdirAll(l.loaded, 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(l.loaded, "matches.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	b, _ := json.Marshal(m)
	_, err = f.Write(append(b, '\n'))
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	l.have[m.ID] = true
	if old >= 0 {
		l.matches[old] = m
	} else {
		l.matches = append(l.matches, m)
	}
	sort.Slice(l.matches, func(i, j int) bool { return l.matches[i].T > l.matches[j].T })
	return nil
}

// ---------- Riot API ----------

type riotError struct {
	code int
	msg  string
}

func (e riotError) Error() string { return e.msg }

// throttle keeps below 20 calls a second and 100 in two minutes, the limits of a development or personal key.
func (l *lolStore) throttle(stop <-chan struct{}) error {
	for {
		l.mu.Lock()
		now := time.Now()
		for len(l.calls) > 0 && now.Sub(l.calls[0]) > 121*time.Second {
			l.calls = l.calls[1:]
		}
		wait := time.Duration(0)
		if len(l.calls) >= 95 {
			wait = 121*time.Second - now.Sub(l.calls[0])
		} else if n := len(l.calls); n >= 15 && now.Sub(l.calls[n-15]) < 1100*time.Millisecond {
			wait = 300 * time.Millisecond
		}
		if wait == 0 {
			l.calls = append(l.calls, now)
			l.mu.Unlock()
			return nil
		}
		l.mu.Unlock()
		select {
		case <-stop:
			return errors.New("stopped")
		case <-time.After(wait):
		}
	}
}

func (l *lolStore) get(stop <-chan struct{}, host, path, key string, out any) error {
	for try := 0; ; try++ {
		if err := l.throttle(stop); err != nil {
			return err
		}
		base := "https://" + host + ".api.riotgames.com"
		if l.base != "" {
			base = l.base
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		a, err := fetchURL(ctx, base+path, map[string]string{"X-Riot-Token": key}, 16<<20)
		cancel()
		if err != nil {
			if try < 2 {
				time.Sleep(time.Duration(try+1) * 2 * time.Second)
				continue
			}
			return errors.New(T("Không kết nối được tới Riot"))
		}
		switch {
		case a.Code == 200:
			return json.Unmarshal(a.Body, out)
		case a.Code == 401 || a.Code == 403:
			return riotError{a.Code, T("Riot không nhận key này. Key dùng thử hết hạn sau 24 giờ: lấy key mới rồi dán lại.")}
		case a.Code == 404:
			return riotError{404, "not found"}
		case a.Code == 429:
			s, _ := strconv.Atoi(a.Header.Get("Retry-After"))
			if s <= 0 || s > 300 {
				s = 20
			}
			if try > 8 {
				return riotError{429, T("Riot đang giới hạn số lần hỏi, thử lại sau")}
			}
			select {
			case <-stop:
				return errors.New("stopped")
			case <-time.After(time.Duration(s+1) * time.Second):
			}
		case a.Code >= 500 && try < 3:
			time.Sleep(time.Duration(try+1) * 3 * time.Second)
		default:
			return riotError{a.Code, fmt.Sprintf(T("Riot trả lời lỗi %d"), a.Code)}
		}
	}
}

func (t *Tracker) lolConfig() (id, region, key string) {
	t.dbmu.Lock()
	defer t.dbmu.Unlock()
	c := t.db.Config
	return c.LolID, c.LolRegion, c.LolKey
}

// SetLol saves the Riot ID, region and (when given) the API key, and starts a sync.
func (t *Tracker) SetLol(id, region, key string) error {
	id, region, err := parseRiotID(id, region)
	if err != nil {
		return err
	}
	key = strings.TrimSpace(key)
	if key != "" && !regexp.MustCompile(`^RGAPI-[0-9A-Za-z-]{20,60}$`).MatchString(key) {
		return errors.New(T("Key của Riot bắt đầu bằng RGAPI-"))
	}
	t.dbmu.Lock()
	t.db.Config.LolID, t.db.Config.LolRegion = id, region
	if key != "" {
		t.db.Config.LolKey = key
	}
	t.save()
	t.dbmu.Unlock()
	kick(t.lol.kick)
	return nil
}

func kick(c chan struct{}) {
	select {
	case c <- struct{}{}:
	default:
	}
}

func (l *lolStore) setStatus(fn func(s *LolStatus)) {
	l.mu.Lock()
	fn(&l.status)
	l.mu.Unlock()
}

// lolSync brings the match list up to date: new matches first, then older ones that are still missing.
func (t *Tracker) lolSync(stop <-chan struct{}) {
	id, region, key := t.lolConfig()
	name, tag, ok := splitRiotID(id)
	l := t.lol
	if !ok || lolRegions[region] == "" {
		return
	}
	l.mu.Lock()
	l.open(region, id)
	l.mu.Unlock()
	if key == "" || !t.online() {
		return
	}
	route := lolRegions[region]
	l.setStatus(func(s *LolStatus) { s.Running, s.Error, s.Done, s.Total = true, "", 0, 0 })
	err := func() error {
		var acc struct {
			PUUID string `json:"puuid"`
			Name  string `json:"gameName"`
			Tag   string `json:"tagLine"`
		}
		acctHost := route
		if route == "sea" { // the account service has no sea host
			acctHost = "asia"
		}
		if err := l.get(stop, acctHost, "/riot/account/v1/accounts/by-riot-id/"+url.PathEscape(name)+"/"+url.PathEscape(tag), key, &acc); err != nil {
			var re riotError
			if errors.As(err, &re) && re.code == 404 {
				return fmt.Errorf(T("Không tìm thấy Riot ID %s"), id)
			}
			return err
		}
		l.mu.Lock()
		l.puuid = acc.PUUID
		slim := map[string]bool{} // matches the client gave us: the API knows more about them
		for i := range l.matches {
			if m := &l.matches[i]; m.Src != "" && !mayhemQueue(m.Q, m.Mode) {
				slim[m.ID] = true
			}
		}
		l.mu.Unlock()
		t.lolProfile(stop, region, key, acc.PUUID, acc.Name, acc.Tag)
		// the list of match ids, newest first; stop at the first page that brings nothing new once history is complete
		full := fileExists(filepath.Join(l.loaded, "complete"))
		var todo []string
		for start := 0; start < 20000; start += 100 {
			var ids []string
			if err := l.get(stop, route, fmt.Sprintf("/lol/match/v5/matches/by-puuid/%s/ids?start=%d&count=100", acc.PUUID, start), key, &ids); err != nil {
				return err
			}
			fresh := 0
			l.mu.Lock()
			for _, x := range ids {
				if (!l.have[x] || slim[x]) && !l.blocked[x] {
					todo = append(todo, x)
					fresh++
				}
			}
			l.mu.Unlock()
			l.setStatus(func(s *LolStatus) { s.Total = len(todo) })
			if len(ids) < 100 || (full && fresh == 0) {
				break
			}
		}
		for _, x := range todo {
			var raw riotMatch
			err := l.get(stop, route, "/lol/match/v5/matches/"+x, key, &raw)
			var re riotError
			if errors.As(err, &re) && (re.code == 404 || re.code == 403) { // the key works, so 403 means: this match is not given out
				if re.code == 403 {
					l.mu.Lock()
					l.blocked[x] = true
					l.mu.Unlock()
					l.block(x)
				}
				l.setStatus(func(s *LolStatus) { s.Done++ })
				continue
			}
			if err != nil {
				return err
			}
			if m, ok := slimMatch(&raw, acc.PUUID); ok {
				if err := l.add(m); err != nil {
					return err
				}
			}
			l.setStatus(func(s *LolStatus) { s.Done++ })
		}
		return os.WriteFile(filepath.Join(l.loaded, "complete"), nil, 0o644)
	}()
	defer t.push("lol", 0)
	var re riotError
	l.mu.Lock()
	l.badKey = errors.As(err, &re) && (re.code == 401 || re.code == 403)
	l.failAt = time.Now()
	l.mu.Unlock()
	l.setStatus(func(s *LolStatus) {
		s.Running = false
		if err != nil {
			s.Error = err.Error()
			log.Printf("league sync: %v", err)
		} else {
			s.At = time.Now().Unix()
		}
	})
}

// lolProfile asks for level, picture and rank; true when one of them moved.
func (t *Tracker) lolProfile(stop <-chan struct{}, region, key, puuid, name, tag string) bool {
	l := t.lol
	var sum struct {
		Icon  int `json:"profileIconId"`
		Level int `json:"summonerLevel"`
	}
	l.mu.Lock()
	p := l.prof // kept when Riot does not answer this one
	l.rankAt = time.Now()
	l.mu.Unlock()
	p.Name, p.Tag, p.Region = name, tag, region
	if l.get(stop, region, "/lol/summoner/v4/summoners/by-puuid/"+puuid, key, &sum) == nil {
		p.Icon, p.Level = sum.Icon, sum.Level
	}
	var es []struct {
		Q    string `json:"queueType"`
		Tier string `json:"tier"`
		Div  string `json:"rank"`
		LP   int    `json:"leaguePoints"`
		W    int    `json:"wins"`
		L    int    `json:"losses"`
	}
	_ = l.get(stop, region, "/lol/league/v4/entries/by-puuid/"+puuid, key, &es)
	rs := []LolRank{}
	for _, e := range es {
		rs = append(rs, LolRank{Q: e.Q, Tier: e.Tier, Div: e.Div, LP: e.LP, W: e.W, L: e.L})
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	moved := l.noteRanks(rs, false)
	if p != l.prof {
		l.prof, moved = p, true
	}
	if moved {
		l.keepProfile()
	}
	return moved
}

// noteRanks adds a point to the rank history when something moved. The client does not always tell the defeats;
// then the known number stays. mu must be held.
func (l *lolStore) noteRanks(es []LolRank, client bool) bool {
	moved := false
	for _, e := range es {
		last := LolRank{}
		for _, r := range l.ranks {
			if r.Q == e.Q {
				last = r
			}
		}
		if client && e.L == 0 {
			e.L = last.L
		}
		e.T = last.T
		if last == e {
			continue
		}
		e.T = time.Now().Unix()
		if n := len(l.ranks) - 1; !client && last.Tier == e.Tier && last.Div == e.Div && last.LP == e.LP && n >= 0 && l.ranks[n] == last && e.T-last.T < 3600 {
			l.ranks[n].W, l.ranks[n].L = e.W, e.L // the same step, now with the full record
		} else {
			l.ranks = append(l.ranks, e)
		}
		moved = true
	}
	return moved
}

// keepProfile writes the rank history and the profile. mu must be held.
func (l *lolStore) keepProfile() {
	_ = os.MkdirAll(l.loaded, 0o755)
	if b, err := json.Marshal(l.ranks); err == nil {
		_ = writeFileAtomic(filepath.Join(l.loaded, "ranks.json"), b)
	}
	if b, err := json.Marshal(l.prof); err == nil {
		_ = writeFileAtomic(filepath.Join(l.loaded, "profile.json"), b)
	}
}

type riotMatch struct {
	Meta struct {
		ID string `json:"matchId"`
	} `json:"metadata"`
	Info struct {
		Queue    int              `json:"queueId"`
		Map      int              `json:"mapId"`
		Mode     string           `json:"gameMode"`
		Start    int64            `json:"gameStartTimestamp"`
		Duration int              `json:"gameDuration"`
		End      int64            `json:"gameEndTimestamp"`
		Parts    []map[string]any `json:"participants"`
		Teams    []struct {
			ID  int `json:"teamId"`
			Obj map[string]struct {
				Kills int `json:"kills"`
			} `json:"objectives"`
		} `json:"teams"`
	} `json:"info"`
}

// lolKeep are the numbers kept per match, from the participant or its "challenges".
var lolKeep = []string{
	"totalDamageDealtToChampions", "physicalDamageDealtToChampions", "magicDamageDealtToChampions", "trueDamageDealtToChampions",
	"totalDamageTaken", "totalHeal", "goldEarned", "goldSpent", "totalMinionsKilled", "neutralMinionsKilled", "visionScore", "wardsPlaced",
	"wardsKilled", "detectorWardsPlaced", "totalTimeSpentDead", "longestTimeSpentLiving", "spell1Casts", "spell2Casts", "spell3Casts",
	"spell4Casts", "summoner1Casts", "summoner2Casts", "summoner1Id", "summoner2Id", "damageDealtToTurrets", "turretKills", "objectivesStolen",
	"firstBloodKill", "firstTowerKill", "largestKillingSpree", "timeCCingOthers", "placement", "playerSubteamId", "totalTimeCCDealt",
}

var lolChallenge = []string{
	"skillshotsHit", "skillshotsDodged", "killParticipation", "snowballsHit", "poroExplosions", "scuttleCrabKills", "epicMonsterSteals",
	"maxCsAdvantageOnLaneOpponent", "soloKills", "turretPlatesTaken", "laneMinionsFirst10Minutes", "damagePerMinute", "goldPerMinute",
	"teamDamagePercentage", "killsNearEnemyTurret", "outnumberedKills", "survivedSingleDigitHpCount", "takedownsBeforeJungleMinionSpawn",
	"wardTakedowns", "controlWardsPlaced", "saveAllyFromDeath", "perfectGame", "flawlessAces", "bountyGold", "earlyLaningPhaseGoldExpAdvantage",
	"laningPhaseGoldExpAdvantage", "visionScoreAdvantageLaneOpponent", "maxLevelLeadLaneOpponent",
}

func numOf(m map[string]any, k string) float64 {
	switch v := m[k].(type) {
	case float64:
		return v
	case bool:
		if v {
			return 1
		}
	}
	return 0
}

func strOf(m map[string]any, k string) string { s, _ := m[k].(string); return s }

func riotName(p map[string]any) string {
	n, g := strOf(p, "riotIdGameName"), strOf(p, "riotIdTagline")
	if n == "" {
		n = strOf(p, "summonerName")
	}
	if g != "" {
		n += "#" + g
	}
	return n
}

func slimMatch(r *riotMatch, puuid string) (LolMatch, bool) {
	var me map[string]any
	for _, p := range r.Info.Parts {
		if strOf(p, "puuid") == puuid {
			me = p
		}
	}
	if me == nil || r.Meta.ID == "" {
		return LolMatch{}, false
	}
	dur := r.Info.Duration
	if r.Info.End == 0 { // before patch 11.20 the duration was in milliseconds
		dur /= 1000
	}
	i := func(k string) int { return int(numOf(me, k)) }
	m := LolMatch{ID: r.Meta.ID, Q: r.Info.Queue, Map: r.Info.Map, Mode: r.Info.Mode, T: r.Info.Start / 1000, Dur: dur,
		Win: numOf(me, "win") == 1, Champ: strOf(me, "championName"), Lv: i("champLevel"), Pos: strOf(me, "teamPosition"), Side: i("teamId"),
		K: i("kills"), D: i("deaths"), A: i("assists"), Multi: [4]int{i("doubleKills"), i("tripleKills"), i("quadraKills"), i("pentaKills")},
		N: map[string]float64{}, Pings: map[string]int{}}
	ch, _ := me["challenges"].(map[string]any)
	put := func(src map[string]any, k string) {
		if v := numOf(src, k); v != 0 {
			m.N[k] = float64(int64(v*1000+0.5)) / 1000
		}
	}
	for _, k := range lolKeep {
		put(me, k)
	}
	for _, k := range lolChallenge {
		put(ch, k)
	}
	for k := range me {
		if strings.HasSuffix(k, "Pings") {
			if v := i(k); v > 0 {
				m.Pings[strings.TrimSuffix(k, "Pings")] = v
			}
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
	early := numOf(me, "gameEndedInEarlySurrender") == 1
	if early && dur < 330 {
		m.Skip = true
	} else if numOf(me, "gameEndedInSurrender") == 1 && !m.Win {
		m.Sur = 1
		if dur < 20*60 {
			m.Sur = 2
		}
	}
	arena := numOf(me, "playerSubteamId") > 0
	for _, p := range r.Info.Parts {
		if strOf(p, "puuid") == puuid {
			continue
		}
		o := [2]string{strOf(p, "championName"), riotName(p)}
		same := numOf(p, "teamId") == numOf(me, "teamId")
		if arena {
			same = numOf(p, "playerSubteamId") == numOf(me, "playerSubteamId")
		}
		if same {
			m.Al = append(m.Al, o)
		} else {
			m.En = append(m.En, o)
		}
	}
	for _, tm := range r.Info.Teams {
		if tm.ID == m.Side {
			m.Obj = map[string]int{}
			for k, v := range tm.Obj {
				if v.Kills > 0 {
					m.Obj[k] = v.Kills
				}
			}
		}
	}
	return m, true
}

// ---------- champion names and pictures (Riot's Data Dragon) ----------

type ddragon struct {
	mu    sync.Mutex
	at    time.Time
	ver   string
	names map[string]map[string]string // language -> champion id -> name
}

var ddBase = "https://ddragon.leagueoflegends.com"

func (t *Tracker) lolNames(lg string) (string, map[string]string) {
	d := &t.lol.dd
	d.mu.Lock()
	defer d.mu.Unlock()
	file := filepath.Join(t.lol.dir, "champions_"+lg+".json")
	if d.names == nil {
		d.names = map[string]map[string]string{}
	}
	if d.names[lg] == nil {
		if b, err := os.ReadFile(file); err == nil {
			var x struct {
				Ver   string            `json:"ver"`
				Names map[string]string `json:"names"`
			}
			if json.Unmarshal(b, &x) == nil {
				d.names[lg], d.ver = x.Names, x.Ver
				d.at = modTime(file)
			}
		}
	}
	if (d.names[lg] != nil && time.Since(d.at) < 24*time.Hour) || !t.online() {
		return d.ver, d.names[lg]
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	d.at = time.Now().Add(-23 * time.Hour) // on failure: ask again in an hour
	a, err := fetchURL(ctx, ddBase+"/api/versions.json", nil, 1<<20)
	var vs []string
	if err != nil || a.Code != 200 || json.Unmarshal(a.Body, &vs) != nil || len(vs) == 0 {
		return d.ver, d.names[lg]
	}
	loc := map[string]string{"vi": "vi_VN", "de": "de_DE"}[lg]
	if loc == "" {
		loc = "en_US"
	}
	a, err = fetchURL(ctx, ddBase+"/cdn/"+vs[0]+"/data/"+loc+"/champion.json", nil, 8<<20)
	var c struct {
		Data map[string]struct {
			Name string `json:"name"`
		} `json:"data"`
	}
	if err != nil || a.Code != 200 || json.Unmarshal(a.Body, &c) != nil || len(c.Data) == 0 {
		return d.ver, d.names[lg]
	}
	ns := map[string]string{}
	for k, v := range c.Data {
		ns[k] = v.Name
	}
	d.ver, d.names[lg], d.at = vs[0], ns, time.Now()
	_ = os.MkdirAll(t.lol.dir, 0o755)
	if b, err := json.Marshal(map[string]any{"ver": d.ver, "names": ns}); err == nil {
		_ = writeFileAtomic(file, b)
	}
	return d.ver, ns
}

var reChamp = regexp.MustCompile(`^[A-Za-z0-9]{1,24}$`)

// lolImage: GET /api/lol/img?k=icon|card|splash|item|profile&id=… , kept on disk after the first time
func (t *Tracker) lolImage(w http.ResponseWriter, r *http.Request) {
	k, id := r.URL.Query().Get("k"), r.URL.Query().Get("id")
	if !reChamp.MatchString(id) {
		http.Error(w, "bad request", 400)
		return
	}
	if k == "ui" || k == "aug" {
		t.lolUIImage(w, r, k, id)
		return
	}
	if id == "FiddleSticks" { // the match list and the picture server spell this one differently
		id = "Fiddlesticks"
	}
	mid := id
	if id == "Fiddlesticks" { // and the centred splash the other way round again
		mid = "FiddleSticks"
	}
	ver, _ := t.lolNames(lang())
	path := map[string]string{
		"icon": "/cdn/" + ver + "/img/champion/" + id + ".png", "card": "/cdn/img/champion/loading/" + id + "_0.jpg",
		"splash": "/cdn/img/champion/splash/" + id + "_0.jpg", "center": "/cdn/img/champion/centered/" + mid + "_0.jpg", "item": "/cdn/" + ver + "/img/item/" + id + ".png",
		"profile": "/cdn/" + ver + "/img/profileicon/" + id + ".png", "spell": "/cdn/" + ver + "/img/spell/" + id + ".png"}[k]
	if path == "" {
		http.Error(w, "bad request", 400)
		return
	}
	file := filepath.Join(t.lol.dir, "img", k+"_"+id+filepath.Ext(path))
	if !fileExists(file) {
		if ver == "" || !t.online() {
			http.NotFound(w, r)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		artGate <- struct{}{}
		a, err := fetchURL(ctx, ddBase+path, nil, 8<<20)
		<-artGate
		if err != nil || a.Code != 200 || sniffImage(a.Body) == "" {
			w.Header().Set("Cache-Control", "max-age=300")
			http.NotFound(w, r)
			return
		}
		_ = os.MkdirAll(filepath.Dir(file), 0o755)
		_ = writeFileAtomic(file, a.Body)
	}
	w.Header().Set("Cache-Control", "max-age=604800")
	http.ServeFile(w, r, file)
}

type lolAnswer struct {
	ID      string            `json:"id"`
	Region  string            `json:"region"`
	HasKey  bool              `json:"hasKey"`
	Online  bool              `json:"online"`
	Profile lolProfile        `json:"profile"`
	Status  LolStatus         `json:"status"`
	Ranks   []LolRank         `json:"ranks"`
	Matches []LolMatch        `json:"matches"`
	Champs  map[string]string `json:"champs"`
	Augs    map[string]lolAug `json:"augs,omitempty"` // augments met in Arena and ARAM: Mayhem
	Client  bool              `json:"client"`         // the League client is open on this PC
	Phase   string            `json:"phase,omitempty"`
	Live    *lolLive          `json:"live,omitempty"` // the match running on this PC
}

// withAugs adds the names of the augments in these matches.
func (t *Tracker) withAugs(a lolAnswer) lolAnswer {
	var all map[string]lolAug
	for _, m := range a.Matches {
		for _, x := range m.Aug {
			if all == nil {
				if all = t.lolAugments(lang()); all == nil {
					return a
				}
				a.Augs = map[string]lolAug{}
			}
			k := strconv.Itoa(x)
			if v, ok := all[k]; ok {
				a.Augs[k] = v
			}
		}
	}
	return a
}

func (t *Tracker) lolAnswer() lolAnswer {
	id, region, key := t.lolConfig()
	_, names := t.lolNames(lang())
	l := t.lol
	l.mu.Lock()
	defer l.mu.Unlock()
	if id != "" {
		l.open(region, id)
	}
	a := lolAnswer{ID: id, Region: region, HasKey: key != "", Online: t.online(), Profile: l.prof, Status: l.status,
		Ranks: append([]LolRank{}, l.ranks...), Matches: append([]LolMatch{}, l.matches...), Champs: names}
	if id == "" {
		a.Matches, a.Ranks = []LolMatch{}, []LolRank{}
	}
	a.Client, a.Phase, a.Live = l.client != "", l.phase, l.live
	return a
}

// watched: a page asked for this within the last minute and a half, so it is on somebody's screen.
func watched(at time.Time) bool { return time.Since(at) < 90*time.Second }

// onlineLoop does the background fetching. While their page is open (the page itself asks every few seconds) League
// matches are looked for every 20 seconds, the rank every minute, chess games every minute; otherwise all of it every
// ten minutes. A look costs one small request, the rest is read only when it found something new. Everything is read
// again every six hours.
func (t *Tracker) onlineLoop(stop <-chan struct{}) {
	go t.chessAnalyseLoop(stop)
	go t.lcuLoop(stop)
	go t.liveLoop(stop)
	select {
	case <-stop:
		return
	case <-time.After(8 * time.Second):
	}
	loop := func(kick chan struct{}, pace func() time.Duration, full func(), peek func() bool) {
		var lastFull, lastPeek time.Time
		for {
			now := time.Now()
			every := pace()
			if now.Sub(lastFull) > 6*time.Hour {
				full()
				lastFull, lastPeek = time.Now(), time.Now()
			} else if now.Sub(lastPeek) >= every {
				lastPeek = now
				if peek() {
					full()
				}
			}
			select {
			case <-stop:
				return
			case <-kick:
				full()
				lastFull, lastPeek = time.Now(), time.Now()
			case <-time.After(5 * time.Second):
			}
		}
	}
	// a first League download takes many minutes; chess must not wait for it
	go loop(t.lol.kick, func() time.Duration {
		t.lol.mu.Lock()
		defer t.lol.mu.Unlock()
		if watched(t.lol.seen) || time.Since(t.lol.ended) < 10*time.Minute {
			return 20 * time.Second
		}
		return 10 * time.Minute
	}, func() { t.lolSync(stop) }, func() bool { return t.lolPeek(stop) })
	go loop(t.chess.kick, func() time.Duration {
		t.chess.mu.Lock()
		defer t.chess.mu.Unlock()
		if watched(t.chess.seen) {
			return time.Minute
		}
		return 10 * time.Minute
	}, func() { t.chessSync(stop) }, t.chessPeek)
	for {
		t.fillNames()
		t.fillAch(stop)
		select {
		case <-stop:
			return
		case <-time.After(30 * time.Minute):
		}
	}
}

// lolPeek asks for the newest match ids and tells whether one of them is new.
func (t *Tracker) lolPeek(stop <-chan struct{}) bool {
	id, region, key := t.lolConfig()
	l := t.lol
	l.mu.Lock()
	puuid, name, tag, bad := l.puuid, l.prof.Name, l.prof.Tag, l.status.Error != ""
	again, rank := !l.badKey && time.Since(l.failAt) > 90*time.Second, time.Since(l.rankAt) > 55*time.Second
	l.mu.Unlock()
	if id == "" || key == "" || !t.online() {
		return false
	}
	if bad { // with a key that ran out there is nothing to ask, saving a new one starts a sync; anything else may be over
		return again
	}
	if puuid == "" {
		return false
	}
	if rank && name != "" && t.lolProfile(stop, region, key, puuid, name, tag) {
		t.push("lol", 0)
	}
	var ids []string
	if err := l.get(stop, lolRegions[region], "/lol/match/v5/matches/by-puuid/"+puuid+"/ids?start=0&count=5", key, &ids); err != nil {
		var re riotError
		if errors.As(err, &re) && (re.code == 401 || re.code == 403) {
			l.setStatus(func(s *LolStatus) { s.Error = err.Error() })
			l.mu.Lock()
			l.badKey = true
			l.mu.Unlock()
			t.push("lol", 0)
		}
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.status.At = time.Now().Unix()
	for _, x := range ids {
		if !l.have[x] && !l.blocked[x] {
			return true
		}
	}
	return false
}

// noteLeague: a match on this PC pauses the chess analysis, and the list is read again soon after it ends.
func (t *Tracker) noteLeague(on bool) {
	l := t.lol
	l.mu.Lock()
	was := l.playing
	l.playing = on
	if was && !on {
		l.ended = time.Now()
	}
	l.mu.Unlock()
	if was && !on {
		for _, s := range []time.Duration{40, 100, 240} { // Riot needs a moment to file the match
			time.AfterFunc(s*time.Second, func() { kick(l.kick) })
		}
	}
}
