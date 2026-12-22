package main

import (
	"fmt"
	"math/rand"
	"sort"
	"time"
)

// DemoState builds a clearly fake dataset so the interface can be tried without Steam.
func DemoState(dataDir string) *State {
	r := rand.New(rand.NewSource(7))
	now := time.Now()
	type dg struct {
		id, name, genre string
		weight          float64
		achs            [][3]string // name, desc, cat
	}
	games := []dg{
		{"900001", T("Kiếm Khách Kyoto (mẫu)"), "Hack & slash", 5, [][3]string{
			{T("Mở màn"), "Defeat the Gate Guardian.", "boss"}, {T("Gió lốc"), "Defeat the Wind Oni.", "boss"}, {T("Sấm rền"), "Defeat the Thunder Oni.", "boss"},
			{T("Đêm dài"), "Defeat the Night Lord.", "boss"}, {T("Kết thúc"), "Complete the game.", "ket"}, {T("Kiếm sĩ thực thụ"), "Complete the game on Hard difficulty.", "kho"},
			{T("Một nhát"), "Land 50 Issen attacks.", "kynang"}, {T("Gạt đòn"), "Deflect 100 attacks.", "kynang"}, {T("Nhà sưu tầm"), "Collect all scrolls.", "suutam"},
			{T("Thiện nguyện"), "Complete your first side request.", "phu"}}},
		{"900002", T("Tháp Bài (mẫu)"), "Roguelike", 3, [][3]string{
			{T("Lên tầng"), "Reach floor 20.", "kynang"}, {T("Hạ trùm"), "Defeat the Spire Heart.", "boss"}, {T("Chiến thắng"), "Win a run.", "ket"}}},
		{"900003", T("Vùng Đất Tro (mẫu)"), "Soulslike", 2, [][3]string{
			{T("Kẻ gác cổng"), "Defeat the Ash Knight.", "boss"}, {T("Nữ hoàng"), "Defeat the Pale Queen.", "boss"}, {T("Đủ bộ"), "Acquire all armor sets.", "suutam"}}},
	}
	var sessions []Session
	for d := 60; d >= 0; d-- {
		day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local).AddDate(0, 0, -d)
		if r.Float64() > 0.7 {
			continue
		}
		start := day.Add(time.Duration(18+r.Intn(4)) * time.Hour).Add(time.Duration(r.Intn(60)) * time.Minute)
		var tot float64
		for _, g := range games {
			tot += g.weight
		}
		x := r.Float64() * tot
		g := games[0]
		for _, gg := range games {
			if x -= gg.weight; x <= 0 {
				g = gg
				break
			}
		}
		dur := time.Duration(30+r.Intn(150)) * time.Minute
		end := start.Add(dur)
		if end.After(now) {
			continue
		}
		slot := "Save 1"
		if r.Float64() < 0.3 {
			slot = "Save 2"
		}
		sessions = append(sessions, Session{App: g.id, Start: start.Unix(), End: end.Unix(), Account: "111111", Slots: []string{slot}, Source: "demo"})
	}
	sort.Slice(sessions, func(i, j int) bool { return sessions[i].Start < sessions[j].Start })

	st := &State{Generated: now.Unix(), Version: Version, Demo: true, DataDir: dataDir, ManualKinds: localKinds(),
		Accounts: map[string]Account{"111111": {AccountID: "111111", Persona: "tai_khoan_mau"}}, TrackingSince: sessions[0].Start, LogSince: sessions[0].Start}
	isGame := map[string]bool{}
	names := map[string]string{}
	var events []DayEvent
	for rank, g := range games {
		isGame[g.id] = true
		names[g.id] = g.name
		var ss []Session
		for _, s := range sessions {
			if s.App == g.id {
				ss = append(ss, s)
			}
		}
		gs := &GameStats{Account: "tai_khoan_mau", AccountID: "111111", AccountsUsed: 1, Total: len(g.achs)}
		for i, a := range g.achs {
			ac := Achievement{API: fmt.Sprint(i), Name: a[0], Desc: a[1], Cat: a[2]}
			if i < len(g.achs)*2/3 && len(ss) > 0 {
				s := ss[r.Intn(len(ss))]
				ac.Unlocked, ac.Mine, ac.At, ac.MineAt = true, true, s.Start+600, s.Start+600
				gs.Unlocked++
				gs.Mine++
				kind := "ach"
				if a[2] == "boss" {
					kind = "boss"
				}
				events = append(events, DayEvent{App: g.id, At: ac.MineAt, Kind: kind, Text: a[0] + ": " + a[1], Mine: true, Source: T("achievement")})
			}
			gs.Achievements = append(gs.Achievements, ac)
		}
		var manual []ManualEntry
		if g.id == "900001" && len(ss) > 3 {
			add := func(kind, name string, n int) {
				s := ss[r.Intn(len(ss))]
				manual = append(manual, ManualEntry{ID: fmt.Sprint(len(manual)), App: g.id, At: s.Start + 900, Kind: kind, Name: name, Count: n, Note: T("dữ liệu mẫu")})
			}
			add("death_boss", "Wind Oni", 9)
			add("death_boss", "Night Lord", 14)
			add("death_road", "", 6)
			add("death_training", "", 3)
			add("issen", "", 120)
			add("parry_normal", "", 210)
			add("parry_boss", "", 64)
			add("boss_defeated", "Wind Oni", 1)
			add("difficulty", T("Khó"), 1)
		}
		gv := GameView{ID: g.id, Name: g.name, Genre: g.genre, GenreKey: demoGenreKey(g.genre), Color: colorFor(g.id, rank), Installed: true, Play: ComputePlay(ss), Stats: gs,
			Manual: manual, Tier: T("Dữ liệu mẫu"), Formats: T("mẫu"), Slots: slotViews(ss)}
		gv.Action = BuildActionStats(g.id, nil, gs, manual)
		gv.Persona = BuildPersona(PersonaInput{App: g.id, Play: gv.Play, GS: gs, Action: gv.Action, Manual: manual})
		gv.Profile = BuildProfile(ProfileInput{App: g.id, Play: gv.Play, GS: gs, Now: now})
		st.Games = append(st.Games, gv)
	}
	st.Sessions = sessions
	sort.Slice(events, func(i, j int) bool { return events[i].At < events[j].At })
	st.Events = events
	st.Overall = BuildOverall(sessions, isGame, names)
	return st
}
