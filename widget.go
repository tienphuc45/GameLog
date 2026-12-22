package main

import (
	"net/http"
	"sort"
	"time"
)

// Home Screen widget (iPhone): GET /api/widget answers today's play time in a few hundred bytes.
// The widget reads it over HTTPS through Tailscale Serve (https://<pc>.<tailnet>.ts.net → 127.0.0.1),
// so it carries no PIN: while phone access is on, a device on your tailnet may read this one summary
// (see guard in remote.go). Nothing else is open without the PIN.

type WidgetSession struct {
	App    string `json:"app"`
	Name   string `json:"name"`
	Color  string `json:"color"`
	Start  int64  `json:"start"`            // unix seconds, midnight at the earliest
	End    int64  `json:"end"`              // unix seconds; for a live session: when this answer was made
	Live   bool   `json:"live,omitempty"`   // still playing: the clock runs
	Paused bool   `json:"paused,omitempty"` // the game runs but you are away (AFK): the clock stands
}

type WidgetDayTotal struct {
	Day   string `json:"day"`   // YYYY-MM-DD
	Total int64  `json:"total"` // seconds
}

// WidgetCell is one day of this month: how long, and the game that took most of it.
type WidgetCell struct {
	Day   string `json:"day"`
	Total int64  `json:"total"`
	App   string `json:"app,omitempty"`
	Color string `json:"color,omitempty"`
	Games int    `json:"games,omitempty"`
}

type WidgetDay struct {
	Day       string           `json:"day"`            // today on the PC, YYYY-MM-DD
	Generated int64            `json:"generated"`      // unix seconds
	Total     int64            `json:"total"`          // seconds played today
	Sessions  []WidgetSession  `json:"sessions"`       // today's sessions, oldest first
	Week      []WidgetDayTotal `json:"week"`           // the last 7 days, today last
	Month     int64            `json:"month"`          // seconds this calendar month
	Year      int64            `json:"year"`           // seconds this calendar year
	Days      []WidgetCell     `json:"days"`           // this month up to today, first day first
	MonthTop  []WidgetTop      `json:"monthTop"`       // most played this month
	PrevWeek  int64            `json:"prevWeek"`       // seconds in the 7 days before the last 7
	PrevMonth int64            `json:"prevMonth"`      // seconds in the whole month before
	Avg       int64            `json:"avg"`            // a usual day: average of the days with play in the 28 days before today
	YearDays  int              `json:"yearDays"`       // days with play this year
	Streak    int              `json:"streak"`         // days in a row with play, up to today or yesterday
	Top       []WidgetTop      `json:"top"`            // most played in the last 7 days
	Last      *WidgetSession   `json:"last,omitempty"` // the newest session, whenever it was
	Theme     string           `json:"theme"`          // the theme chosen on the PC
	Lang      string           `json:"lang"`
	Lol       *WidgetLol       `json:"lol,omitempty"`   // today's League matches
	Chess     *WidgetChess     `json:"chess,omitempty"` // the class you play most lately
}

type WidgetTop struct {
	App   string `json:"app"`
	Name  string `json:"name"`
	Color string `json:"color"`
	Total int64  `json:"total"`
}

type WidgetLol struct {
	Games int `json:"games"`
	Wins  int `json:"wins"`
}

type WidgetChess struct {
	Class  string `json:"class"`
	Rating int    `json:"rating"`
	Change int    `json:"change"` // over the last 7 days
}

