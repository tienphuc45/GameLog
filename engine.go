package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Game analysis with Stockfish (GPL, from its official GitHub releases), as a separate program at idle priority.
// It is downloaded only when you press the button, and it stops working while a game is running.

const analysisVersion = 1 // raise when the judgement changes: old results are then made again

type ChessAnalysis struct {
	ID   string     `json:"id"`
	V    int        `json:"v"`
	Ev   []int      `json:"ev"`           // before the first move and after each one, White's side, centipawns; mate in n = ±(100000-n)
	Best []string   `json:"best"`         // the engine's move in each position, UCI
	Cls  string     `json:"cls"`          // a letter per half-move, see clsName
	Acc  [2]float64 `json:"acc"`          // White, Black
	Loss [2]float64 `json:"loss"`         // average centipawn loss
	Tr   bool       `json:"tr,omitempty"` // tricky moves were looked for (since 2.0)
}

// ChessSum is what the game list shows, turned to your side: index 0 is you.
type ChessSum struct {
	Acc   [2]float64 `json:"acc"`
	Loss  [2]int     `json:"loss"`
	N     [2][11]int `json:"n"`     // moves per class, order of clsOrder
	Phase [3]float64 `json:"phase"` // your accuracy in the opening, middlegame, endgame; -1 when not reached
	Late  int        `json:"late"`  // your blunders
	Peak  int        `json:"peak"`  // your best winning chance in the game, percent
	Low   int        `json:"low"`   // your worst
	End   int        `json:"end"`   // at the end
	Swing int        `json:"swing"` // biggest winning chance you gave away with one move, percent
}

const clsOrder = "BGbegiMmXfT"

var clsName = map[byte]string{'B': "brilliant", 'G': "great", 'b': "best", 'e': "excellent", 'g': "good", 'i': "inaccuracy", 'M': "miss", 'm': "mistake", 'X': "blunder", 'f': "forced", 'T': "tricky"}

// winChance is the chance to win (0…1, a draw counts half) for a side, from the engine's score; the curve is the
// one Lichess fitted to real games.
func winChance(cp int, black bool) float64 {
	if black {
		cp = -cp
	}
	if cp > 90000 {
		return 1
	}
	if cp < -90000 {
		return 0
	}
	c := math.Max(-1000, math.Min(1000, float64(cp)))
	return 1 / (1 + math.Exp(-0.00368208*c))
}

func moveAccuracy(before, after float64) float64 {
	d := math.Max(0, before-after) * 100
	return math.Max(0, math.Min(100, 103.1668*math.Exp(-0.04354*d)-3.1669))
}

func meanAcc(xs []float64) float64 {
	if len(xs) == 0 {
		return -1
	}
	sum, inv := 0.0, 0.0
	for _, x := range xs {
		sum += x
		inv += 1 / math.Max(x, 5)
	}
	n := float64(len(xs))
	return math.Round((sum/n+n/inv)/2*10) / 10
}

func (a *ChessAnalysis) sum(black bool) *ChessSum {
	s := &ChessSum{Low: 100}
	me, op := 0, 1
	if black {
		me, op = 1, 0
	}
	s.Acc = [2]float64{a.Acc[me], a.Acc[op]}
	s.Loss = [2]int{int(math.Round(a.Loss[me])), int(math.Round(a.Loss[op]))}
	var ph [3][]float64
	n := len(a.Cls)
	for k := 0; k < n && k+1 < len(a.Ev); k++ {
		who := 1
		if (k%2 == 1) == black {
			who = 0
		}
		if i := strings.IndexByte(clsOrder, a.Cls[k]); i >= 0 {
			s.N[who][i]++
		}
		if who == 0 {
			b, e := winChance(a.Ev[k], black), winChance(a.Ev[k+1], black)
			s.Peak, s.Low = max(s.Peak, int(math.Round(e*100))), min(s.Low, int(math.Round(e*100)))
			s.End = int(math.Round(e * 100))
			s.Swing = max(s.Swing, int(math.Round((b-e)*100)))
			p := 1
			if k < 20 {
				p = 0
			} else if k >= 60 {
				p = 2
			}
			ph[p] = append(ph[p], moveAccuracy(b, e))
		}
	}
	for i := range ph {
		s.Phase[i] = meanAcc(ph[i])
	}
	s.Late = s.N[0][strings.IndexByte(clsOrder, 'X')]
	return s
}

