package main

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
)

// Openings for the board that plays one from the first move: names and moves from the lichess-org/chess-openings
// list (public domain, CC0), together with how you met them in your own games.

//go:embed openings.tsv.gz
var openingsGz []byte

type openingLine struct {
	ECO   string
	Name  string
	Moves []string
	key   string // family, letters only
	full  string // whole name, letters only
}

var openingsOnce sync.Once
var openingList []openingLine

func openings() []openingLine {
	openingsOnce.Do(func() {
		z, err := gzip.NewReader(bytes.NewReader(openingsGz))
		if err != nil {
			return
		}
		b, err := io.ReadAll(z)
		if err != nil {
			return
		}
		for _, ln := range strings.Split(string(b), "\n") {
			if f := strings.Split(ln, "\t"); len(f) == 3 {
				fam, _, _ := strings.Cut(f[1], ":")
				openingList = append(openingList, openingLine{f[0], f[1], strings.Fields(f[2]), nameKey(fam), nameKey(f[1])})
			}
		}
	})
	return openingList
}

// nameKey makes "Caro-Kann Defense", "Caro Kann Defence" and "Réti Opening", "Reti Opening" compare equal.
func nameKey(s string) string {
	s = strings.ToLower(s)
	s = strings.NewReplacer("é", "e", "ü", "u", "ö", "o", "ä", "a", "defence", "defense", "'s ", " ", "’s ", " ", "'", "", "’", "").Replace(s)
	var b strings.Builder
	for _, w := range strings.FieldsFunc(s, func(r rune) bool { return !(r >= 'a' && r <= 'z') }) {
		if len(w) > 4 && strings.HasSuffix(w, "s") { // Chess.com writes "Kings Pawn", the list "King's Pawn"
			w = strings.TrimSuffix(w, "s")
		}
		b.WriteString(w)
	}
	return b.String()
}

type openingMove struct {
	SAN string `json:"san"`
	UCI string `json:"uci"`
	FEN string `json:"fen"`
}

type openingVar struct {
	Name  string        `json:"name"`
	ECO   string        `json:"eco,omitempty"`
	Kind  string        `json:"kind"`        // base, main, you, var
	N     int           `json:"n,omitempty"` // your games that went this way
	Score float64       `json:"score"`       // your share of the points there
	Mv    []openingMove `json:"mv"`
}

func bare(s string) string { return strings.TrimRight(s, "+#!?") }

func playLine(sans []string) []openingMove {
	b, err := parseFEN(startFEN)
	if err != nil {
		return nil
	}
	var out []openingMove
	for _, s := range sans {
		m, err := b.san(s)
		if err != nil {
			break
		}
		b = b.after(m)
		out = append(out, openingMove{s, m.uci(), b.fen()})
	}
	return out
}

func startsWith(long, short []string) bool {
	if len(long) < len(short) {
		return false
	}
	for i := range short {
		if bare(long[i]) != bare(short[i]) {
			return false
		}
	}
	return true
}

// commonest follows the move most lines take, from start on, while at least least of them agree.
func commonest(lines [][]string, start []string, most, least int) []string {
	cur := append([]string{}, start...)
	for len(cur) < most {
		n, name := map[string]int{}, map[string]string{}
		for _, l := range lines {
			if len(l) > len(cur) && startsWith(l, cur) {
				k := bare(l[len(cur)])
				n[k]++
				name[k] = l[len(cur)]
			}
		}
		best := ""
		for k, v := range n {
			if best == "" || v > n[best] || v == n[best] && k < best {
				best = k
			}
		}
		if best == "" || n[best] < least {
			break
		}
		cur = append(cur, name[best])
	}
	return cur
}

type myLine struct {
	name string
	mv   []string
	res  float64
}