// widgetDay cuts the sessions to the PC's calendar days, as the calendar's day view does:
// a session over midnight counts on both days, a live one runs until now.
func widgetDay(st *State, now time.Time) WidgetDay {
	loc := now.Location()
	y, m, d := now.Date()
	var mid [8]int64 // midnights from 6 days ago to tomorrow
	for i := range mid {
		mid[i] = time.Date(y, m, d-6+i, 0, 0, 0, 0, loc).Unix()
	}
	out := WidgetDay{Day: now.Format("2006-01-02"), Generated: now.Unix(), Sessions: []WidgetSession{}, Week: []WidgetDayTotal{}}
	if st == nil {
		st = &State{}
	}
	names, colors := map[string]string{}, map[string]string{}
	for _, g := range st.Games {
		names[g.ID], colors[g.ID] = g.Name, g.Color
	}
	var week [7]int64
	yearFrom, monthFrom := time.Date(y, 1, 1, 0, 0, 0, 0, loc).Unix(), time.Date(y, m, 1, 0, 0, 0, 0, loc).Unix()
	top, days := map[string]int64{}, map[string]bool{}
	title := func(app string) (string, string) {
		n, c := names[app], colors[app]
		if n == "" {
			n = "App " + app
		}
		if c == "" {
			c = "#999999"
		}
		return n, c
	}
	for _, s := range st.Sessions {
		end := s.End
		if s.Live {
			end = now.Unix()
		}
		for i := range week {
			if a, b := max(s.Start, mid[i]), min(end, mid[i+1]); b > a {
				week[i] += b - a
				top[s.App] += b - a
			}
		}
		out.Year += max(0, end-max(s.Start, yearFrom))
		out.Month += max(0, end-max(s.Start, monthFrom))
		for x := s.Start; x < end; x += 86400 {
			days[time.Unix(x, 0).In(loc).Format("2006-01-02")] = true
		}
		if end > s.Start {
			days[time.Unix(end-1, 0).In(loc).Format("2006-01-02")] = true
		}
		if out.Last == nil || end > out.Last.End {
			n, c := title(s.App)
			out.Last = &WidgetSession{App: s.App, Name: n, Color: c, Start: s.Start, End: end, Live: s.Live, Paused: s.Paused}
		}
		a, b := max(s.Start, mid[6]), min(end, mid[7])
		if b <= a {
			continue
		}
		name, color := title(s.App)
		out.Sessions = append(out.Sessions, WidgetSession{App: s.App, Name: name, Color: color, Start: a, End: b, Live: s.Live, Paused: s.Paused})
	}
	sort.SliceStable(out.Sessions, func(i, j int) bool { return out.Sessions[i].Start < out.Sessions[j].Start })
	out.Total = week[6]
	for i := 0; ; i++ { // today may still be without play
		if days[time.Date(y, m, d-i, 12, 0, 0, 0, loc).Format("2006-01-02")] {
			out.Streak++
		} else if i > 0 {
			break
		}
	}
	out.Top = []WidgetTop{}
	for app, v := range top {
		n, c := title(app)
		out.Top = append(out.Top, WidgetTop{app, n, c, v})
	}
	sort.Slice(out.Top, func(i, j int) bool {
		return out.Top[i].Total > out.Top[j].Total || out.Top[i].Total == out.Top[j].Total && out.Top[i].App < out.Top[j].App
	})
	out.Top = out.Top[:min(5, len(out.Top))]
	widgetMonth(&out, st, now, title)
	out.Theme, out.Lang = st.Config.Theme, st.Lang
	for i, v := range week {
		out.Week = append(out.Week, WidgetDayTotal{Day: time.Unix(mid[i], 0).In(loc).Format("2006-01-02"), Total: v})
	}
	return out
}

