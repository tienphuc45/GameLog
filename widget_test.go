package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWidgetDay(t *testing.T) {
	loc := time.FixedZone("CET", 3600)
	now := time.Date(2026, 12, 14, 17, 0, 0, 0, loc)
	at := func(d, h, m int) int64 { return time.Date(2026, 12, d, h, m, 0, 0, loc).Unix() }
	st := &State{
		Games: []GameView{{ID: "10", Name: "FINAL FANTASY XVI", Color: "#8b5cf6"}, {ID: "20", Name: "FF7R", Color: "#22c55e"}},
		Sessions: []Session{
			{App: "20", Start: at(13, 23, 30), End: at(14, 0, 30)}, // over midnight: 30 min each day
			{App: "10", Start: at(14, 15, 5), End: at(14, 16, 8)},
			{App: "99", Start: at(14, 12, 0), End: at(14, 12, 10)}, // no game entry
			{App: "10", Start: at(14, 16, 50), End: at(14, 16, 51), Live: true},
			{App: "10", Start: at(5, 10, 0), End: at(5, 11, 0)}, // older than a week
		},
	}
	d := widgetDay(st, now)
	if d.Day != "2026-12-14" || d.Generated != now.Unix() {
		t.Fatalf("day/generated wrong: %+v", d)
	}
	if len(d.Sessions) != 4 {
		t.Fatalf("want 4 sessions today, got %d: %+v", len(d.Sessions), d.Sessions)
	}
	if s := d.Sessions[0]; s.Start != at(14, 0, 0) || s.End != at(14, 0, 30) || s.Name != "FF7R" {
		t.Fatalf("session over midnight must start at midnight: %+v", s)
	}
	if s := d.Sessions[1]; s.Name != "App 99" || s.Color == "" {
		t.Fatalf("unknown game needs a fallback name and color: %+v", s)
	}
	last := d.Sessions[3]
	if !last.Live || last.End != now.Unix() {
		t.Fatalf("a live session runs until now: %+v", last)
	}
	want := int64(30*60 + 63*60 + 10*60 + 10*60)
	if d.Total != want {
		t.Fatalf("total %d, want %d", d.Total, want)
	}
	if len(d.Week) != 7 || d.Week[6].Day != "2026-12-14" || d.Week[6].Total != want || d.Week[5].Total != 30*60 || d.Week[0].Day != "2026-12-08" {
		t.Fatalf("week wrong: %+v", d.Week)
	}
	if e := widgetDay(nil, now); e.Sessions == nil || e.Week == nil || e.Total != 0 {
		t.Fatalf("no state must still give empty lists: %+v", e)
	}
}

// The big sizes draw the month day by day and compare with the time before.
func TestWidgetMonth(t *testing.T) {
	loc := time.FixedZone("CET", 3600)
	now := time.Date(2027, 1, 3, 12, 0, 0, 0, loc)
	at := func(y int, m time.Month, d, h, min int) int64 { return time.Date(y, m, d, h, min, 0, 0, loc).Unix() }
	d := widgetDay(&State{
		Games: []GameView{{ID: "10", Name: "A", Color: "#111111"}, {ID: "20", Name: "B", Color: "#222222"}},
		Sessions: []Session{
			{App: "10", Start: at(2026, 11, 30, 10, 0), End: at(2026, 11, 30, 11, 0)},           // two months back: in nothing
			{App: "10", Start: at(2026, 12, 1, 10, 0), End: at(2026, 12, 1, 12, 0)},             // last month, older than 28 days
			{App: "20", Start: at(2026, 12, 22, 10, 0), End: at(2026, 12, 22, 11, 0)},           // the 7 days before the last 7
			{App: "20", Start: at(2026, 12, 31, 23, 0), End: at(2027, 1, 1, 2, 0)},              // over New Year: 1 h and 2 h
			{App: "10", Start: at(2027, 1, 1, 15, 0), End: at(2027, 1, 1, 16, 0)},               // B stays the game of the day
			{App: "10", Start: at(2027, 1, 3, 11, 30), End: at(2027, 1, 3, 11, 31), Live: true}, // runs until now
		},
	}, now)
	if len(d.Days) != 3 || d.Days[0].Day != "2027-01-01" || d.Days[0].Total != 3*3600 || d.Days[0].App != "20" || d.Days[0].Color != "#222222" || d.Days[0].Games != 2 {
		t.Fatalf("days: %+v", d.Days)
	}
	if d.Days[1].Total != 0 || d.Days[1].App != "" || d.Days[2].Total != 1800 || d.Days[2].Total != d.Total {
		t.Fatalf("empty day and today: %+v", d.Days)
	}
	if len(d.MonthTop) != 2 || d.MonthTop[0].App != "20" || d.MonthTop[0].Total != 7200 || d.MonthTop[1].Total != 5400 {
		t.Fatalf("top of the month: %+v", d.MonthTop)
	}
	if d.PrevMonth != 4*3600 || d.PrevWeek != 3600 || d.YearDays != 2 {
		t.Fatalf("before: month %d week %d, year days %d", d.PrevMonth, d.PrevWeek, d.YearDays)
	}
	if want := int64((3600 + 3600 + 3*3600) / 3); d.Avg != want { // 22 Dec, 31 Dec, 1 Jan; today is left out
		t.Fatalf("usual day %d, want %d", d.Avg, want)
	}
	if e := widgetDay(nil, now); e.Days == nil || e.MonthTop == nil || e.Avg != 0 {
		t.Fatalf("no state: %+v", e)
	}
}

