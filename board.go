package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// A small chess board: enough to replay a game written in SAN and to tell a real sacrifice from a trade.
// Squares are 0 (a1) to 63 (h8); pieces are 'PNBRQK' for White, 'pnbrqk' for Black, 0 for empty.

type board struct {
	sq    [64]byte
	black bool    // side to move
	cast  [4]bool // K Q k q
	ep    int     // target square or -1
	half  int
	full  int
}

type move struct {
	from, to int
	promo    byte // upper case, 0 when none
}

const startFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

func isBlack(p byte) bool { return p >= 'a' }
func upper(p byte) byte {
	if p >= 'a' {
		return p - 32
	}
	return p
}
func (b *board) mine(p byte) bool { return p != 0 && isBlack(p) == b.black }

func parseFEN(s string) (*board, error) {
	f := strings.Fields(s)
	if len(f) < 4 {
		return nil, errors.New("bad FEN")
	}
	b := &board{ep: -1, full: 1}
	rows := strings.Split(f[0], "/")
	if len(rows) != 8 {
		return nil, errors.New("bad FEN")
	}
	for i, r := range rows {
		x := 0
		for _, c := range []byte(r) {
			if c >= '1' && c <= '8' {
				x += int(c - '0')
				continue
			}
			if x > 7 || !strings.ContainsRune("PNBRQKpnbrqk", rune(c)) {
				return nil, errors.New("bad FEN")
			}
			b.sq[(7-i)*8+x] = c
			x++
		}
	}
	b.black = f[1] == "b"
	for i, c := range "KQkq" {
		b.cast[i] = strings.ContainsRune(f[2], c)
	}
	if len(f[3]) == 2 {
		b.ep = sqOf(f[3])
	}
	if len(f) > 5 {
		b.half, _ = strconv.Atoi(f[4])
		b.full, _ = strconv.Atoi(f[5])
	}
	return b, nil
}

func sqOf(s string) int {
	if len(s) < 2 || s[0] < 'a' || s[0] > 'h' || s[1] < '1' || s[1] > '8' {
		return -1
	}
	return int(s[1]-'1')*8 + int(s[0]-'a')
}

func sqName(i int) string { return string([]byte{'a' + byte(i%8), '1' + byte(i/8)}) }

func (m move) uci() string {
	s := sqName(m.from) + sqName(m.to)
	if m.promo != 0 {
		s += string(m.promo + 32)
	}
	return s
}

func (b *board) fen() string {
	var sb strings.Builder
	for r := 7; r >= 0; r-- {
		n := 0
		for f := 0; f < 8; f++ {
			p := b.sq[r*8+f]
			if p == 0 {
				n++
				continue
			}
			if n > 0 {
				sb.WriteByte('0' + byte(n))
				n = 0
			}
			sb.WriteByte(p)
		}
		if n > 0 {
			sb.WriteByte('0' + byte(n))
		}
		if r > 0 {
			sb.WriteByte('/')
		}
	}
	side, cs, ep := " w ", "", "-"
	if b.black {
		side = " b "
	}
	for i, c := range "KQkq" {
		if b.cast[i] {
			cs += string(c)
		}
	}
	if cs == "" {
		cs = "-"
	}
	if b.ep >= 0 {
		ep = sqName(b.ep)
	}
	return sb.String() + side + cs + " " + ep + fmt.Sprintf(" %d %d", b.half, b.full)
}

var (
	knightD = [][2]int{{1, 2}, {2, 1}, {2, -1}, {1, -2}, {-1, -2}, {-2, -1}, {-2, 1}, {-1, 2}}
	diagD   = [][2]int{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}}
	lineD   = [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	kingD   = append(append([][2]int{}, diagD...), lineD...)
)

func step(s int, d [2]int) int {
	f, r := s%8+d[0], s/8+d[1]
	if f < 0 || f > 7 || r < 0 || r > 7 {
		return -1
	}
	return r*8 + f
}

// attackers lists the squares of a side's pieces that attack s (pins are ignored).
func (b *board) attackers(s int, black bool) []int {
	var out []int
	is := func(q int, kinds string) bool {
		p := b.sq[q]
		return p != 0 && isBlack(p) == black && strings.IndexByte(kinds, upper(p)) >= 0
	}
	up := -1 // a white pawn attacks upwards, so it stands one rank below
	if black {
		up = 1
	}
	for _, x := range []int{-1, 1} {
		if q := step(s, [2]int{x, up}); q >= 0 && is(q, "P") {
			out = append(out, q)
		}
	}
	for _, d := range knightD {
		if q := step(s, d); q >= 0 && is(q, "N") {
			out = append(out, q)
		}
	}
	ray := func(ds [][2]int, kinds string) {
		for _, d := range ds {
			for q, n := step(s, d), 1; q >= 0; q, n = step(q, d), n+1 {
				if b.sq[q] != 0 {
					if is(q, kinds) || (n == 1 && is(q, "K")) {
						out = append(out, q)
					}
					break
				}
			}
		}
	}
	ray(diagD, "BQ")
	ray(lineD, "RQ")
	return out
}

