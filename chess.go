package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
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

// Chess.com: every finished game of one member from the public data API (no key, no sign-in), kept on this PC.
// The analysis (accuracy, blunders, brilliant moves) is GameLog's own, made with Stockfish on this PC (engine.go):
// Chess.com's game reviews are not part of the public data.

type ChessGame struct {
	ID    string     `json:"id"`
	URL   string     `json:"url"`
	T     int64      `json:"t"`           // when it ended
	S     int64      `json:"s,omitempty"` // when it began
	Class string     `json:"cl"`          // bullet, blitz, rapid, daily
	TC    string     `json:"tc"`          // "600", "180+2", "1/86400"
	Rules string     `json:"r,omitempty"` // empty for ordinary chess
	Rated bool       `json:"rated"`
	Black bool       `json:"b,omitempty"` // you played Black
	Me    int        `json:"me"`          // your rating after the game
	Opp   int        `json:"opp"`
	Name  string     `json:"on"`  // the opponent
	Res   float64    `json:"res"` // 1, 0.5, 0
	How   string     `json:"how"` // checkmated, resigned, timeout, abandoned, stalemate, …
	ECO   string     `json:"eco,omitempty"`
	Open  string     `json:"op,omitempty"`  // opening name
	N     int        `json:"n"`             // half-moves
	Left  float64    `json:"left"`          // your clock at the end, as a share of the starting time (-1 unknown)
	Avg   float64    `json:"avg"`           // your average seconds per move
	Acc   [2]float64 `json:"acc,omitempty"` // Chess.com's own accuracy (you, opponent), where a review was made
	A     *ChessSum  `json:"a,omitempty"`   // GameLog's analysis
	Moves string     `json:"mv,omitempty"`  // SAN, spaces between
	Clk   []int      `json:"clk,omitempty"` // tenths of a second left after each half-move
	FEN   string     `json:"fen,omitempty"` // start position when it is not the usual one
}

type chessProfile struct {
	Name   string `json:"name"`
	User   string `json:"user"`
	Avatar string `json:"avatar,omitempty"`
	Joined int64  `json:"joined"`
	Seen   int64  `json:"seen"`
	URL    string `json:"url"`
}

type chessRating struct {
	Class  string `json:"cl"`
	Rating int    `json:"rating"`
	RD     int    `json:"rd"`
	At     int64  `json:"at"`
	Best   int    `json:"best"`
	BestAt int64  `json:"bestAt"`
	W      int    `json:"w"`
	L      int    `json:"l"`
	D      int    `json:"d"`
}

type chessStatus struct {
	Running bool   `json:"running"`
	Done    int    `json:"done"` // months read
	Total   int    `json:"total"`
	Error   string `json:"error,omitempty"`
	At      int64  `json:"at"`
	Engine  string `json:"engine"` // "", "get", "ready"
	EngErr  string `json:"engErr,omitempty"`
	EngName string `json:"engName,omitempty"`
	Paused  bool   `json:"paused"` // analysis waits because a game is running
	Off     bool   `json:"off"`    // analysis switched off by you
	Left    int    `json:"left"`   // games still to analyse
	Now     string `json:"now,omitempty"`
}

type chessInfo struct {
	Profile chessProfile   `json:"profile"`
	Ratings []chessRating  `json:"ratings"`
	Puzzle  int            `json:"puzzle"` // best puzzle rating
	Rush    int            `json:"rush"`
	Done    map[string]int `json:"done"` // month address -> games, for months that are over
}

type chessStore struct {
	dir    string
	mu     sync.Mutex
	loaded string
	games  []ChessGame
	idx    map[string]int
	info   chessInfo
	an     map[string]*ChessAnalysis
	status chessStatus
	kick   chan struct{}
	wake   chan struct{} // for the analysis loop
	seen   time.Time     // last time a page asked for the games
	etag   [2]string     // address and mark of this month's games as last read
	base   string
}

func newChessStore(dir string) *chessStore {
	return &chessStore{dir: dir, idx: map[string]int{}, an: map[string]*ChessAnalysis{}, kick: make(chan struct{}, 1), wake: make(chan struct{}, 1), base: "https://api.chess.com"}
}