// widgetMonth adds what the big sizes draw: every day of this month, and the figures to compare with.
func widgetMonth(out *WidgetDay, st *State, now time.Time, title func(string) (string, string)) {
	loc := now.Location()
	y, m, d := now.Date()
	at := func(mm time.Month, dd int) int64 { return time.Date(y, mm, dd, 0, 0, 0, 0, loc).Unix() }
	total := map[string]int64{}            // day → seconds
	byApp := map[string]map[string]int64{} // day → app → seconds, this month only
	month := map[string]int64{}
	monthFrom := at(m, 1)
	from := min(at(1, 1), at(m-1, 1), at(m, d-28)) // January still needs December
	for _, s := range st.Sessions {
		end := s.End
		if s.Live {
			end = now.Unix()
		}
		for a := max(s.Start, from); a < end; {
			t := time.Unix(a, 0).In(loc)
			b := min(end, time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, loc).Unix())
			k := t.Format("2006-01-02")
			total[k] += b - a
			if a >= monthFrom {
				if byApp[k] == nil {
					byApp[k] = map[string]int64{}
				}
				byApp[k][s.App] += b - a
				month[s.App] += b - a
			}
			a = b
		}
	}
	day := func(mm time.Month, dd int) int64 {
		return total[time.Date(y, mm, dd, 12, 0, 0, 0, loc).Format("2006-01-02")]
	}
	out.Days = []WidgetCell{}
	for i := 1; i <= d; i++ {
		k := time.Date(y, m, i, 12, 0, 0, 0, loc).Format("2006-01-02")
		c := WidgetCell{Day: k, Total: total[k], Games: len(byApp[k])}
		var best int64
		for app, v := range byApp[k] {
			if v > best || v == best && app < c.App {
				best, c.App = v, app
			}
		}
		if c.App != "" {
			_, c.Color = title(c.App)
		}
		out.Days = append(out.Days, c)
	}
	out.MonthTop = []WidgetTop{}
	for app, v := range month {
		n, c := title(app)
		out.MonthTop = append(out.MonthTop, WidgetTop{app, n, c, v})
	}
	sort.Slice(out.MonthTop, func(i, j int) bool {
		a, b := out.MonthTop[i], out.MonthTop[j]
		return a.Total > b.Total || a.Total == b.Total && a.App < b.App
	})
	out.MonthTop = out.MonthTop[:min(6, len(out.MonthTop))]
	for i := 7; i < 14; i++ {
		out.PrevWeek += day(m, d-i)
	}
	for i := time.Date(y, m, 0, 12, 0, 0, 0, loc).Day(); i > 0; i-- {
		out.PrevMonth += day(m-1, i)
	}
	n := int64(0)
	for i := 1; i <= 28; i++ {
		if v := day(m, d-i); v > 0 {
			out.Avg += v
			n++
		}
	}
	if n > 0 {
		out.Avg /= n
	}
	for i := time.Date(y, 1, 1, 12, 0, 0, 0, loc); !i.After(time.Date(y, m, d, 12, 0, 0, 0, loc)); i = i.AddDate(0, 0, 1) {
		if total[i.Format("2006-01-02")] > 0 {
			out.YearDays++
		}
	}
}

func (t *Tracker) widgetHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	var st *State
	if t.demo || r.URL.Query().Get("demo") == "1" {
		st = t.Demo()
	} else {
		st, _ = t.State()
	}
	now := time.Now()
	out := widgetDay(st, now)
	if !t.isDemo(r) {
		t.widgetExtras(&out, now)
	}
	writeJSON(w, r, out)
}

// widgetExtras adds today's League matches and the chess rating, from what is already on this PC.
func (t *Tracker) widgetExtras(out *WidgetDay, now time.Time) {
	y, m, d := now.Date()
	mid := time.Date(y, m, d, 0, 0, 0, 0, now.Location()).Unix()
	if id, region, _ := t.lolConfig(); id != "" {
		l := t.lol
		l.mu.Lock()
		l.open(region, id)
		w := WidgetLol{}
		for _, x := range l.matches { // newest first
			if x.T < mid {
				break
			}
			if !x.Skip {
				w.Games++
				if x.Win {
					w.Wins++
				}
			}
		}
		if len(l.matches) > 0 {
			out.Lol = &w
		}
		l.mu.Unlock()
	}
	if user := t.chessUser(); user != "" {
		c := t.chess
		c.mu.Lock()
		c.open(user)
		n := map[string]int{}
		best := ""
		for i := range c.games[:min(30, len(c.games))] {
			if g := &c.games[i]; g.Rated && g.Rules == "" {
				n[g.Class]++
				if best == "" || n[g.Class] > n[best] {
					best = g.Class
				}
			}
		}
		if best != "" {
			w := WidgetChess{Class: best}
			before := 0
			for i := range c.games {
				g := &c.games[i]
				if g.Class != best || !g.Rated || g.Rules != "" {
					continue
				}
				if w.Rating == 0 {
					w.Rating = g.Me
				}
				before = g.Me
				if g.T < now.Unix()-7*86400 {
					break
				}
			}
			w.Change = w.Rating - before
			out.Chess = &w
		}
		c.mu.Unlock()
	}
}