func (b *board) kingSq(black bool) int {
	k := byte('K')
	if black {
		k = 'k'
	}
	for i, p := range b.sq {
		if p == k {
			return i
		}
	}
	return -1
}

func (b *board) inCheck(black bool) bool {
	k := b.kingSq(black)
	return k >= 0 && len(b.attackers(k, !black)) > 0
}

// after returns the position once m is played.
func (b *board) after(m move) *board {
	n := *b
	p := n.sq[m.from]
	cap := n.sq[m.to] != 0
	n.sq[m.from], n.sq[m.to] = 0, p
	n.ep = -1
	switch upper(p) {
	case 'P':
		if m.to == b.ep && b.ep >= 0 && m.from%8 != m.to%8 && !cap {
			n.sq[m.from/8*8+m.to%8] = 0
		}
		if d := m.to - m.from; d == 16 || d == -16 {
			n.ep = (m.from + m.to) / 2
		}
		if m.promo != 0 {
			q := m.promo
			if b.black {
				q += 32
			}
			n.sq[m.to] = q
		}
	case 'K':
		if m.to-m.from == 2 {
			n.sq[m.to-1], n.sq[m.to+1] = n.sq[m.to+1], 0
		} else if m.from-m.to == 2 {
			n.sq[m.to+1], n.sq[m.to-2] = n.sq[m.to-2], 0
		}
		if b.black {
			n.cast[2], n.cast[3] = false, false
		} else {
			n.cast[0], n.cast[1] = false, false
		}
	}
	for i, s := range [4]int{7, 0, 63, 56} {
		if m.from == s || m.to == s {
			n.cast[i] = false
		}
	}
	n.half++
	if cap || upper(p) == 'P' {
		n.half = 0
	}
	if b.black {
		n.full++
	}
	n.black = !b.black
	return &n
}

func (b *board) legal() []move {
	var out []move
	add := func(m move) {
		if !b.after(m).inCheck(b.black) {
			out = append(out, m)
		}
	}
	for s, p := range b.sq {
		if !b.mine(p) {
			continue
		}
		switch upper(p) {
		case 'P':
			dir, home, last := 1, 1, 7
			if b.black {
				dir, home, last = -1, 6, 0
			}
			put := func(to int) {
				if to/8 == last {
					for _, q := range []byte("QRBN") {
						add(move{s, to, q})
					}
				} else {
					add(move{from: s, to: to})
				}
			}
			if q := step(s, [2]int{0, dir}); q >= 0 && b.sq[q] == 0 {
				put(q)
				if s/8 == home {
					if q2 := step(q, [2]int{0, dir}); b.sq[q2] == 0 {
						add(move{from: s, to: q2})
					}
				}
			}
			for _, x := range []int{-1, 1} {
				if q := step(s, [2]int{x, dir}); q >= 0 && ((b.sq[q] != 0 && !b.mine(b.sq[q])) || q == b.ep) {
					put(q)
				}
			}
		case 'N', 'K':
			ds := knightD
			if upper(p) == 'K' {
				ds = kingD
			}
			for _, d := range ds {
				if q := step(s, d); q >= 0 && !b.mine(b.sq[q]) {
					add(move{from: s, to: q})
				}
			}
			if upper(p) == 'K' {
				c := 0
				if b.black {
					c = 2
				}
				free := func(sqs ...int) bool {
					for _, q := range sqs {
						if b.sq[q] != 0 {
							return false
						}
					}
					return true
				}
				safe := func(sqs ...int) bool {
					for _, q := range sqs {
						if len(b.attackers(q, !b.black)) > 0 {
							return false
						}
					}
					return true
				}
				if b.cast[c] && free(s+1, s+2) && safe(s, s+1, s+2) {
					add(move{from: s, to: s + 2})
				}
				if b.cast[c+1] && free(s-1, s-2, s-3) && safe(s, s-1, s-2) {
					add(move{from: s, to: s - 2})
				}
			}
		default:
			ds := kingD
			if upper(p) == 'B' {
				ds = diagD
			} else if upper(p) == 'R' {
				ds = lineD
			}
			for _, d := range ds {
				for q := step(s, d); q >= 0; q = step(q, d) {
					if b.mine(b.sq[q]) {
						break
					}
					add(move{from: s, to: q})
					if b.sq[q] != 0 {
						break
					}
				}
			}
		}
	}
	return out
}