var reChessUser = regexp.MustCompile(`^[A-Za-z0-9_-]{2,40}$`)

// chessUserOf accepts a name or a profile address.
func chessUserOf(s string) string {
	s = strings.TrimSpace(s)
	for _, p := range []string{"chess.com/member/", "chess.com/stats/overview/"} {
		if i := strings.Index(strings.ToLower(s), p); i >= 0 {
			s = strings.TrimLeft(s[i+len(p):], "/")
			if j := strings.IndexAny(s, "/?#"); j >= 0 {
				s = s[:j]
			}
		}
	}
	return strings.TrimPrefix(s, "@")
}

// parseChessUser reads what people type or paste (name, profile link); "" stays "".
func parseChessUser(s string) (string, error) {
	user := chessUserOf(s)
	if user != "" && !reChessUser.MatchString(user) {
		return "", errors.New(T("Tên Chess.com chỉ gồm chữ, số, gạch ngang và gạch dưới"))
	}
	return user, nil
}

func (c *chessStore) open(user string) {
	dir := filepath.Join(c.dir, strings.ToLower(user))
	if c.loaded == dir {
		return
	}
	c.loaded, c.games, c.idx, c.an = dir, nil, map[string]int{}, map[string]*ChessAnalysis{}
	c.info = chessInfo{Done: map[string]int{}}
	if b, err := os.ReadFile(filepath.Join(dir, "info.json")); err == nil {
		_ = json.Unmarshal(b, &c.info)
	}
	if c.info.Done == nil {
		c.info.Done = map[string]int{}
	}
	eachLine(filepath.Join(dir, "analysis.jsonl"), func(b []byte) {
		var a ChessAnalysis
		if json.Unmarshal(b, &a) == nil && a.V == analysisVersion {
			c.an[a.ID] = &a
		}
	})
	eachLine(filepath.Join(dir, "games.jsonl"), func(b []byte) {
		var g ChessGame
		if json.Unmarshal(b, &g) == nil && g.ID != "" {
			c.put(g)
		}
	})
	sort.SliceStable(c.games, func(i, j int) bool { return c.games[i].T > c.games[j].T })
	for i := range c.games {
		c.idx[c.games[i].ID] = i
	}
}

func eachLine(file string, fn func([]byte)) {
	b, err := os.ReadFile(file)
	if err != nil {
		return
	}
	for _, ln := range bytes.Split(b, []byte("\n")) {
		if len(ln) > 1 {
			fn(ln)
		}
	}
}