func TestWidgetGuard(t *testing.T) {
	dir := t.TempDir()
	tr := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	h := tr.Handler(func() {})
	const serve = "my-pc.tail1234.ts.net"
	do := func(method, path, host, remote string, hdr map[string]string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://"+host+path, nil)
		r.RemoteAddr = remote
		for k, v := range hdr {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	viaServe := map[string]string{"X-Forwarded-For": "100.101.102.103", "X-Forwarded-Proto": "https", "Tailscale-User-Login": "me@example.com"}

	// phone access off: Tailscale Serve gets nothing either
	if w := do("GET", "/api/widget", serve, "127.0.0.1:5000", viaServe); w.Code != http.StatusForbidden {
		t.Fatalf("widget must be refused while phone access is off, got %d", w.Code)
	}
	tr.SetRemote(true, true)
	tr.mu.Lock()
	tr.st = &State{Config: tr.db.Config}
	tr.mu.Unlock()

	// through Tailscale Serve: the widget summary needs no PIN ...
	w := do("GET", "/api/widget", serve, "127.0.0.1:5000", viaServe)
	var d WidgetDay
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &d) != nil || d.Day == "" || d.Sessions == nil {
		t.Fatalf("widget through Tailscale Serve must be 200 JSON, got %d %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), tr.db.Config.RemotePIN) {
		t.Fatal("the widget must never carry the PIN")
	}
	// ... but everything else still does: a proxied request is never the PC itself
	if w := do("GET", "/api/state", serve, "127.0.0.1:5000", viaServe); w.Code != http.StatusUnauthorized {
		t.Fatalf("state through Tailscale Serve without a session must be 401, got %d", w.Code)
	}
	if w := do("GET", "/api/state", "127.0.0.1", "127.0.0.1:5000", map[string]string{"X-Forwarded-For": "100.1.1.1"}); w.Code != http.StatusForbidden {
		t.Fatalf("a proxied request with a local Host name must be refused, got %d", w.Code)
	}
	// Funnel (open internet) and foreign names are refused
	funnel := map[string]string{"X-Forwarded-For": "8.8.8.8", "Tailscale-Funnel-Request": "?1"}
	if w := do("GET", "/api/widget", serve, "127.0.0.1:5000", funnel); w.Code != http.StatusForbidden {
		t.Fatalf("Funnel must be refused, got %d", w.Code)
	}
	if w := do("GET", "/api/widget", "evil.example", "127.0.0.1:5000", viaServe); w.Code != http.StatusForbidden {
		t.Fatalf("a proxied request for a foreign name must be refused, got %d", w.Code)
	}
	// a Tailscale address may read it, home Wi-Fi needs the PIN
	if w := do("GET", "/api/widget", "100.100.9.9:47811", "100.100.1.2:5555", nil); w.Code != http.StatusOK {
		t.Fatalf("widget from a Tailscale address must be 200, got %d", w.Code)
	}
	if w := do("GET", "/api/widget", "192.168.1.20:47811", "192.168.1.30:5555", nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("widget from the LAN without a session must be 401, got %d", w.Code)
	}
	// it only reads
	if w := do("POST", "/api/widget", serve, "127.0.0.1:5000", viaServe); w.Code == http.StatusOK {
		t.Fatal("POST on the widget must not pass")
	}
	// the PC itself, as before
	if w := do("GET", "/api/widget", "127.0.0.1:47811", "127.0.0.1:5000", nil); w.Code != http.StatusOK {
		t.Fatalf("widget on the PC must be 200, got %d", w.Code)
	}
}