func (g *ChessGame) analysable() bool { return g.Rules == "" && g.N >= 6 && g.N <= 600 }

// ---------- UCI ----------

type engine struct {
	cmd *exec.Cmd
	in  io.WriteCloser
	out *bufio.Reader
	nm  string
}

type evalLine struct {
	cp int // side to move
	pv string
}

func startEngine(path string) (*engine, error) {
	c := engineCmd(path)
	in, err := c.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := c.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := c.Start(); err != nil {
		return nil, err
	}
	e := &engine{cmd: c, in: in, out: bufio.NewReaderSize(out, 1<<16)}
	th := max(1, min(4, runtime.NumCPU()/4))
	if err := e.say("uci"); err == nil {
		err = e.until("uciok", 20*time.Second, func(l string) {
			if s, ok := strings.CutPrefix(l, "id name "); ok {
				e.nm = s
			}
		})
	}
	if err != nil {
		e.close()
		return nil, err
	}
	_ = e.say(fmt.Sprintf("setoption name Threads value %d", th))
	_ = e.say("setoption name Hash value 64")
	_ = e.say("setoption name MultiPV value 2")
	_ = e.say("isready")
	if err := e.until("readyok", 60*time.Second, nil); err != nil {
		e.close()
		return nil, err
	}
	return e, nil
}

func (e *engine) say(s string) error { _, err := io.WriteString(e.in, s+"\n"); return err }

func (e *engine) until(word string, limit time.Duration, fn func(string)) error {
	done := time.AfterFunc(limit, func() { _ = e.cmd.Process.Kill() })
	defer done.Stop()
	for {
		l, err := e.out.ReadString('\n')
		if err != nil {
			return errors.New("the engine stopped answering")
		}
		l = strings.TrimSpace(l)
		if fn != nil {
			fn(l)
		}
		if l == word || strings.HasPrefix(l, word+" ") {
			return nil
		}
	}
}

func (e *engine) close() {
	_ = e.say("quit")
	_ = e.in.Close()
	t := time.AfterFunc(2*time.Second, func() { _ = e.cmd.Process.Kill() })
	_ = e.cmd.Wait()
	t.Stop()
}

// eval gives the two best lines of a position.
func (e *engine) eval(pos string, ms int) ([2]evalLine, error) {
	var ls [2]evalLine
	if err := e.say(pos); err != nil {
		return ls, err
	}
	if err := e.say(fmt.Sprintf("go movetime %d", ms)); err != nil {
		return ls, err
	}
	err := e.until("bestmove", 60*time.Second, func(l string) {
		if !strings.HasPrefix(l, "info ") || !strings.Contains(l, " pv ") || strings.Contains(l, "bound") {
			return
		}
		f := strings.Fields(l)
		n, x := 0, evalLine{}
		for i := 0; i+1 < len(f); i++ {
			switch f[i] {
			case "multipv":
				n, _ = strconv.Atoi(f[i+1])
				n--
			case "cp":
				x.cp, _ = strconv.Atoi(f[i+1])
			case "mate":
				m, _ := strconv.Atoi(f[i+1])
				if m > 0 {
					x.cp = 100000 - m
				} else {
					x.cp = -100000 - m
				}
			case "pv":
				x.pv = f[i+1]
				i = len(f)
			}
		}
		if n >= 0 && n < 2 {
			ls[n] = x
		}
	})
	return ls, err
}