func appendLine(file string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(file, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(append(b, '\n'))
	if e := f.Close(); err == nil {
		err = e
	}
	return err
}

func (c *chessStore) put(g ChessGame) bool {
	if a := c.an[g.ID]; a != nil {
		g.A = a.sum(g.Black)
	}
	if i, ok := c.idx[g.ID]; ok {
		c.games[i] = g
		return false
	}
	c.idx[g.ID] = len(c.games)
	c.games = append(c.games, g)
	return true
}

// ---------- PubAPI ----------

type pubGame struct {
	URL   string  `json:"url"`
	PGN   string  `json:"pgn"`
	TC    string  `json:"time_control"`
	End   int64   `json:"end_time"`
	Rated bool    `json:"rated"`
	Class string  `json:"time_class"`
	Rules string  `json:"rules"`
	Setup string  `json:"initial_setup"`
	White pubSide `json:"white"`
	Black pubSide `json:"black"`
	Acc   struct {
		White float64 `json:"white"`
		Black float64 `json:"black"`
	} `json:"accuracies"`
	ECO string `json:"eco"`
}

type pubSide struct {
	Rating int    `json:"rating"`
	Result string `json:"result"`
	User   string `json:"username"`
}

var (
	reTag     = regexp.MustCompile(`(?m)^\[(\w+) "([^"]*)"\]`)
	reComment = regexp.MustCompile(`\{[^}]*\}`)
	reClk     = regexp.MustCompile(`%clk (\d+):(\d+):(\d+(?:\.\d+)?)`)
)

// openingName turns ".../openings/Italian-Game-Two-Knights-Defense-4.Ng5-d5" into "Italian Game Two Knights Defense".
func openingName(u string) string {
	i := strings.Index(u, "/openings/")
	if i < 0 {
		return ""
	}
	s, err := url.PathUnescape(u[i+len("/openings/"):])
	if err != nil {
		return ""
	}
	var out []string
	for _, w := range strings.Split(s, "-") {
		if w == "" || w[0] >= '0' && w[0] <= '9' || w == "..." || strings.HasPrefix(w, "with") {
			break
		}
		out = append(out, w)
	}
	return strings.Join(out, " ")
}

func gameFromPub(p *pubGame, user string) (ChessGame, bool) {
	me, op := p.White, p.Black
	g := ChessGame{URL: p.URL, T: p.End, Class: p.Class, TC: p.TC, Rated: p.Rated, Left: -1}
	if strings.EqualFold(p.Black.User, user) {
		me, op, g.Black = p.Black, p.White, true
		g.Acc = [2]float64{p.Acc.Black, p.Acc.White}
	} else if !strings.EqualFold(p.White.User, user) {
		return g, false
	} else {
		g.Acc = [2]float64{p.Acc.White, p.Acc.Black}
	}
	if i := strings.LastIndex(p.URL, "/"); i > 0 {
		kind := "l"
		if strings.Contains(p.URL, "/daily/") {
			kind = "d"
		}
		g.ID = kind + p.URL[i+1:]
	}
	if g.ID == "" {
		return g, false
	}
	if p.Rules != "chess" {
		g.Rules = p.Rules
	}
	g.Me, g.Opp, g.Name = me.Rating, op.Rating, op.User
	switch me.Result {
	case "win":
		g.Res, g.How = 1, op.Result
	case "agreed", "repetition", "stalemate", "insufficient", "50move", "timevsinsufficient":
		g.Res, g.How = 0.5, me.Result
	default:
		g.How = me.Result
	}
	tags := map[string]string{}
	for _, m := range reTag.FindAllStringSubmatch(p.PGN, -1) {
		tags[m[1]] = m[2]
	}
	g.ECO, g.Open = tags["ECO"], openingName(tags["ECOUrl"])
	if g.Open == "" {
		g.Open = openingName(p.ECO)
	}
	if t, err := time.Parse("2006.01.02 15:04:05", tags["UTCDate"]+" "+tags["UTCTime"]); err == nil {
		g.S = t.Unix()
	}
	if f := tags["FEN"]; f != "" && f != startFEN {
		g.FEN = f
	} else if p.Setup != "" && p.Setup != startFEN {
		g.FEN = p.Setup
	}
	body := p.PGN
	if i := strings.LastIndex(body, "\"]"); i >= 0 {
		body = body[i+2:]
	}
	for _, m := range reClk.FindAllStringSubmatch(body, -1) {
		h, _ := strconv.Atoi(m[1])
		mi, _ := strconv.Atoi(m[2])
		s, _ := strconv.ParseFloat(m[3], 64)
		g.Clk = append(g.Clk, int(math.Round((float64(h*3600+mi*60)+s)*10)))
	}
	var mv []string
	for _, w := range strings.Fields(reComment.ReplaceAllString(body, " ")) {
		if i := strings.LastIndex(w, "."); i >= 0 {
			w = w[i+1:]
		}
		if w == "" || w[0] == '$' || w == "1-0" || w == "0-1" || w == "1/2-1/2" || w == "*" || (w[0] >= '1' && w[0] <= '9') {
			continue
		}
		mv = append(mv, w)
	}
	g.Moves, g.N = strings.Join(mv, " "), len(mv)
	base, inc := 0, 0
	if a, b, ok := strings.Cut(p.TC, "+"); !strings.Contains(p.TC, "/") {
		base, _ = strconv.Atoi(a)
		if ok {
			inc, _ = strconv.Atoi(b)
		}
	}
	if base > 0 && len(g.Clk) == len(mv) {
		first := 0
		if g.Black {
			first = 1
		}
		prev, spent, n := base*10, 0, 0
		for i := first; i < len(g.Clk); i += 2 {
			spent += max(0, prev+inc*10-g.Clk[i])
			prev = g.Clk[i]
			n++
		}
		if n > 0 {
			g.Left = math.Round(float64(prev)/float64(base*10)*1000) / 1000
			g.Avg = math.Round(float64(spent)/float64(n)) / 10
		}
	}
	return g, true
}

func (c *chessStore) get(path string, out any) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	for try := 0; ; try++ {
		a, err := fetchURL(ctx, path, map[string]string{"Accept": "application/json"}, 64<<20)
		if err != nil {
			if try < 1 {
				time.Sleep(2 * time.Second)
				continue
			}
			return 0, errors.New(T("Không kết nối được tới Chess.com"))
		}
		if a.Code == 429 && try < 3 {
			time.Sleep(time.Duration(try+1) * 10 * time.Second)
			continue
		}
		if a.Code != 200 {
			return a.Code, fmt.Errorf(T("Chess.com trả lời lỗi %d"), a.Code)
		}
		return 200, json.Unmarshal(a.Body, out)
	}
}