func openingAnswer(name string, mine []myLine) []openingVar {
	key := nameKey(name)
	if key == "" {
		return nil
	}
	var fam []openingLine
	for _, o := range openings() {
		if o.key == key || strings.HasPrefix(o.full, key) {
			fam = append(fam, o)
		}
	}
	if len(fam) == 0 { // "Sicilian Defense Open" and the like: the longest family that begins the name
		best := ""
		for _, o := range openings() {
			if strings.HasPrefix(key, o.key) && len(o.key) > len(best) {
				best = o.key
			}
		}
		for _, o := range openings() {
			if best != "" && o.key == best {
				fam = append(fam, o)
			}
		}
	}
	count := func(sans []string) (int, float64) {
		n, p := 0, 0.0
		for _, m := range mine {
			if startsWith(m.mv, sans) {
				n, p = n+1, p+m.res
			}
		}
		if n == 0 {
			return 0, 0
		}
		return n, p / float64(n)
	}
	var out []openingVar
	add := func(kind, nm, eco string, sans []string) {
		mv := playLine(sans)
		if len(mv) == 0 {
			return
		}
		n, sc := count(sans)
		out = append(out, openingVar{Name: nm, ECO: eco, Kind: kind, N: n, Score: sc, Mv: mv})
	}
	var own [][]string // your games of this opening
	for _, m := range mine {
		if k := nameKey(m.name); strings.HasPrefix(k, key) {
			own = append(own, m.mv)
		}
	}
	var base []string
	if len(fam) > 0 {
		// the shortest line that carries the family's own name
		b := fam[0]
		for _, o := range fam {
			same, cur := o.full == key, b.full == key
			if same && !cur || same == cur && len(o.Moves) < len(b.Moves) {
				b = o
			}
		}
		base = b.Moves
		agree := 0
		for _, l := range own {
			if startsWith(l, base) {
				agree++
			}
		}
		title, eco := b.Name, b.ECO
		if len(own) >= 3 && agree*2 < len(own) { // Chess.com means another position by this name: go by your games
			if y := commonest(own, nil, 12, (len(own)*3+4)/5); len(y) > 0 {
				base, title, eco = y, name, ""
			}
		}
		var all [][]string
		for _, o := range fam {
			all = append(all, o.Moves)
		}
		main := commonest(all, base, 14, 2)
		add("base", title, eco, base)
		if len(main) > len(base) {
			add("main", "", "", main)
		}
	}
	if len(own) >= 2 {
		if y := commonest(own, nil, 14, max(2, len(own)/12)); len(y) > 1 {
			add("you", "", "", y)
		}
	} else if len(fam) == 0 && len(own) == 1 {
		add("you", "", "", own[0][:min(len(own[0]), 12)])
	}
	type cand struct {
		o openingLine
		n int
	}
	var cs []cand
	seen := map[string]bool{}
	for _, o := range fam {
		if len(o.Moves) <= len(base) || seen[o.full] || o.full == key {
			continue
		}
		seen[o.full] = true
		n, _ := count(o.Moves)
		cs = append(cs, cand{o, n})
	}
	sort.SliceStable(cs, func(i, j int) bool {
		if cs[i].n != cs[j].n {
			return cs[i].n > cs[j].n
		}
		return len(cs[i].o.Moves) < len(cs[j].o.Moves)
	})
	for _, c := range cs[:min(len(cs), 14)] {
		_, v, ok := strings.Cut(c.o.Name, ":")
		if !ok {
			v = c.o.Name
		}
		add("var", strings.TrimSpace(v), c.o.ECO, c.o.Moves)
	}
	return out
}

// chessOpening: GET /api/chess/opening?name=Vienna+Game&side=w|b
func (t *Tracker) chessOpening(w http.ResponseWriter, r *http.Request) {
	name, side := r.URL.Query().Get("name"), r.URL.Query().Get("side")
	if name == "" || len(name) > 120 {
		http.Error(w, "bad request", 400)
		return
	}
	c := t.chess
	var mine []myLine
	c.mu.Lock()
	for i := range c.games {
		g := &c.games[i]
		if g.Rules != "" || g.FEN != "" || side == "w" && g.Black || side == "b" && !g.Black {
			continue
		}
		f := strings.Fields(g.Moves)
		mine = append(mine, myLine{g.Open, f[:min(len(f), 30)], g.Res})
	}
	c.mu.Unlock()
	out := openingAnswer(name, mine)
	if out == nil {
		out = []openingVar{}
	}
	writeJSON(w, r, map[string]any{"name": name, "start": startFEN, "lines": out})
}