func analyseGame(e *engine, g *ChessGame, ms int, stop func() bool) (*ChessAnalysis, error) {
	fen := g.FEN
	if fen == "" {
		fen = startFEN
	}
	b, err := parseFEN(fen)
	if err != nil {
		return nil, err
	}
	var boards []*board
	var moves []move
	boards = append(boards, b)
	for _, s := range strings.Fields(g.Moves) {
		m, err := b.san(s)
		if err != nil {
			return nil, err
		}
		b = b.after(m)
		moves = append(moves, m)
		boards = append(boards, b)
	}
	if err := e.say("ucinewgame"); err != nil {
		return nil, err
	}
	lines := make([][2]evalLine, len(boards))
	pos := "position fen " + fen + " moves"
	for i, b := range boards {
		if stop() {
			return nil, errPaused
		}
		if i > 0 {
			pos += " " + moves[i-1].uci()
		}
		if len(b.legal()) == 0 { // mate or stalemate: nothing to ask
			if b.inCheck(b.black) {
				lines[i][0].cp = -100000
			}
			continue
		}
		p := pos
		if i == 0 {
			p = "position fen " + fen
		}
		if lines[i], err = e.eval(p, ms); err != nil {
			return nil, err
		}
	}
	return judge(g.ID, boards, moves, lines), nil
}

var errPaused = errors.New("paused")

// judge turns the engine's scores into Chess.com-like verdicts. The limits are the published expected-points table
// (0.02 / 0.05 / 0.10 / 0.20); brilliant, great and miss follow its description, so they are close, not identical.
func judge(id string, boards []*board, moves []move, lines [][2]evalLine) *ChessAnalysis {
	a := &ChessAnalysis{ID: id, V: analysisVersion, Tr: true}
	white := func(i, n int) int {
		if boards[i].black {
			return -lines[i][n].cp
		}
		return lines[i][n].cp
	}
	for i := range boards {
		a.Ev = append(a.Ev, white(i, 0))
	}
	var acc [2][]float64
	var loss [2][]float64
	prevLoss := 0.0
	for k, m := range moves {
		b, n := boards[k], boards[k+1]
		side := 0
		if b.black {
			side = 1
		}
		best := lines[k][0].pv
		before, after := winChance(a.Ev[k], b.black), winChance(a.Ev[k+1], b.black)
		isBest := best == m.uci()
		if isBest && after < before {
			after = before // the same move seen one step deeper is not a mistake
		}
		d := math.Max(0, before-after)
		second := -1.0 // your chance with the runner-up
		if lines[k][1].pv != "" {
			second = winChance(white(k, 1), b.black)
		}
		legal := len(b.legal())
		cls := byte('X')
		switch {
		case legal == 1:
			cls = 'f'
		case isBest || d == 0:
			cls = 'b'
		case d <= 0.02:
			cls = 'e'
		case d <= 0.05:
			cls = 'g'
		case d <= 0.10:
			cls = 'i'
		case d <= 0.20:
			cls = 'm'
		}
		if legal > 1 && d <= 0.02 {
			took := 0
			if p := b.sq[m.to]; p != 0 {
				took = pieceValue[upper(p)]
			}
			if m.promo != 0 {
				took += pieceValue[m.promo] - 1
			}
			recapture := k > 0 && moves[k-1].to == m.to && took > 0
			// a real sacrifice: the opponent can now win at least two pawns' worth more than you just took, and the
			// piece was not simply lost already
			hung := b.passed().offered()
			if give := n.offered() - took; give >= 2 && n.offered() > hung && after >= 0.45 && (second < 0 || second < 0.95) && !b.inCheck(b.black) {
				cls = 'B'
			} else if isBest && second >= 0 && before-second >= 0.15 && after >= 0.40 && !recapture && !(b.inCheck(b.black) && legal < 4) && (second < 0.9) && prevLoss >= 0.08 {
				cls = 'G' // the only move that punishes the opponent's mistake
			} else if isBest && second >= 0 && before-second >= 0.25 && after >= 0.40 && after <= 0.75 && !recapture && legal > 5 {
				cls = 'G' // the only move that holds the game
			}
		}
		if (cls == 'm' || cls == 'X') && prevLoss >= 0.10 && after >= 0.40 {
			cls = 'M' // the opponent's mistake went unpunished
		}
		if (cls == 'g' || cls == 'i') && trickyShape(b, n, m, prevMove(moves, k)) && trickyReply(n, m, lines[k+1]) {
			cls = 'T'
		}
		a.Best = append(a.Best, best)
		a.Cls += string(cls)
		acc[side] = append(acc[side], moveAccuracy(before, after))
		cl := func(v int) float64 { return math.Max(-1000, math.Min(1000, float64(v))) }
		l := cl(a.Ev[k]) - cl(a.Ev[k+1])
		if b.black {
			l = -l
		}
		if isBest {
			l = 0
		}
		loss[side] = append(loss[side], math.Max(0, l))
		prevLoss = d
	}
	for s := 0; s < 2; s++ {
		a.Acc[s] = math.Max(0, meanAcc(acc[s]))
		if len(loss[s]) > 0 {
			t := 0.0
			for _, v := range loss[s] {
				t += v
			}
			a.Loss[s] = math.Round(t / float64(len(loss[s])))
		}
	}
	return a
}