// SetChess saves the member name and starts reading.
func (t *Tracker) SetChess(user string) error {
	user, err := parseChessUser(user)
	if err != nil {
		return err
	}
	t.dbmu.Lock()
	t.db.Config.ChessUser = user
	t.save()
	t.dbmu.Unlock()
	kick(t.chess.kick)
	return nil
}

func (t *Tracker) chessUser() string {
	t.dbmu.Lock()
	defer t.dbmu.Unlock()
	return t.db.Config.ChessUser
}

func (t *Tracker) chessSync(stop <-chan struct{}) {
	user, c := t.chessUser(), t.chess
	if user == "" {
		return
	}
	c.mu.Lock()
	c.open(user)
	dir := c.loaded
	c.mu.Unlock()
	if !t.online() {
		return
	}
	set := func(fn func(s *chessStatus)) { c.mu.Lock(); fn(&c.status); c.mu.Unlock() }
	set(func(s *chessStatus) { s.Running, s.Error, s.Done, s.Total = true, "", 0, 0 })
	err := func() error {
		low := strings.ToLower(user)
		var p struct {
			Avatar string `json:"avatar"`
			URL    string `json:"url"`
			Name   string `json:"name"`
			User   string `json:"username"`
			Joined int64  `json:"joined"`
			Seen   int64  `json:"last_online"`
		}
		if code, err := c.get(c.base+"/pub/player/"+low, &p); err != nil {
			if code == 404 {
				return fmt.Errorf(T("Không tìm thấy người chơi %s trên Chess.com"), user)
			}
			return err
		}
		name := p.User
		if i := strings.LastIndex(p.URL, "/"); i > 0 { // the address keeps upper and lower case
			name = p.URL[i+1:]
		}
		var st map[string]json.RawMessage
		if _, err := c.get(c.base+"/pub/player/"+low+"/stats", &st); err != nil {
			return err
		}
		info := chessInfo{Profile: chessProfile{Name: p.Name, User: name, Avatar: p.Avatar, Joined: p.Joined, Seen: p.Seen, URL: p.URL}}
		for _, cl := range []string{"rapid", "blitz", "bullet", "daily"} {
			var x struct {
				Last struct {
					Rating int   `json:"rating"`
					Date   int64 `json:"date"`
					RD     int   `json:"rd"`
				} `json:"last"`
				Best struct {
					Rating int   `json:"rating"`
					Date   int64 `json:"date"`
				} `json:"best"`
				Rec struct {
					W int `json:"win"`
					L int `json:"loss"`
					D int `json:"draw"`
				} `json:"record"`
			}
			if raw, ok := st["chess_"+cl]; ok && json.Unmarshal(raw, &x) == nil && x.Last.Rating > 0 {
				info.Ratings = append(info.Ratings, chessRating{cl, x.Last.Rating, x.Last.RD, x.Last.Date, x.Best.Rating, x.Best.Date, x.Rec.W, x.Rec.L, x.Rec.D})
			}
		}
		var tac struct {
			High struct {
				Rating int `json:"rating"`
			} `json:"highest"`
		}
		var rush struct {
			Best struct {
				Score int `json:"score"`
			} `json:"best"`
		}
		_ = json.Unmarshal(st["tactics"], &tac)
		_ = json.Unmarshal(st["puzzle_rush"], &rush)
		info.Puzzle, info.Rush = tac.High.Rating, rush.Best.Score
		var ar struct {
			Archives []string `json:"archives"`
		}
		if _, err := c.get(c.base+"/pub/player/"+low+"/games/archives", &ar); err != nil {
			return err
		}
		c.mu.Lock()
		info.Done = c.info.Done
		c.info = info
		c.mu.Unlock()
		var todo []string
		thisMonth := time.Now().UTC().Format("2006/01")
		for i := len(ar.Archives) - 1; i >= 0; i-- { // newest first
			if _, ok := info.Done[tailMonth(ar.Archives[i])]; !ok {
				todo = append(todo, ar.Archives[i])
			}
		}
		set(func(s *chessStatus) { s.Total = len(todo) })
		for _, u := range todo {
			select {
			case <-stop:
				return errors.New("stopped")
			default:
			}
			m := tailMonth(u)
			if m == "" {
				continue
			}
			var x struct {
				Games []pubGame `json:"games"`
			}
			if _, err := c.get(c.base+"/pub/player/"+low+"/games/"+m, &x); err != nil {
				return err
			}
			c.mu.Lock()
			for i := range x.Games {
				g, ok := gameFromPub(&x.Games[i], user)
				if !ok {
					continue
				}
				if _, have := c.idx[g.ID]; have {
					continue
				}
				if err := appendLine(filepath.Join(dir, "games.jsonl"), g); err != nil {
					c.mu.Unlock()
					return err
				}
				c.put(g)
			}
			sort.SliceStable(c.games, func(i, j int) bool { return c.games[i].T > c.games[j].T })
			for i := range c.games {
				c.idx[c.games[i].ID] = i
			}
			if m < thisMonth {
				c.info.Done[m] = len(x.Games)
			}
			c.status.Done++
			c.mu.Unlock()
			kick(c.wake)
		}
		c.mu.Lock()
		b, _ := json.Marshal(c.info)
		c.mu.Unlock()
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		return writeFileAtomic(filepath.Join(dir, "info.json"), b)
	}()
	defer t.push("chess", 0)
	set(func(s *chessStatus) {
		s.Running = false
		if err != nil {
			s.Error = err.Error()
			log.Printf("chess sync: %v", err)
		} else {
			s.At = time.Now().Unix()
		}
	})
	kick(c.wake)
}

