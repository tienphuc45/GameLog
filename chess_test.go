package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func perft(b *board, d int) int {
	ms := b.legal()
	if d == 1 {
		return len(ms)
	}
	n := 0
	for _, m := range ms {
		n += perft(b.after(m), d-1)
	}
	return n
}

func TestLegalMovesMatchKnownCounts(t *testing.T) {
	for _, c := range []struct {
		fen  string
		d, n int
	}{
		{startFEN, 3, 8902},
		{"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1", 3, 97862},
		{"8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1", 4, 43238},
		{"r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1", 3, 9467},
		{"rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8", 3, 62379},
	} {
		b, err := parseFEN(c.fen)
		if err != nil {
			t.Fatal(err)
		}
		if b.fen() != c.fen {
			t.Fatalf("FEN round trip: %s", b.fen())
		}
		if n := perft(b, c.d); n != c.n {
			t.Fatalf("%s depth %d: %d, want %d", c.fen, c.d, n, c.n)
		}
	}
}

// Set CHESS_FIXTURE to a file of {"fen","san","uci","after"} lines made with python-chess for a wider check.
func TestSANAgainstFixture(t *testing.T) {
	f := os.Getenv("CHESS_FIXTURE")
	if f == "" {
		t.Skip()
	}
	n := 0
	eachLine(f, func(l []byte) {
		var x struct{ Fen, San, Uci, After string }
		if err := json.Unmarshal(l, &x); err != nil {
			t.Fatal(err)
		}
		b, err := parseFEN(x.Fen)
		if err != nil {
			t.Fatal(err)
		}
		m, err := b.san(x.San)
		if err != nil || m.uci() != x.Uci {
			t.Fatalf("%s %s: got %s %v", x.Fen, x.San, m.uci(), err)
		}
		if s := b.toSAN(m); s != x.San {
			t.Fatalf("%s: wrote %s, want %s", x.Fen, s, x.San)
		}
		af := strings.Fields(b.after(m).fen())
		wt := strings.Fields(x.After)
		if af[0] != wt[0] || af[1] != wt[1] || af[2] != wt[2] || af[4] != wt[4] || af[5] != wt[5] {
			t.Fatalf("%s %s: %v, want %v", x.Fen, x.San, af, wt)
		}
		n++
	})
	t.Logf("%d moves", n)
}

func TestSacrificeSeenByExchange(t *testing.T) {
	// a bishop taken by a pawn while only a pawn was won: the bishop is on offer
	b, _ := parseFEN("r1bqk2r/ppppnppp/2n5/8/1b2P3/5N2/PPP2PPP/RNBQKB1R w KQkq - 0 1")
	_ = b
	x, _ := parseFEN("6k1/5ppp/8/8/8/8/5PPP/3Q2K1 b - - 0 1")
	if x.offered() != 0 {
		t.Fatal("nothing hangs here")
	}
	y, _ := parseFEN("6k1/5ppB/8/8/8/8/5PPP/6K1 b - - 0 1")
	if y.offered() != 3 {
		t.Fatalf("the bishop on h7 can simply be taken: %d", y.offered())
	}
	z, _ := parseFEN("6k1/5ppB/8/8/8/7Q/5PPP/6K1 b - - 0 1")
	if z.offered() != 0 {
		t.Fatalf("a protected bishop cannot be taken by the king: %d", z.offered())
	}
}

func pgnFor(white, black, res, moves string) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "[Event \"Live Chess\"]\n[Site \"Chess.com\"]\n[White \"%s\"]\n[Black \"%s\"]\n[Result \"%s\"]\n[ECO \"C50\"]\n[ECOUrl \"https://www.chess.com/openings/Italian-Game-Giuoco-Pianissimo-4...Nf6\"]\n[UTCDate \"2026.12.01\"]\n[UTCTime \"18:00:00\"]\n[TimeControl \"180+2\"]\n\n", white, black, res)
	c := [2]int{180, 180}
	for i, m := range strings.Fields(moves) {
		c[i%2] -= 1
		n, dots := i/2+1, "."
		if i%2 == 1 {
			dots = "..."
		}
		fmt.Fprintf(&sb, "%d%s %s {[%%clk 0:%02d:%02d.5]} ", n, dots, m, c[i%2]/60, c[i%2]%60)
	}
	return sb.String() + res
}