func prevMove(moves []move, k int) *move {
	if k == 0 {
		return nil
	}
	return &moves[k-1]
}

// Tricky moves: a verdict Chess.com added in December 2026 for a move that is not the best (good or an inaccuracy)
// but hard to answer, by a sacrifice or a threat; its exact limits are not published. Here such a move must
//  1. give up material, make a new threat of two pawns or more, or check,
//  2. be neither a retreat nor a simple recapture,
//  3. leave the opponent one good answer: the next best costs at least 0.15 of the winning chance,
//     and that answer is not just taking the piece that moved.

// trickyShape checks 1 and 2: b is the position before the move, n the one after it.
func trickyShape(b, n *board, m move, prev *move) bool {
	took := 0
	if p := b.sq[m.to]; p != 0 {
		took = pieceValue[upper(p)]
	}
	if took > 0 && prev != nil && prev.to == m.to {
		return false // a recapture
	}
	check := n.inCheck(n.black)
	fwd := m.to/8 - m.from/8
	if b.black {
		fwd = -fwd
	}
	if fwd < 0 && took == 0 && !check {
		return false // a retreat
	}
	if give := n.offered() - took; give >= 2 && n.offered() > b.passed().offered() {
		return true
	}
	if check {
		return took == 0
	}
	return n.passed().offered()-b.offered() >= 2
}

// trickyReply checks 3 with the engine's two best answers.
func trickyReply(n *board, m move, l [2]evalLine) bool {
	if len(n.legal()) < 5 || l[0].pv == "" || l[1].pv == "" {
		return false
	}
	if r, ok := n.uciMove(l[0].pv); !ok || r.to == m.to {
		return false
	}
	one, two := winChance(l[0].cp, false), winChance(l[1].cp, false)
	return one-two >= 0.15 && one >= 0.3 && one <= 0.8
}

// addTricky looks for tricky moves in an analysis made before GameLog knew them; only the few positions that can
// matter are asked again.
func addTricky(e *engine, g *ChessGame, a *ChessAnalysis, ms int, stop func() bool) (*ChessAnalysis, error) {
	fen := g.FEN
	if fen == "" {
		fen = startFEN
	}
	b, err := parseFEN(fen)
	if err != nil {
		return nil, err
	}
	out := *a
	cls := []byte(a.Cls)
	var prev *move
	for k, s := range strings.Fields(g.Moves) {
		if stop() {
			return nil, errPaused
		}
		m, err := b.san(s)
		if err != nil || k >= len(cls) {
			break
		}
		n := b.after(m)
		if (cls[k] == 'g' || cls[k] == 'i') && trickyShape(b, n, m, prev) {
			l, err := e.eval("position fen "+n.fen(), ms)
			if err != nil {
				return nil, err
			}
			if trickyReply(n, m, l) {
				cls[k] = 'T'
			}
		}
		b, prev = n, &m
	}
	out.Cls, out.Tr = string(cls), true
	return &out, nil
}

// passed is the same position with the other side to move.
func (b *board) passed() *board {
	n := *b
	n.black, n.ep = !b.black, -1
	return &n
}

// ---------- the background work ----------

func (c *chessStore) enginePath() string {
	n := "stockfish"
	if runtime.GOOS == "windows" {
		n += ".exe"
	}
	return filepath.Join(c.dir, "engine", n)
}

