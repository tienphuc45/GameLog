package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf16"
)

type Fig struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Note  string `json:"note,omitempty"`
}

type Table struct {
	Title string     `json:"title"`
	Note  string     `json:"note,omitempty"`
	Cols  []string   `json:"cols"`
	Num   []bool     `json:"num"`
	Rows  [][]string `json:"rows"`
}

type DayEvent struct {
	App    string `json:"app"`
	At     int64  `json:"at"`
	Kind   string `json:"kind"` // run-win, run-loss, boss, ach
	Text   string `json:"text"`
	Mine   bool   `json:"mine"`
	Source string `json:"source,omitempty"`
	Ach    string `json:"ach,omitempty"`
}

type Deep struct {
	Killers []NameVal          `json:"-"`
	Source  string             `json:"source"`
	Figs    []Fig              `json:"figs"`
	Tables  []Table            `json:"tables"`
	Notes   []string           `json:"notes,omitempty"`
	Events  []DayEvent         `json:"-"`
	Metrics map[string]float64 `json:"-"`
	Text    map[string]string  `json:"-"`
}

type Adapter func(e *Env, sessions []Session) *Deep

var adapters = map[string]Adapter{
	"2868840": adaptSlayTheSpire2,
	"1245620": adaptEldenRing,
	"1774580": adaptJediSurvivor,
	"1145350": adaptHades2,
}

// ---------- helpers ----------

func newestFile(patterns ...string) string {
	var best string
	var bt time.Time
	for _, p := range patterns {
		ms, _ := filepath.Glob(p)
		for _, m := range ms {
			if fi, err := os.Stat(m); err == nil && !fi.IsDir() && fi.ModTime().After(bt) {
				best, bt = m, fi.ModTime()
			}
		}
	}
	return best
}

