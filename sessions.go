package main

import (
	"bufio"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
)

type Session struct {
	App       string             `json:"app"`
	Start     int64              `json:"start"` // unix seconds
	End       int64              `json:"end"`
	Live      bool               `json:"live,omitempty"`
	Account   string             `json:"account,omitempty"`   // Steam account id logged in while playing
	AcctGuess bool               `json:"acctGuess,omitempty"` // account inferred, not observed
	Slots     []string           `json:"slots,omitempty"`     // save slots / files written during the session
	StatDelta map[string]float64 `json:"statDelta,omitempty"` // Steam stat changes during the session
	Source    string             `json:"source,omitempty"`    // steam, process
	Abrupt    bool               `json:"abrupt,omitempty"`    // closed from the last heartbeat after a crash or power loss
	Paused    bool               `json:"paused,omitempty"`    // the game still runs but you are away (AFK): this piece stopped counting
	LogEnd    int64              `json:"-"`                   // for a session still open in Steam's log: time of the log's last line
}

// Gap is time to leave out of play time: the PC was asleep, or you were away (AFK).
type Gap struct {
	From int64  `json:"from"`
	To   int64  `json:"to"`
	Kind string `json:"kind"` // sleep, afk
}

// CutGaps removes sleep/AFK intervals from sessions, splitting a session when a gap falls inside it.
// Slots and stat changes stay on the last piece so they are not counted twice.
func CutGaps(ss []Session, gaps []Gap) []Session {
	if len(gaps) == 0 {
		return ss
	}
	var out []Session
	for _, s := range ss {
		pieces := []Session{s}
		for _, g := range gaps {
			if g.To <= g.From { // empty or reversed (clock set back): cutting it would duplicate time
				continue
			}
			var next []Session
			for _, p := range pieces {
				if g.To <= p.Start || g.From >= p.End {
					next = append(next, p)
					continue
				}
				if g.From > p.Start {
					a := p
					a.End = g.From
					a.Live, a.Slots, a.StatDelta = false, nil, nil
					next = append(next, a)
				}
				if g.To < p.End {
					b := p
					b.Start = g.To
					next = append(next, b)
				}
			}
			pieces = next
		}
		for _, p := range pieces {
			if p.End-p.Start >= 60 || p.Live {
				out = append(out, p)
			}
		}
	}
	return out
}

func mergeInto(dst *Session, s Session) {
	if s.End > dst.End {
		dst.End = s.End
	}
	if s.Start < dst.Start {
		dst.Start = s.Start
	}
	dst.Live = dst.Live || s.Live
	if s.LogEnd > dst.LogEnd {
		dst.LogEnd = s.LogEnd
	}
	dst.Abrupt = dst.Abrupt && s.Abrupt
	if dst.Account == "" || (dst.AcctGuess && !s.AcctGuess && s.Account != "") {
		dst.Account, dst.AcctGuess = s.Account, s.AcctGuess
	}
	for _, sl := range s.Slots {
		found := false
		for _, x := range dst.Slots {
			if x == sl {
				found = true
			}
		}
		if !found {
			dst.Slots = append(dst.Slots, sl)
		}
	}
	if len(s.StatDelta) > 0 {
		if dst.StatDelta == nil {
			dst.StatDelta = map[string]float64{}
		}
		for k, v := range s.StatDelta {
			dst.StatDelta[k] += v
		}
	}
	if s.Source != "" && !strings.Contains(dst.Source, s.Source) {
		if dst.Source == "" {
			dst.Source = s.Source
		} else {
			dst.Source += "+" + s.Source
		}
	}
}

func (s Session) Minutes() float64 { return float64(s.End-s.Start) / 60 }

var (
	reLine   = regexp.MustCompile(`^\[(\d{4}-\d\d-\d\d \d\d:\d\d:\d\d)\] (.*)$`)
	reAdd    = regexp.MustCompile(`^AppID (\d+) adding PID (\d+) as a tracked process(.*)$`)
	reStop   = regexp.MustCompile(`^AppID (\d+) no longer tracking PID (\d+)`)
	reRemove = regexp.MustCompile(`^Remove (\d+) from running list`)
	reCommon = regexp.MustCompile(`(?i)steamapps[\\/]+common[\\/]+([^\\/"]+)`)
)

type openSess struct {
	start time.Time
	pids  map[string]bool
}