func (t *Tracker) busyPlaying() bool {
	t.lol.mu.Lock()
	league := t.lol.playing
	t.lol.mu.Unlock()
	t.dbmu.Lock()
	defer t.dbmu.Unlock()
	return league || len(t.procOpen) > 0
}

const chessMS = 100 // thinking time per position

func (t *Tracker) chessAnalyseLoop(stop <-chan struct{}) {
	c := t.chess
	var e *engine
	drop := func() {
		if e != nil {
			e.close()
			e = nil
		}
	}
	defer drop()
	bad := map[string]bool{}
	for {
		stopped := func() bool {
			select {
			case <-stop:
				return true
			default:
				return false
			}
		}
		wait := time.Minute
		func() {
			if !fileExists(c.enginePath()) || fileExists(c.offFile()) {
				drop()
				c.mu.Lock()
				c.status.Off, c.status.Now = fileExists(c.offFile()), ""
				if !fileExists(c.enginePath()) && c.status.Engine != "get" {
					c.status.Engine = ""
				}
				c.mu.Unlock()
				return
			}
			busy := t.busyPlaying()
			c.mu.Lock()
			c.status.Engine, c.status.Off, c.status.Paused = "ready", false, busy
			var g *ChessGame
			var old *ChessAnalysis
			dir := c.loaded
			for i := range c.games { // first the few questions left open by an older version: tricky moves
				if x := &c.games[i]; c.an[x.ID] != nil && !c.an[x.ID].Tr && !bad[x.ID] {
					cp := *x
					g, old = &cp, c.an[x.ID]
					break
				}
			}
			for i := range c.games {
				if x := &c.games[i]; g == nil && x.A == nil && x.analysable() && !bad[x.ID] {
					cp := *x
					g = &cp
					break
				}
			}
			if g != nil && !busy {
				c.status.Now = g.ID
			} else {
				c.status.Now = ""
			}
			c.mu.Unlock()
			if g == nil || busy {
				drop()
				if busy {
					wait = 20 * time.Second
				}
				return
			}
			if e == nil {
				var err error
				if e, err = startEngine(c.enginePath()); err != nil {
					log.Printf("chess engine: %v", err)
					c.mu.Lock()
					c.status.EngErr = T("Không chạy được Stockfish trên máy này")
					c.mu.Unlock()
					wait = 10 * time.Minute
					return
				}
				c.mu.Lock()
				c.status.EngErr, c.status.EngName = "", e.nm
				c.mu.Unlock()
			}
			last := time.Now()
			pause := false
			halt := func() bool {
				if time.Since(last) > 3*time.Second {
					last = time.Now()
					pause = t.busyPlaying() || fileExists(c.offFile())
				}
				return pause || stopped()
			}
			var a *ChessAnalysis
			var err error
			if old != nil {
				a, err = addTricky(e, g, old, chessMS, halt)
			} else {
				a, err = analyseGame(e, g, chessMS, halt)
			}
			if errors.Is(err, errPaused) {
				wait = time.Second
				return
			}
			if err != nil {
				log.Printf("chess analysis %s: %v", g.ID, err)
				bad[g.ID] = true
				drop()
				wait = time.Second
				return
			}
			if err := appendLine(filepath.Join(dir, "analysis.jsonl"), a); err != nil {
				log.Printf("chess analysis: %v", err)
				return
			}
			c.mu.Lock()
			if c.loaded == dir {
				c.an[a.ID] = a
				if i, ok := c.idx[a.ID]; ok {
					c.games[i].A = a.sum(c.games[i].Black)
				}
			}
			c.mu.Unlock()
			wait = 0
		}()
		if stopped() {
			return
		}
		if wait > 0 {
			select {
			case <-stop:
				return
			case <-c.wake:
			case <-time.After(wait):
			}
		}
	}
}

func (c *chessStore) offFile() string { return filepath.Join(c.dir, "analysis_off") }