func prettyID(id string) string {
	if i := strings.Index(id, "."); i >= 0 {
		id = id[i+1:]
	}
	for _, suf := range []string{"_BOSS", "_ELITE", "_NORMAL", "_WEAK", "_STRONG", "_EVENT"} {
		id = strings.TrimSuffix(id, suf)
	}
	words := strings.Split(strings.ToLower(id), "_")
	for i, w := range words {
		if w != "" {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}

func encounterKind(id string) string {
	switch {
	case strings.HasSuffix(id, "_BOSS"):
		return "Boss"
	case strings.HasSuffix(id, "_ELITE"):
		return "Elite"
	case strings.HasPrefix(id, "EVENT.") || strings.HasSuffix(id, "_EVENT"):
		return T("Sự kiện")
	}
	return T("Quái thường")
}

func fmtHours(sec float64) string {
	h := sec / 3600
	if h < 10 {
		return strings.Replace(fmt.Sprintf("%.1f", h), ".", ",", 1)
	}
	return fmt.Sprintf("%.0f", h)
}

func pct(a, b float64) string {
	if b <= 0 {
		return "0%"
	}
	return fmt.Sprintf("%.0f%%", a/b*100)
}

// ---------- Slay the Spire 2 ----------

func adaptSlayTheSpire2(e *Env, sessions []Session) *Deep {
	prog := newestFile(filepath.Join(e.Steam, "userdata", "*", "2868840", "remote", "profile*", "saves", "progress.save"))
	if prog == "" {
		return nil
	}
	d := &Deep{Source: T("Lịch sử run và progress.save của Slay the Spire 2"), Metrics: map[string]float64{}, Text: map[string]string{}}
	var p struct {
		CharacterStats []struct {
			ID           string `json:"id"`
			TotalWins    int    `json:"total_wins"`
			TotalLosses  int    `json:"total_losses"`
			Playtime     int64  `json:"playtime"`
			MaxAscension int    `json:"max_ascension"`
			BestStreak   int    `json:"best_win_streak"`
		} `json:"character_stats"`
		EncounterStats []struct {
			ID    string `json:"encounter_id"`
			Fight []struct {
				Character string `json:"character"`
				Wins      int    `json:"wins"`
				Losses    int    `json:"losses"`
			} `json:"fight_stats"`
		} `json:"encounter_stats"`
		FloorsClimbed int64 `json:"floors_climbed"`
		TotalPlaytime int64 `json:"total_playtime"`
		TotalUnlocks  int   `json:"total_unlocks"`
	}
	if b, err := os.ReadFile(prog); err == nil {
		_ = json.Unmarshal(b, &p)
	}

	// runs
	type run struct {
		start  int64
		dur    int64
		char   string
		win    bool
		aband  bool
		killer string
		asc    int
		floors int
		acts   int
		mine   bool
	}
	var runs []run
	appS := sessionsOf(sessions, "2868840")
	files, _ := filepath.Glob(filepath.Join(filepath.Dir(prog), "history", "*.run"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var r struct {
			StartTime int64               `json:"start_time"`
			RunTime   int64               `json:"run_time"`
			Win       bool                `json:"win"`
			Abandoned bool                `json:"was_abandoned"`
			KilledBy  string              `json:"killed_by_encounter"`
			KilledEv  string              `json:"killed_by_event"`
			Ascension int                 `json:"ascension"`
			Map       [][]json.RawMessage `json:"map_point_history"`
			Players   []struct {
				Character string `json:"character"`
			} `json:"players"`
		}
		if json.Unmarshal(b, &r) != nil {
			continue
		}
		rr := run{start: r.StartTime, dur: r.RunTime, win: r.Win, aband: r.Abandoned, asc: r.Ascension, acts: len(r.Map)}
		for _, act := range r.Map {
			rr.floors += len(act)
		}
		if len(r.Players) > 0 {
			rr.char = prettyID(r.Players[0].Character)
		}
		rr.killer = r.KilledBy
		if (rr.killer == "" || rr.killer == "NONE.NONE") && r.KilledEv != "" && r.KilledEv != "NONE.NONE" {
			rr.killer = "EVENT." + strings.TrimPrefix(r.KilledEv, "EVENT.")
		}
		rr.mine = inSessions(r.StartTime, appS) || inSessions(r.StartTime+r.RunTime, appS)
		runs = append(runs, rr)
	}
	sort.Slice(runs, func(i, j int) bool { return runs[i].start > runs[j].start })

	// deaths by encounter (progress.save covers every run, even ones whose history file is gone)
	type killer struct {
		id   string
		n    int
		kind string
	}
	var killers []killer
	deaths := map[string]int{}
	bossWins := 0
	for _, es := range p.EncounterStats {
		n := 0
		for _, f := range es.Fight {
			n += f.Losses
			if encounterKind(es.ID) == "Boss" {
				bossWins += f.Wins
			}
		}
		if n > 0 {
			k := encounterKind(es.ID)
			killers = append(killers, killer{es.ID, n, k})
			deaths[k] += n
		}
	}
	sort.Slice(killers, func(i, j int) bool { return killers[i].n > killers[j].n })
	totalDeaths := 0
	for _, k := range killers {
		totalDeaths += k.n
	}
	wins, losses := 0, 0
	var maxAsc int
	charsUsed := 0
	for _, c := range p.CharacterStats {
		wins += c.TotalWins
		losses += c.TotalLosses
		if c.MaxAscension > maxAsc {
			maxAsc = c.MaxAscension
		}
		if c.TotalWins+c.TotalLosses > 0 {
			charsUsed++
		}
	}
	aband, mine, floorsSum := 0, 0, 0
	for _, r := range runs {
		if r.aband {
			aband++
		}
		if r.mine {
			mine++
		}
		floorsSum += r.floors
	}
	nRuns := wins + losses
	if nRuns == 0 {
		nRuns = len(runs)
	}
	d.Figs = []Fig{
		{T("Run đã chơi"), fmt.Sprint(nRuns), fmt.Sprintf(T("%d run có file lịch sử"), len(runs))},
		{T("Thắng"), fmt.Sprint(wins), T("tỉ lệ ") + pct(float64(wins), float64(nRuns))},
		{T("Chết vì boss"), fmt.Sprint(deaths["Boss"]), pct(float64(deaths["Boss"]), float64(totalDeaths)) + T(" số lần chết")},
		{T("Tầng đã leo"), fmt.Sprint(p.FloorsClimbed), fmt.Sprintf(T("%s giờ trong game"), fmtHours(float64(p.TotalPlaytime)))},
	}
	t := Table{Title: T("Ai hạ gục bạn nhiều nhất"), Cols: []string{T("Kẻ địch"), T("Loại"), T("Số lần")}, Num: []bool{false, false, true}}
	for i, k := range killers {
		if i >= 12 {
			break
		}
		t.Rows = append(t.Rows, []string{prettyID(k.id), k.kind, fmt.Sprint(k.n)})
	}
	t.Note = fmt.Sprintf(T("Tổng %d lần chết: boss %d, elite %d, quái thường %d."), totalDeaths, deaths["Boss"], deaths["Elite"], deaths[T("Quái thường")])
	d.Tables = append(d.Tables, t)

	ct := Table{Title: T("Theo nhân vật"), Cols: []string{T("Nhân vật"), "Run", T("Thắng"), T("Giờ"), "Ascension"}, Num: []bool{false, true, true, true, true}}
	cs := p.CharacterStats
	sort.Slice(cs, func(i, j int) bool { return cs[i].TotalWins+cs[i].TotalLosses > cs[j].TotalWins+cs[j].TotalLosses })
	for _, c := range cs {
		if c.TotalWins+c.TotalLosses == 0 {
			continue
		}
		ct.Rows = append(ct.Rows, []string{prettyID(c.ID), fmt.Sprint(c.TotalWins + c.TotalLosses), fmt.Sprint(c.TotalWins), fmtHours(float64(c.Playtime)), fmt.Sprint(c.MaxAscension)})
	}
	d.Tables = append(d.Tables, ct)

	rt := Table{Title: T("Run gần đây"), Cols: []string{T("Ngày"), T("Nhân vật"), T("Kết quả"), T("Tầng"), T("Thời gian")}, Num: []bool{false, false, false, true, true}}
	for i, r := range runs {
		res := T("Thắng")
		if !r.win {
			if r.aband {
				res = T("Bỏ giữa chừng")
			} else {
				res = T("Thua: ") + prettyID(r.killer)
			}
		}
		if i < 10 {
			rt.Rows = append(rt.Rows, []string{time.Unix(r.start, 0).Format("02/01/2006"), r.char, res, fmt.Sprint(r.floors), fmtMin(float64(r.dur) / 60)})
		}
		kind := "run-loss"
		if r.win {
			kind = "run-win"
		}
		txt := fmt.Sprintf(T("Slay the Spire 2: %s (%s)"), res, r.char)
		d.Events = append(d.Events, DayEvent{App: "2868840", At: r.start + r.dur, Kind: kind, Text: txt, Mine: r.mine})
	}
	d.Tables = append(d.Tables, rt)
	if len(runs) > 0 {
		d.Notes = append(d.Notes, fmt.Sprintf(T("%d/%d run có giờ bắt đầu trùng lúc bạn đang chơi trên PC này."), mine, len(runs)))
	}

	m := d.Metrics
	m["runs"], m["wins"], m["deaths"] = float64(nRuns), float64(wins), float64(totalDeaths)
	m["bossDeaths"], m["eliteDeaths"], m["normalDeaths"] = float64(deaths["Boss"]), float64(deaths["Elite"]), float64(deaths[T("Quái thường")])
	m["abandoned"], m["maxAsc"], m["charsUsed"] = float64(aband), float64(maxAsc), float64(charsUsed)
	m["bossWins"] = float64(bossWins)
	d.Killers = nil
	for _, k := range killers {
		if k.kind == "Boss" {
			d.Killers = append(d.Killers, NameVal{Name: prettyID(k.id), Value: float64(k.n)})
		}
	}
	if len(runs) > 0 {
		m["avgFloors"] = float64(floorsSum) / float64(len(runs))
	}
	if len(killers) > 0 {
		m["topKiller"] = float64(killers[0].n)
		d.Text["topKiller"] = prettyID(killers[0].id)
		d.Text["topKillerKind"] = killers[0].kind
	}
	if len(cs) > 0 {
		d.Text["favChar"] = prettyID(cs[0].ID)
		m["favCharRuns"] = float64(cs[0].TotalWins + cs[0].TotalLosses)
	}
	return d
}

func sessionsOf(ss []Session, app string) []Session {
	var out []Session
	for _, s := range ss {
		if s.App == app {
			out = append(out, s)
		}
	}
	return out
}

// ---------- ELDEN RING (BND4 .sl2, profile summary) ----------

func readBND4(b []byte) [][]byte {
	if len(b) < 0x40 || string(b[:4]) != "BND4" {
		return nil
	}
	n := int(binary.LittleEndian.Uint32(b[0x0C:]))
	var out [][]byte
	for i := 0; i < n && i < 64; i++ {
		o := 0x40 + i*0x20
		if o+0x18 > len(b) {
			break
		}
		size := int(binary.LittleEndian.Uint64(b[o+8:]))
		off := int(binary.LittleEndian.Uint32(b[o+0x10:]))
		if off < 0 || size < 0 || off+size > len(b) {
			out = append(out, nil)
			continue
		}
		out = append(out, b[off:off+size])
	}
	return out
}

func utf16z(b []byte) string {
	var u []uint16
	for i := 0; i+1 < len(b); i += 2 {
		c := binary.LittleEndian.Uint16(b[i:])
		if c == 0 {
			break
		}
		u = append(u, c)
	}
	return string(utf16.Decode(u))
}

type erChar struct {
	Slot  int
	Name  string
	Level int
	Sec   float64
}

// erSummary reads the character list from an ELDEN RING save (USER_DATA010 profile summaries).
func erSummary(path string) []erChar {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	ents := readBND4(b)
	if len(ents) < 11 || len(ents[10]) < 0x10+0x195E+10*0x24C {
		return nil
	}
	ud := ents[10][0x10:] // skip MD5
	var out []erChar
	for i := 0; i < 10; i++ {
		if ud[0x1954+i] != 1 {
			continue
		}
		p := 0x195E + i*0x24C
		lv := int(binary.LittleEndian.Uint32(ud[p+0x22:]))
		if lv <= 0 || lv > 713 {
			continue
		}
		out = append(out, erChar{Slot: i, Name: utf16z(ud[p : p+0x22]), Level: lv, Sec: float64(binary.LittleEndian.Uint32(ud[p+0x26:]))})
	}
	return out
}

func adaptEldenRing(e *Env, sessions []Session) *Deep {
	f := newestFile(filepath.Join(e.Roaming, "EldenRing", "*", "ER0000.sl2"))
	if f == "" {
		return nil
	}
	chars := erSummary(f)
	if len(chars) == 0 {
		return nil
	}
	d := &Deep{Source: T("File save ER0000.sl2 (bảng tóm tắt nhân vật)"), Metrics: map[string]float64{}, Text: map[string]string{}}
	t := Table{Title: T("Nhân vật trong save"), Cols: []string{"Slot", T("Tên"), T("Cấp"), T("Giờ trong game")}, Num: []bool{true, false, true, true}}
	maxLv, low := 0, 0
	var totalSec float64
	best := ""
	for _, c := range chars {
		totalSec += c.Sec
		if c.Level > maxLv {
			maxLv, best = c.Level, c.Name
		}
		if c.Level <= 15 {
			low++
		}
		t.Rows = append(t.Rows, []string{fmt.Sprint(c.Slot + 1), c.Name, fmt.Sprint(c.Level), fmtHours(c.Sec)})
	}
	d.Figs = []Fig{
		{T("Nhân vật"), fmt.Sprint(len(chars)), fmt.Sprintf(T("%d nhân vật dưới cấp 15"), low)},
		{T("Cấp cao nhất"), fmt.Sprint(maxLv), best},
		{T("Giờ trong save"), fmtHours(totalSec), T("cộng tất cả nhân vật")},
	}
	d.Tables = append(d.Tables, t)
	d.Notes = append(d.Notes, T("Số lần chết và boss đã hạ nằm trong vùng dữ liệu nhân vật của save; bản này mới đọc bảng tóm tắt. Mỗi lần bạn chơi, app ghi lại nhân vật nào có giờ chơi tăng."))
	d.Metrics["chars"], d.Metrics["maxLevel"], d.Metrics["lowChars"], d.Metrics["saveHours"] = float64(len(chars)), float64(maxLv), float64(low), totalSec/3600
	d.Text["bestChar"] = best
	return d
}

// ---------- Unreal GVAS scalar reader ----------

func gvasScalar(b []byte, name string) (float64, string, bool) {
	needle := make([]byte, 4+len(name)+1)
	binary.LittleEndian.PutUint32(needle, uint32(len(name)+1))
	copy(needle[4:], name)
	i := bytes.Index(b, needle)
	if i < 0 {
		return 0, "", false
	}
	k := i + len(needle)
	if k+4 > len(b) {
		return 0, "", false
	}
	tl := int(int32(binary.LittleEndian.Uint32(b[k:])))
	if tl <= 0 || tl > 64 || k+4+tl > len(b) {
		return 0, "", false
	}
	typ := string(b[k+4 : k+4+tl-1])
	k += 4 + tl + 8 // + int64 size
	switch typ {
	case "IntProperty":
		if k+5 > len(b) {
			return 0, typ, false
		}
		return float64(int32(binary.LittleEndian.Uint32(b[k+1:]))), typ, true
	case "FloatProperty":
		if k+5 > len(b) {
			return 0, typ, false
		}
		return float64(math.Float32frombits(binary.LittleEndian.Uint32(b[k+1:]))), typ, true
	case "BoolProperty":
		if k+1 > len(b) {
			return 0, typ, false
		}
		return float64(b[k]), typ, true
	}
	return 0, typ, false
}

// ---------- STAR WARS Jedi: Survivor ----------

func adaptJediSurvivor(e *Env, sessions []Session) *Deep {
	files, _ := filepath.Glob(filepath.Join(e.SavedGames, "Respawn", "JediSurvivor", "SaveGame*.sav"))
	if len(files) == 0 {
		return nil
	}
	d := &Deep{Source: T("Save Unreal (GVAS) của Jedi: Survivor"), Metrics: map[string]float64{}, Text: map[string]string{}}
	t := Table{Title: T("Các save"), Cols: []string{"Save", T("Hoàn thành"), T("Điểm kỹ năng"), T("Độ khó (mã)"), T("Lưu lần cuối")}, Num: []bool{false, true, true, true, false}}
	var maxPct float64
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		pctv, _, okp := gvasScalar(b, "PercentComplete")
		sp, _, _ := gvasScalar(b, "SkillPoints")
		diff, _, okd := gvasScalar(b, "Difficulty")
		fi, _ := os.Stat(f)
		ds := T("mặc định")
		if okd {
			ds = fmt.Sprint(int(diff))
			d.Text["difficultyCode"] = ds
		}
		ps := "—"
		if okp {
			ps = fmt.Sprintf("%.0f%%", pctv*100)
			maxPct = math.Max(maxPct, pctv*100)
		}
		t.Rows = append(t.Rows, []string{strings.TrimSuffix(filepath.Base(f), ".sav"), ps, fmt.Sprint(int(sp)), ds, fi.ModTime().Format("02/01/2006")})
	}
	d.Figs = []Fig{{T("Hoàn thành cao nhất"), fmt.Sprintf("%.0f%%", maxPct), T("theo % trong save")}}
	d.Tables = append(d.Tables, t)
	d.Notes = append(d.Notes, T("Độ khó đang hiện theo mã số trong save; tên mức độ sẽ thêm khi đối chiếu được với menu trong game."))
	d.Metrics["maxPct"] = maxPct
	return d
}

// ---------- Hades II ----------

func adaptHades2(e *Env, sessions []Session) *Deep {
	f := newestFile(
		filepath.Join(e.SavedGames, "Hades II", "Profile*.sav"),
		filepath.Join(e.SavedGames, "Hades II", "Profile*.sav.bak"),
		filepath.Join(e.Steam, "userdata", "*", "1145350", "ac", "WinSavedGames", "Hades II", "Profile*.sav"),
	)
	if f == "" || strings.Contains(filepath.Base(f), "_Temp") {
		return nil
	}
	b, err := os.ReadFile(f)
	if err != nil || len(b) < 32 || string(b[:4]) != "SGB1" {
		return nil
	}
	o := 8
	ver := binary.LittleEndian.Uint32(b[o:])
	o += 4 + 8
	l := int(binary.LittleEndian.Uint32(b[o:]))
	o += 4
	if l <= 0 || l > 200 || o+l+4 > len(b) || ver > 100 {
		return nil
	}
	loc := string(b[o : o+l])
	o += l
	runs := binary.LittleEndian.Uint32(b[o:])
	if runs > 100000 {
		return nil
	}
	d := &Deep{Source: T("Header file save Hades II"), Metrics: map[string]float64{"runs": float64(runs)}, Text: map[string]string{}}
	d.Figs = []Fig{{T("Lần xuống Underworld"), fmt.Sprint(runs), T("đếm theo save")}, {T("Đang đứng ở"), strings.TrimPrefix(loc, "Location_"), ""}}
	return d
}

// ---------- save files to watch & back up ----------

func SaveFiles(e *Env, app string) []string {
	var pats []string
	ud := filepath.Join(e.Steam, "userdata", "*", app)
	pats = append(pats,
		filepath.Join(ud, "remote", "*"),
		filepath.Join(ud, "remote", "*", "*"),
		filepath.Join(ud, "remote", "*", "*", "*"),
	)
	docs := func(parts ...string) {
		for _, dd := range e.Documents {
			pats = append(pats, filepath.Join(append([]string{dd}, parts...)...))
		}
	}
	switch app {
	case "1245620":
		pats = append(pats, filepath.Join(e.Roaming, "EldenRing", "*", "ER0000.sl2"))
	case "814380":
		pats = append(pats, filepath.Join(e.Roaming, "Sekiro", "*", "S0000.sl2"))
	case "1774580":
		pats = append(pats, filepath.Join(e.SavedGames, "Respawn", "JediSurvivor", "SaveGame*.sav"))
	case "1145350":
		pats = append(pats, filepath.Join(e.SavedGames, "Hades II", "Profile?.sav"))
	case "1174180":
		docs("Rockstar Games", "Red Dead Redemption 2", "Profiles", "*", "SRDR3*")
	case "3050900":
		pats = append(pats, filepath.Join(e.SavedGames, "Grasshopper Manufacture", "ROMEO IS A DEAD MAN", "SavedGames", "*", "*.sav"))
	case "1659420":
		pats = append(pats, filepath.Join(e.SavedGames, "Uncharted Legacy of Thieves Collection", "users", "*", "*", "saves", "*"))
	case "1850570":
		pats = append(pats, filepath.Join(e.Local, "KojimaProductions", "DeathStrandingDC", "*", "*", "checkpoint.dat"))
	case "3404260":
		pats = append(pats, filepath.Join(e.Local, "Pagoda", "Saved", "SaveGames", "*.sav"))
	case "3751260":
		pats = append(pats, filepath.Join(e.Local, "Dawnwalker", "Saved", "SaveGames", "*.sav"))
	case "2638890":
		docs("CAPCOM", "OnimushaWotS", "*.bin")
	}
	seen := map[string]bool{}
	var out []string
	for _, p := range pats {
		ms, _ := filepath.Glob(p)
		for _, m := range ms {
			low := strings.ToLower(m)
			if seen[low] || strings.HasSuffix(low, ".vdf") || strings.HasSuffix(low, ".png") || strings.HasSuffix(low, ".jpg") || strings.HasSuffix(low, ".log") {
				continue
			}
			if fi, err := os.Stat(m); err == nil && !fi.IsDir() && fi.Size() < 64<<20 {
				seen[low] = true
				out = append(out, m)
			}
		}
	}
	sort.Strings(out)
	return out
}