// ParseProcessLog reads Steam's gameprocess log(s) and returns closed and live sessions,
// plus the install-folder names seen for each app (used as a fallback game name).
func ParseProcessLog(paths []string) ([]Session, map[string]string) {
	names := map[string]string{}
	var out []Session
	for pi, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		open := map[string]*openSess{}
		var last time.Time
		closeAll := func(at time.Time) {
			for app, o := range open {
				if !at.IsZero() && at.After(o.start) {
					out = append(out, Session{App: app, Start: o.start.Unix(), End: at.Unix(), Source: "steam"})
				}
				delete(open, app)
			}
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1024*1024), 4*1024*1024)
		for sc.Scan() {
			m := reLine.FindStringSubmatch(sc.Text())
			if m == nil {
				continue
			}
			ts, err := time.ParseInLocation("2006-01-02 15:04:05", m[1], time.Local)
			if err != nil {
				continue
			}
			msg := m[2]
			if strings.HasPrefix(msg, "Client version:") {
				// Steam restarted (account switch, crash, reboot): anything still open ended before this.
				closeAll(last)
				last = ts
				continue
			}
			last = ts
			if a := reAdd.FindStringSubmatch(msg); a != nil {
				app, pid := a[1], a[2]
				if c := reCommon.FindStringSubmatch(a[3]); c != nil {
					if _, ok := names[app]; !ok {
						names[app] = strings.TrimSpace(c[1])
					}
				}
				o := open[app]
				if o == nil {
					o = &openSess{start: ts, pids: map[string]bool{}}
					open[app] = o
				}
				o.pids[pid] = true
				continue
			}
			if a := reStop.FindStringSubmatch(msg); a != nil {
				app, pid := a[1], a[2]
				if o := open[app]; o != nil {
					delete(o.pids, pid)
					if len(o.pids) == 0 {
						out = append(out, Session{App: app, Start: o.start.Unix(), End: ts.Unix(), Source: "steam"})
						delete(open, app)
					}
				}
				continue
			}
			if a := reRemove.FindStringSubmatch(msg); a != nil {
				app := a[1]
				if o := open[app]; o != nil {
					out = append(out, Session{App: app, Start: o.start.Unix(), End: ts.Unix(), Source: "steam"})
					delete(open, app)
				}
			}
		}
		f.Close()
		if pi < len(paths)-1 {
			// an older log (gameprocess_log.previous.txt): Steam stopped writing it, so nothing in it is still running
			closeAll(last)
			continue
		}
		// whatever is still open at the end of the newest log may be running right now; the tracker confirms it
		now := time.Now().Unix()
		for app, o := range open {
			out = append(out, Session{App: app, Start: o.start.Unix(), End: now, Live: true, Source: "steam", LogEnd: last.Unix()})
		}
	}
	return CleanSessions(out), names
}

// CleanSessions merges launcher->game hops, drops blips and clips anomalies.
func CleanSessions(in []Session) []Session {
	sort.Slice(in, func(i, j int) bool {
		if in[i].App != in[j].App {
			return in[i].App < in[j].App
		}
		return in[i].Start < in[j].Start
	})
	var out []Session
	for _, s := range in {
		if s.End < s.Start {
			continue
		}
		if n := len(out); n > 0 && out[n-1].App == s.App && s.Start-out[n-1].End <= 5*60 {
			mergeInto(&out[n-1], s)
			continue
		}
		out = append(out, s)
	}
	var res []Session
	for _, s := range out {
		if s.End-s.Start < 60 && !s.Live {
			continue
		}
		if s.End-s.Start > 10*3600 && !s.Live { // game left open / log gap: keep but cap
			s.End = s.Start + 10*3600
		}
		res = append(res, s)
	}
	sort.Slice(res, func(i, j int) bool { return res[i].Start < res[j].Start })
	return res
}

// MergeSessionHistory keeps sessions from older runs that the (rotated) log no longer has.
func MergeSessionHistory(stored, fresh []Session) []Session {
	if len(fresh) == 0 {
		return stored
	}
	minFresh := fresh[0].Start
	for _, s := range fresh {
		if s.Start < minFresh {
			minFresh = s.Start
		}
	}
	var out []Session
	for _, s := range stored {
		if s.End < minFresh && !s.Live {
			out = append(out, s)
		}
	}
	out = append(out, fresh...)
	sort.Slice(out, func(i, j int) bool { return out[i].Start < out[j].Start })
	return out
}

// ---------- which account was signed in (connection_log) ----------

var reConn = regexp.MustCompile(`^\[(\d{4}-\d\d-\d\d \d\d:\d\d:\d\d)\] \[[^\]]*\] \[U:1:(\d+)\]`)

type acctMark struct {
	from, to int64
	acct     string
}

// ParseConnectionLog returns runs of time during which one account was talking to Steam.
func ParseConnectionLog(paths []string) []acctMark {
	var out []acctMark
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 256*1024), 4*1024*1024)
		for sc.Scan() {
			line := sc.Text()
			if !strings.Contains(line, "[U:1:") {
				continue
			}
			m := reConn.FindStringSubmatch(line)
			if m == nil || m[2] == "0" {
				continue
			}
			ts, err := time.ParseInLocation("2006-01-02 15:04:05", m[1], time.Local)
			if err != nil {
				continue
			}
			t := ts.Unix()
			if n := len(out); n > 0 && out[n-1].acct == m[2] && t-out[n-1].to < 6*3600 {
				out[n-1].to = t
				continue
			}
			out = append(out, acctMark{t, t, m[2]})
		}
		f.Close()
	}
	sort.Slice(out, func(i, j int) bool { return out[i].from < out[j].from })
	return out
}

// accountAround picks the account Steam was signed in with around time t.
func accountAround(marks []acctMark, t int64) string {
	i := sort.Search(len(marks), func(i int) bool { return marks[i].from > t })
	// Steam logs the new account a little after a switch: prefer a run starting just after t
	// when the previous one went quiet a while ago
	if i < len(marks) && marks[i].from-t < 600 && (i == 0 || t-marks[i-1].to > 1800) {
		return marks[i].acct
	}
	if i > 0 && t <= marks[i-1].to+3*3600 {
		return marks[i-1].acct
	}
	if i < len(marks) && marks[i].from-t < 1800 {
		return marks[i].acct
	}
	return ""
}