// SetChessAnalysis switches the background analysis on or off.
func (t *Tracker) SetChessAnalysis(on bool) error {
	c := t.chess
	if on {
		_ = os.Remove(c.offFile())
	} else {
		_ = os.MkdirAll(c.dir, 0o755)
		if err := os.WriteFile(c.offFile(), nil, 0o644); err != nil {
			return err
		}
	}
	c.mu.Lock()
	c.status.Off = !on
	c.mu.Unlock()
	kick(c.wake)
	return nil
}

var stockfishAPI = "https://api.github.com/repos/official-stockfish/Stockfish/releases/latest"

var reSF = []*regexp.Regexp{ // since Stockfish 19 one program for every processor; before, the fast build and then the plain one
	regexp.MustCompile(`^stockfish-windows-x86-64-universal\.zip$`),
	regexp.MustCompile(`^stockfish-windows-x86-64-avx2\.zip$`),
	regexp.MustCompile(`^stockfish-windows-x86-64\.zip$`),
	regexp.MustCompile(`^stockfish-windows-x86-64.*\.zip$`),
}

// GetEngine downloads Stockfish from its official releases and tries it out.
func (t *Tracker) GetEngine() error {
	c := t.chess
	if !t.online() {
		return errors.New(T("Hãy bật dùng internet trong Cài đặt trước"))
	}
	c.mu.Lock()
	if c.status.Engine == "get" {
		c.mu.Unlock()
		return nil
	}
	c.status.Engine, c.status.EngErr = "get", ""
	c.mu.Unlock()
	go func() {
		err := c.fetchEngine()
		c.mu.Lock()
		if err != nil {
			log.Printf("stockfish: %v", err)
			c.status.Engine, c.status.EngErr = "", T("Chưa tải được Stockfish, hãy thử lại sau")
		} else {
			c.status.Engine = "ready"
		}
		c.mu.Unlock()
		kick(c.wake)
	}()
	return nil
}

func (c *chessStore) fetchEngine() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	a, err := fetchURL(ctx, stockfishAPI, map[string]string{"Accept": "application/vnd.github+json"}, 4<<20)
	if err != nil {
		return err
	}
	var rel struct {
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if a.Code != 200 || json.Unmarshal(a.Body, &rel) != nil {
		return fmt.Errorf("github answered %d", a.Code)
	}
	last := errors.New("no Windows build in the latest release")
	tried := map[string]bool{}
	for _, re := range reSF {
		for _, as := range rel.Assets {
			if !re.MatchString(as.Name) || tried[as.Name] {
				continue
			}
			tried[as.Name] = true
			z, err := fetchURL(ctx, as.URL, nil, 400<<20)
			if err != nil {
				last = err
				continue
			}
			if z.Code != 200 {
				last = fmt.Errorf("%s: %d", as.Name, z.Code)
				continue
			}
			if last = c.installEngine(z.Body); last == nil {
				return nil
			}
		}
	}
	return last
}

func (c *chessStore) installEngine(b []byte) error {
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return err
	}
	dir := filepath.Dir(c.enginePath())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	var exes []*zip.File
	for _, f := range zr.File {
		n := strings.ToLower(filepath.Base(f.Name))
		if strings.HasSuffix(n, ".exe") && strings.HasPrefix(n, "stockfish") {
			exes = append(exes, f)
		}
		if strings.HasPrefix(n, "copying") { // the licence travels with the program
			_ = unzipTo(f, filepath.Join(dir, "Copying.txt"))
		}
	}
	sort.SliceStable(exes, func(i, j int) bool { return exes[i].UncompressedSize64 > exes[j].UncompressedSize64 })
	err = errors.New("no program in the archive")
	for _, f := range exes {
		tmp := filepath.Join(dir, "new_"+filepath.Base(c.enginePath()))
		if err = unzipTo(f, tmp); err != nil {
			return err
		}
		var e *engine
		if e, err = startEngine(tmp); err != nil { // does this build run on this processor?
			os.Remove(tmp)
			continue
		}
		c.mu.Lock()
		c.status.EngName = e.nm
		c.mu.Unlock()
		e.close()
		return os.Rename(tmp, c.enginePath())
	}
	return err
}

func unzipTo(f *zip.File, p string) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	w, err := os.OpenFile(p, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(w, r); err != nil {
		w.Close()
		return err
	}
	return w.Close()
}