// san finds the legal move a SAN string stands for.
func (b *board) san(s string) (move, error) {
	s = strings.TrimRight(s, "+#!?")
	ms := b.legal()
	if s == "O-O" || s == "O-O-O" || s == "0-0" || s == "0-0-0" {
		d := 2
		if len(s) > 3 {
			d = -2
		}
		for _, m := range ms {
			if upper(b.sq[m.from]) == 'K' && m.to-m.from == d {
				return m, nil
			}
		}
		return move{}, fmt.Errorf("illegal castling in %s", b.fen())
	}
	kind, promo := byte('P'), byte(0)
	if i := strings.IndexByte(s, '='); i > 0 && i+1 < len(s) {
		promo = s[i+1]
		s = s[:i]
	}
	if s != "" && strings.IndexByte("NBRQK", s[0]) >= 0 {
		kind = s[0]
		s = s[1:]
	}
	s = strings.ReplaceAll(s, "x", "")
	if len(s) < 2 {
		return move{}, errors.New("bad move")
	}
	to, hint := sqOf(s[len(s)-2:]), s[:len(s)-2]
	for _, m := range ms {
		if m.to != to || m.promo != promo || upper(b.sq[m.from]) != kind {
			continue
		}
		ok := true
		for _, h := range []byte(hint) {
			if h >= 'a' && h <= 'h' && m.from%8 != int(h-'a') || h >= '1' && h <= '8' && m.from/8 != int(h-'1') {
				ok = false
			}
		}
		if ok {
			return m, nil
		}
	}
	return move{}, fmt.Errorf("%s is not possible in %s", s, b.fen())
}

func (b *board) uciMove(s string) (move, bool) {
	for _, m := range b.legal() {
		if m.uci() == s {
			return m, true
		}
	}
	return move{}, false
}

// toSAN writes a legal move the way people read it.
func (b *board) toSAN(m move) string {
	p := upper(b.sq[m.from])
	n := b.after(m)
	s := ""
	switch {
	case p == 'K' && m.to-m.from == 2:
		s = "O-O"
	case p == 'K' && m.from-m.to == 2:
		s = "O-O-O"
	default:
		cap := b.sq[m.to] != 0 || (p == 'P' && m.from%8 != m.to%8)
		if p == 'P' {
			if cap {
				s = sqName(m.from)[:1]
			}
		} else {
			s = string(p)
			file, rank, twin := false, false, false
			for _, o := range b.legal() {
				if o.to == m.to && o.from != m.from && upper(b.sq[o.from]) == p {
					twin = true
					file = file || o.from%8 == m.from%8
					rank = rank || o.from/8 == m.from/8
				}
			}
			if twin {
				switch {
				case !file:
					s += sqName(m.from)[:1]
				case !rank:
					s += sqName(m.from)[1:]
				default:
					s += sqName(m.from)
				}
			}
		}
		if cap {
			s += "x"
		}
		s += sqName(m.to)
		if m.promo != 0 {
			s += "=" + string(m.promo)
		}
	}
	if n.inCheck(n.black) {
		if len(n.legal()) == 0 {
			return s + "#"
		}
		return s + "+"
	}
	return s
}

var pieceValue = map[byte]int{'P': 1, 'N': 3, 'B': 3, 'R': 5, 'Q': 9, 'K': 100}

// gain is what the side to move wins (in pawns) by capturing on s and trading there until it stops paying off.
func (b *board) gain(s int) int {
	victim := b.sq[s]
	if victim == 0 || b.mine(victim) {
		return 0
	}
	best := -1
	for _, a := range b.attackers(s, b.black) {
		if b.after(move{from: a, to: s}).inCheck(b.black) {
			continue // pinned, or the king would step into check
		}
		if best < 0 || pieceValue[upper(b.sq[a])] < pieceValue[upper(b.sq[best])] {
			best = a
		}
	}
	if best < 0 {
		return 0
	}
	if g := pieceValue[upper(victim)] - b.after(move{from: best, to: s}).gain(s); g > 0 {
		return g
	}
	return 0
}

// offered is the most the side to move can win by a capture of a piece (not a pawn) right now.
func (b *board) offered() int {
	best := 0
	for s, p := range b.sq {
		if p != 0 && !b.mine(p) && upper(p) != 'P' && upper(p) != 'K' {
			if g := b.gain(s); g > best {
				best = g
			}
		}
	}
	return best
}