// chessPeek asks whether this month's list of games changed since it was last read (Chess.com answers 304 when it
// did not) and tells whether it holds a new one.
func (t *Tracker) chessPeek() bool {
	user, c := t.chessUser(), t.chess
	if user == "" || !t.online() {
		return false
	}
	c.mu.Lock()
	c.open(user)
	tag := c.etag
	c.mu.Unlock()
	u := c.base + "/pub/player/" + strings.ToLower(user) + "/games/" + time.Now().UTC().Format("2006/01")
	hdr := map[string]string{"Accept": "application/json"}
	if tag[0] == u && tag[1] != "" {
		hdr["If-None-Match"] = tag[1]
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	a, err := fetchURL(ctx, u, hdr, 64<<20)
	if err != nil || a.Code != 200 && a.Code != 304 {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.status.At, c.status.Error = time.Now().Unix(), ""
	if a.Code == 304 {
		return false
	}
	c.etag = [2]string{u, a.Header.Get("ETag")}
	var x struct {
		Games []pubGame `json:"games"`
	}
	if json.Unmarshal(a.Body, &x) != nil {
		return false
	}
	for i := range x.Games {
		if g, ok := gameFromPub(&x.Games[i], user); ok {
			if _, have := c.idx[g.ID]; !have {
				return true
			}
		}
	}
	return false
}

// chessAvatar: GET /api/chess/avatar, your picture on Chess.com, kept on this PC.
func (t *Tracker) chessAvatar(w http.ResponseWriter, r *http.Request) {
	user, c := t.chessUser(), t.chess
	if user == "" || t.isDemo(r) {
		http.NotFound(w, r)
		return
	}
	c.mu.Lock()
	c.open(user)
	u, dir := c.info.Profile.Avatar, c.loaded
	c.mu.Unlock()
	p := ""
	if strings.HasPrefix(u, "https://images.chesscomfiles.com/") || testNet && u != "" {
		p = t.keepFile(filepath.Join(dir, "avatar"), u, 8<<20)
	}
	if p == "" {
		w.Header().Set("Cache-Control", "max-age=60")
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "max-age=3600")
	http.ServeFile(w, r, p)
}

// tailMonth is "2026/12" from ".../games/2026/12".
func tailMonth(u string) string {
	p := strings.Split(strings.TrimRight(u, "/"), "/")
	if len(p) < 2 {
		return ""
	}
	m := p[len(p)-2] + "/" + p[len(p)-1]
	if _, err := time.Parse("2006/01", m); err != nil {
		return ""
	}
	return m
}

// ---------- what the page asks for ----------

type chessAnswer struct {
	User    string        `json:"user"`
	Online  bool          `json:"online"`
	Profile chessProfile  `json:"profile"`
	Ratings []chessRating `json:"ratings"`
	Puzzle  int           `json:"puzzle"`
	Rush    int           `json:"rush"`
	Status  chessStatus   `json:"status"`
	Games   []ChessGame   `json:"games"`
}

func (t *Tracker) chessAnswer() chessAnswer {
	user, c := t.chessUser(), t.chess
	on := t.online()
	c.mu.Lock()
	defer c.mu.Unlock()
	a := chessAnswer{User: user, Online: on, Status: c.status, Games: []ChessGame{}, Ratings: []chessRating{}}
	if user == "" {
		return a
	}
	c.open(user)
	a.Profile, a.Puzzle, a.Rush = c.info.Profile, c.info.Puzzle, c.info.Rush
	a.Ratings = append(a.Ratings, c.info.Ratings...)
	for _, g := range c.games {
		if g.A == nil && g.analysable() {
			a.Status.Left++
		}
		g.Moves, g.Clk, g.FEN = "", nil, ""
		a.Games = append(a.Games, g)
	}
	return a
}

type chessMove struct {
	SAN  string `json:"san"`
	UCI  string `json:"uci"`
	Clk  int    `json:"clk,omitempty"`
	Ev   int    `json:"ev"`             // centipawns after the move from White's side; mate in n is ±(100000-n)
	Best string `json:"best,omitempty"` // the engine's move here, SAN
	BUCI string `json:"buci,omitempty"`
	Cls  string `json:"cls,omitempty"`
}

// chessGame: GET /api/chess/game?id=
func (t *Tracker) chessGame(w http.ResponseWriter, r *http.Request) {
	c := t.chess
	c.mu.Lock()
	i, ok := c.idx[r.URL.Query().Get("id")]
	var g ChessGame
	var an *ChessAnalysis
	if ok {
		g, an = c.games[i], c.an[c.games[i].ID]
	}
	c.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	out := struct {
		ChessGame
		FENs []string    `json:"fens"`
		Mv   []chessMove `json:"moves"`
		Ev0  int         `json:"ev0"`
	}{ChessGame: g}
	fen := g.FEN
	if fen == "" {
		fen = startFEN
	}
	b, err := parseFEN(fen)
	if err == nil {
		out.FENs = append(out.FENs, b.fen())
		for k, s := range strings.Fields(g.Moves) {
			m, err := b.san(s)
			if err != nil {
				break
			}
			cm := chessMove{SAN: s, UCI: m.uci()}
			if k < len(g.Clk) {
				cm.Clk = g.Clk[k]
			}
			if an != nil && k+1 < len(an.Ev) {
				cm.Ev = an.Ev[k+1]
				cm.Cls = clsName[an.Cls[k]]
				if bm, ok := b.uciMove(an.Best[k]); ok {
					cm.Best, cm.BUCI = b.toSAN(bm), an.Best[k]
				}
			}
			out.Mv = append(out.Mv, cm)
			b = b.after(m)
			out.FENs = append(out.FENs, b.fen())
		}
	}
	if an != nil && len(an.Ev) > 0 {
		out.Ev0 = an.Ev[0]
	}
	out.Moves, out.Clk = "", nil
	writeJSON(w, r, out)
}

type chessPuzzle struct {
	Game   string   `json:"game"`
	Ply    int      `json:"ply"`
	T      int64    `json:"t"`
	FEN    string   `json:"fen"`
	Last   string   `json:"last"` // the opponent's move before it
	Best   string   `json:"best"`
	SAN    string   `json:"san"`
	Played string   `json:"played"`
	Opp    string   `json:"opp"`
	Loss   int      `json:"loss"` // winning chance given away, percent
	Black  bool     `json:"black"`
	Legal  []string `json:"legal"`
}

// chessPuzzles are positions from your own games where you missed something, newest first.
func (t *Tracker) chessPuzzles(limit int) []chessPuzzle {
	c := t.chess
	c.mu.Lock()
	defer c.mu.Unlock()
	out := []chessPuzzle{}
	for _, g := range c.games {
		an := c.an[g.ID]
		if an == nil || len(out) >= limit {
			continue
		}
		b, err := parseFEN(startFEN)
		if g.FEN != "" {
			b, err = parseFEN(g.FEN)
		}
		if err != nil {
			continue
		}
		last := ""
		for k, s := range strings.Fields(g.Moves) {
			m, err := b.san(s)
			if err != nil || k >= len(an.Cls) {
				break
			}
			cl := an.Cls[k]
			if b.black == g.Black && (cl == 'X' || cl == 'M') && an.Best[k] != m.uci() {
				before, after := winChance(an.Ev[k], g.Black), winChance(an.Ev[k+1], g.Black)
				// worth practising only where a good move really was there and the game was still open
				all := b.legal()
				if bm, ok := b.uciMove(an.Best[k]); ok && before >= 0.45 && len(all) > 3 {
					lg := make([]string, len(all))
					for i, x := range all {
						lg[i] = x.uci()
					}
					out = append(out, chessPuzzle{g.ID, k, g.T, b.fen(), last, an.Best[k], b.toSAN(bm), s, g.Name, int(math.Round((before - after) * 100)), g.Black, lg})
				}
			}
			last = m.uci()
			b = b.after(m)
		}
	}
	return out
}

type chessHit struct {
	Ply  int    `json:"p"` // the position right after the move
	SAN  string `json:"s"`
	UCI  string `json:"u"`
	Loss int    `json:"l,omitempty"` // chance of winning given away, in percent
}

type chessHits struct {
	ID   string     `json:"id"`
	FEN  string     `json:"fen"` // after the first of them
	Hits []chessHit `json:"m"`
}

// chessMoves lists the analysed games in which one side played a move of this class, newest first.
func (t *Tracker) chessMoves(cls byte, mine bool) []chessHits {
	c := t.chess
	c.mu.Lock()
	defer c.mu.Unlock()
	out := []chessHits{}
	for _, g := range c.games {
		an := c.an[g.ID]
		if an == nil || strings.IndexByte(an.Cls, cls) < 0 {
			continue
		}
		b, err := parseFEN(startFEN)
		if g.FEN != "" {
			b, err = parseFEN(g.FEN)
		}
		if err != nil {
			continue
		}
		h := chessHits{ID: g.ID}
		for k, s := range strings.Fields(g.Moves) {
			m, err := b.san(s)
			if err != nil || k >= len(an.Cls) {
				break
			}
			black := b.black
			b = b.after(m)
			if an.Cls[k] == cls && (black == g.Black) == mine {
				loss := (winChance(an.Ev[k], black) - winChance(an.Ev[k+1], black)) * 100
				h.Hits = append(h.Hits, chessHit{k + 1, s, m.uci(), max(0, int(math.Round(loss)))})
				if h.FEN == "" {
					h.FEN = b.fen()
				}
			}
		}
		if len(h.Hits) > 0 {
			out = append(out, h)
		}
	}
	return out
}