const scholars = "e4 e5 Bc4 Nc6 Qh5 Nf6 Qxf7#"

func chessServer(t *testing.T) (*httptest.Server, *int) {
	calls := 0
	mux := http.NewServeMux()
	js := func(p string, v any) {
		mux.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) { calls++; _ = json.NewEncoder(w).Encode(v) })
	}
	js("/pub/player/somebody", map[string]any{"username": "somebody", "url": "https://www.chess.com/member/SomeBody", "joined": 1600000000, "last_online": 1790000000})
	js("/pub/player/somebody/stats", map[string]any{
		"chess_blitz": map[string]any{"last": map[string]any{"rating": 812, "date": 1790000000, "rd": 40}, "best": map[string]any{"rating": 900, "date": 1780000000}, "record": map[string]any{"win": 5, "loss": 3, "draw": 1}},
		"tactics":     map[string]any{"highest": map[string]any{"rating": 1500}}, "puzzle_rush": map[string]any{"best": map[string]any{"score": 21}}})
	js("/pub/player/somebody/games/archives", map[string]any{"archives": []string{"https://api.chess.com/pub/player/somebody/games/2026/11", "https://api.chess.com/pub/player/somebody/games/" + time.Now().UTC().Format("2006/01")}})
	js("/pub/player/somebody/games/2026/11", map[string]any{"games": []any{map[string]any{
		"url": "https://www.chess.com/game/live/111", "pgn": pgnFor("SomeBody", "Other", "1-0", scholars), "time_control": "180+2", "end_time": 1764612300, "rated": true, "time_class": "blitz", "rules": "chess",
		"white": map[string]any{"rating": 812, "result": "win", "username": "SomeBody"}, "black": map[string]any{"rating": 790, "result": "checkmated", "username": "Other"}}}})
	js("/pub/player/somebody/games/"+time.Now().UTC().Format("2006/01"), map[string]any{"games": []any{map[string]any{
		"url": "https://www.chess.com/game/live/222", "pgn": pgnFor("Other", "SomeBody", "1-0", scholars), "time_control": "180+2", "end_time": 1766000000, "rated": true, "time_class": "blitz", "rules": "chess",
		"white": map[string]any{"rating": 800, "result": "win", "username": "Other"}, "black": map[string]any{"rating": 805, "result": "checkmated", "username": "SomeBody"},
		"accuracies": map[string]any{"white": 95.1, "black": 40.2}}}})
	s := httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return s, &calls
}

func TestChessSyncReadsGamesOnce(t *testing.T) {
	testNet = true
	defer func() { testNet = false }()
	srv, calls := chessServer(t)
	dir := t.TempDir()
	tr := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	tr.chess.base = srv.URL
	if err := tr.SetChess("https://www.chess.com/member/SomeBody"); err != nil {
		t.Fatal(err)
	}
	tr.chessSync(nil)
	a := tr.chessAnswer()
	if a.Status.Error != "" || len(a.Games) != 2 || a.Status.Left != 2 {
		t.Fatalf("%+v", a)
	}
	g := a.Games[1] // older
	if g.ID != "l111" || g.Black || g.Res != 1 || g.How != "checkmated" || g.Open != "Italian Game Giuoco Pianissimo" || g.N != 7 || g.Me != 812 {
		t.Fatalf("%+v", g)
	}
	if g.Avg != 2.9 && g.Avg != 3 && g.Avg != 2.8 { // one second off the clock plus two of increment
		t.Fatalf("average time %v", g.Avg)
	}
	if b := a.Games[0]; !b.Black || b.Res != 0 || b.How != "checkmated" || b.Acc[0] != 40.2 {
		t.Fatalf("%+v", b)
	}
	n := *calls
	tr.chessSync(nil)
	if *calls-n != 4 { // player, stats, archives and this month; the month that is over is not read again
		t.Fatalf("%d calls on the second run", *calls-n)
	}
	// a new start reads the same from disk
	tr2 := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data2")))
	tr2.chess = newChessStore(filepath.Join(dir, "data", "chess"))
	tr2.db.Config.ChessUser = "SomeBody"
	if b := tr2.chessAnswer(); len(b.Games) != 2 || b.Puzzle != 1500 {
		t.Fatalf("%+v", b)
	}
}

func TestJudge(t *testing.T) {
	b, _ := parseFEN(startFEN)
	boards := []*board{b}
	var ms []move
	for _, s := range strings.Fields(scholars) {
		m, err := b.san(s)
		if err != nil {
			t.Fatal(err)
		}
		b = b.after(m)
		ms, boards = append(ms, m), append(boards, b)
	}
	// scores as an engine gives them: side to move
	cp := []int{30, -30, 30, -20, 20, 40, 99999, -100000}
	pv := []string{"e2e4", "e7e5", "g1f3", "g8f6", "g1f3", "g7g6", "h5f7", ""}
	ls := make([][2]evalLine, len(boards))
	for i := range ls {
		ls[i][0] = evalLine{cp[i], pv[i]}
		if i < 7 {
			ls[i][1] = evalLine{cp[i] - 30, "a2a3"}
		}
	}
	ls[6][1] = evalLine{50, "d2d3"}
	a := judge("x", boards, ms, ls)
	if a.Cls[5] != 'X' {
		t.Fatalf("3...Nf6 allows mate in one: %q", a.Cls)
	}
	if a.Cls[6] != 'G' && a.Cls[6] != 'b' {
		t.Fatalf("Qxf7# is the best move: %q", a.Cls)
	}
	if a.Ev[7] != 100000 {
		t.Fatalf("mate counts for White: %v", a.Ev)
	}
	s := a.sum(true)
	if s.N[0][8] != 1 || s.Late != 1 || s.Acc[0] >= s.Acc[1] {
		t.Fatalf("Black's side: %+v", s)
	}
}

// Set STOCKFISH to an engine to run a real analysis.
func TestRealEngine(t *testing.T) {
	p := os.Getenv("STOCKFISH")
	if p == "" {
		t.Skip()
	}
	e, err := startEngine(p)
	if err != nil {
		t.Fatal(err)
	}
	defer e.close()
	t.Log(e.nm)
	for _, mv := range []string{scholars,
		"e4 e5 Nf3 d6 d4 Bg4 dxe5 Bxf3 Qxf3 dxe5 Bc4 Nf6 Qb3 Qe7 Nc3 c6 Bg5 b5 Nxb5 cxb5 Bxb5+ Nbd7 O-O-O Rd8 Rxd7 Rxd7 Rd1 Qe6 Bxd7+ Nxd7 Qb8+ Nxb8 Rd8#"} { // Morphy, 1858
		g := &ChessGame{ID: "t", Moves: mv, N: len(strings.Fields(mv))}
		a, err := analyseGame(e, g, 100, func() bool { return false })
		if err != nil {
			t.Fatal(err)
		}
		t.Log(a.Cls, a.Acc, a.Loss, a.Ev)
		if a.Ev[len(a.Ev)-1] != 100000 {
			t.Fatal("White mates in both games")
		}
	}
}

func TestEngineDownload(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in engine is a shell script")
	}
	testNet = true
	old := stockfishAPI
	defer func() { testNet, stockfishAPI = false, old }()
	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	for name, body := range map[string]string{"stockfish/Copying.txt": "GPL", "stockfish/src/x.cpp": "",
		"stockfish/stockfish-windows-x86-64-broken.exe":    "#!/bin/sh\nexit 1\n" + strings.Repeat("#", 900),
		"stockfish/stockfish-windows-x86-64-universal.exe": "#!/bin/sh\nwhile read l; do case $l in uci) echo id name Fakefish; echo uciok;; isready) echo readyok;; quit) exit;; esac; done\n"} {
		w, _ := zw.Create(name)
		_, _ = w.Write([]byte(body))
	}
	zw.Close()
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest": // the files of the real release 19
			fmt.Fprintf(w, `{"assets":[{"name":"stockfish-windows-arm64-universal.zip","browser_download_url":"%s/arm"},{"name":"stockfish-windows-x86-64-universal.zip","browser_download_url":"%s/x64"}]}`, srv.URL, srv.URL)
		case "/x64":
			_, _ = w.Write(zb.Bytes())
		default:
			t.Errorf("asked for %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	stockfishAPI = srv.URL + "/latest"
	c := newChessStore(t.TempDir())
	if err := c.fetchEngine(); err != nil {
		t.Fatal(err)
	}
	if !fileExists(c.enginePath()) || c.status.EngName != "Fakefish" {
		t.Fatalf("%+v", c.status)
	}
}
