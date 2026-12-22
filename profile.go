package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

type Trait struct {
	Label  string `json:"label"`
	Reason string `json:"reason"`
	Tone   string `json:"tone"` // up, down, flat
}

type Profile struct {
	Title   string   `json:"title"`
	Summary string   `json:"summary"`
	Traits  []Trait  `json:"traits"`
	Basis   []string `json:"basis"`
	Missing string   `json:"missing,omitempty"`
}

type PlayStats struct {
	Hours      float64 `json:"hours"`
	Sessions   int     `json:"sessions"`
	AvgMin     float64 `json:"avgMin"`
	LongestMin float64 `json:"longestMin"`
	NightShare float64 `json:"nightShare"`
	First      int64   `json:"first"`
	Last       int64   `json:"last"`
	DaysActive int     `json:"daysActive"`
	Live       bool    `json:"live"`
	FrontLoad  float64 `json:"frontLoad"` // share of hours in the first 7 days
	Streak     int     `json:"streak"`    // longest run of consecutive days played
	CurStreak  int     `json:"curStreak"` // run ending today or yesterday
	MonthHours float64 `json:"monthHours"`
}

func ComputePlay(ss []Session) PlayStats {
	var p PlayStats
	days := map[string]bool{}
	night := 0
	for _, s := range ss {
		m := s.Minutes()
		p.Hours += m / 60
		p.Sessions++
		if m > p.LongestMin {
			p.LongestMin = m
		}
		if p.First == 0 || s.Start < p.First {
			p.First = s.Start
		}
		if s.End > p.Last {
			p.Last = s.End
		}
		t := time.Unix(s.Start, 0)
		days[t.Format("2006-01-02")] = true
		if h := t.Hour(); h >= 22 || h < 4 {
			night++
		}
		if s.Live {
			p.Live = true
		}
	}
	if p.Hours > 0 {
		var early float64
		for _, s := range ss {
			if s.Start < p.First+7*86400 {
				early += s.Minutes() / 60
			}
		}
		p.FrontLoad = early / p.Hours
	}
	if p.Sessions > 0 {
		p.AvgMin = p.Hours * 60 / float64(p.Sessions)
		p.NightShare = float64(night) / float64(p.Sessions)
	}
	p.DaysActive = len(days)
	var keys []string
	for k := range days {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	run := 0
	var prev time.Time
	for _, k := range keys {
		d, _ := time.ParseInLocation("2006-01-02", k, time.Local)
		if !prev.IsZero() && d.Sub(prev) <= 25*time.Hour {
			run++
		} else {
			run = 1
		}
		if run > p.Streak {
			p.Streak = run
		}
		prev = d
	}
	if len(keys) > 0 {
		today := time.Now().Format("2006-01-02")
		yest := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
		if keys[len(keys)-1] == today || keys[len(keys)-1] == yest {
			p.CurStreak = run
		}
	}
	monthStart := time.Date(time.Now().Year(), time.Now().Month(), 1, 0, 0, 0, 0, time.Local).Unix()
	for _, s := range ss {
		if s.End > monthStart {
			st := s.Start
			if st < monthStart {
				st = monthStart
			}
			p.MonthHours += float64(s.End-st) / 3600
		}
	}
	return p
}

func fmtMin(m float64) string {
	if m < 60 {
		return fmt.Sprintf(T("%.0f phút"), m)
	}
	h := int(m) / 60
	mm := int(m) % 60
	if mm == 0 {
		return fmt.Sprintf(T("%d giờ"), h)
	}
	return fmt.Sprintf("%dh%02d", h, mm)
}

var missingNotes = map[string]string{
	"2638890": "Steam không lưu số lần chết, Issen hay parry của Onimusha. Những số đó nằm trong save đã mã hóa; app đang tự backup save mỗi lần bạn chơi để giai đoạn 2 giải mã và dò.",
	"814380":  "Save Sekiro được backup sau mỗi phiên, nhưng chưa đọc được nội dung (số lần chết, boss).",
	"1174180": "Save RDR2 chưa đọc được; chỉ số đang lấy từ tiến độ achievement của account.",
	"1091500": "Save Cyberpunk nén theo định dạng riêng, chưa đọc.",
	"1850570": "Chỉ số Death Stranding lấy từ Steam của account.",
}

type ProfileInput struct {
	App     string
	Play    PlayStats
	GS      *GameStats
	Deep    *Deep
	Now     time.Time
	StatMap map[string]float64
}

func BuildProfile(in ProfileInput) Profile {
	var pr Profile
	add := func(label, reason, tone string) {
		pr.Traits = append(pr.Traits, Trait{label, reason, tone})
	}
	p := in.Play
	title := ""
	pr.Basis = append(pr.Basis, fmt.Sprintf(T("%d lần chơi trên PC này"), p.Sessions))

	// --- game specific ---
	if d := in.Deep; d != nil && d.Metrics != nil {
		m := d.Metrics
		switch in.App {
		case "2868840":
			pr.Basis = append(pr.Basis, T("lịch sử run trong save"))
			if m["deaths"] > 0 {
				bossShare := m["bossDeaths"] / m["deaths"]
				if bossShare >= 0.4 {
					add(T("Hay gục ở boss"), fmt.Sprintf(T("%.0f/%.0f lần chết là trước boss. Khắc tinh: %s (%.0f lần)."), m["bossDeaths"], m["deaths"], d.Text["topKiller"], m["topKiller"]), "down")
				} else if m["eliteDeaths"]/m["deaths"] >= 0.3 {
					add(T("Vấp ở elite"), fmt.Sprintf(T("%.0f/%.0f lần chết là trước elite."), m["eliteDeaths"], m["deaths"]), "down")
				}
			}
			if m["runs"] >= 15 && m["wins"] == 0 {
				title = T("Lì lợm, chưa phá đảo")
				add(T("Chưa thắng run nào"), fmt.Sprintf(T("%.0f run, 0 lần thắng, vẫn quay lại chơi tiếp."), m["runs"]), "down")
			} else if m["runs"] > 0 && m["wins"]/m["runs"] >= 0.3 {
				title = T("Cao thủ leo tháp")
				add(T("Tỉ lệ thắng cao"), fmt.Sprintf(T("Thắng %.0f/%.0f run."), m["wins"], m["runs"]), "up")
			}
			if m["maxAsc"] == 0 && m["runs"] >= 10 {
				add(T("Chưa đụng Ascension"), T("Toàn bộ run ở độ khó gốc (Ascension 0)."), "flat")
			} else if m["maxAsc"] >= 5 {
				add(T("Ưa thử thách"), fmt.Sprintf(T("Đã lên Ascension %.0f."), m["maxAsc"]), "up")
			}
			if m["charsUsed"] >= 5 {
				add(T("Thử đủ mọi nhân vật"), fmt.Sprintf(T("Chơi cả %.0f nhân vật, nhiều nhất là %s (%.0f run)."), m["charsUsed"], d.Text["favChar"], m["favCharRuns"]), "flat")
			}
			if m["abandoned"] >= 3 {
				add(T("Hay bỏ run giữa chừng"), fmt.Sprintf(T("%.0f run bị bỏ khi chưa chết."), m["abandoned"]), "flat")
			}
		case "1245620":
			pr.Basis = append(pr.Basis, T("bảng nhân vật trong save"))
			if m["lowChars"] >= 2 {
				title = T("Hay tạo nhân vật mới")
				add(T("Tạo rồi bỏ"), fmt.Sprintf(T("%.0f/%.0f nhân vật dừng ở dưới cấp 15."), m["lowChars"], m["chars"]), "flat")
			}
			if m["maxLevel"] > 0 && m["maxLevel"] < 60 {
				add(T("Vẫn ở đầu game"), fmt.Sprintf(T("Nhân vật cao nhất mới cấp %.0f (%s)."), m["maxLevel"], d.Text["bestChar"]), "flat")
			} else if m["maxLevel"] >= 120 {
				add(T("Đi rất sâu"), fmt.Sprintf(T("Nhân vật %s đã cấp %.0f."), d.Text["bestChar"], m["maxLevel"]), "up")
			}
			if p.Hours > 3 && m["saveHours"] > 0 && m["saveHours"] < p.Hours*0.4 {
				add(T("Mở game nhiều hơn chơi"), fmt.Sprintf(T("Steam tính %.0f giờ mở game, save chỉ ghi %.1f giờ trong game."), p.Hours, m["saveHours"]), "flat")
			}
		case "1774580":
			pr.Basis = append(pr.Basis, "save GVAS")
			if m["maxPct"] >= 90 {
				add(T("Gần hoàn thành"), fmt.Sprintf(T("Save cao nhất đạt %.0f%%."), m["maxPct"]), "up")
			}
		case "1145350":
			pr.Basis = append(pr.Basis, "header save")
			if m["runs"] > 0 {
				add(T("Số lần xuống Underworld"), fmt.Sprintf(T("%.0f lần theo save."), m["runs"]), "flat")
			}
		}
	}

	// --- Steam stats with known meaning (account-level) ---
	sm := in.StatMap
	if len(sm) > 0 {
		pr.Basis = append(pr.Basis, T("chỉ số Steam của account"))
	}
	switch in.App {
	case "2515020":
		best, bv := "", 0.0
		for k, lbl := range map[string]string{"PhoenixTechnique1Count": "Phoenix", "RamuhTechnique2Count": "Ramuh", "TitanTechnique2Count": "Titan", "BahamutTechnique2Count": "Bahamut", "ShivaTechnique1Count": "Shiva", "OdinTechnique1Count": "Odin", "GarudaTechnique3Count": "Garuda"} {
			if sm[k] > bv {
				best, bv = lbl, sm[k]
			}
		}
		if best != "" {
			add(T("Eikon tủ: ")+best, fmt.Sprintf(T("Kỹ năng của %s được dùng nhiều nhất (%.0f lần theo bộ đếm)."), best, bv), "flat")
		}
		if sm["DeadlyKill"] >= 10 {
			add(T("Thích kết liễu"), fmt.Sprintf(T("%.0f lần Punish."), sm["DeadlyKill"]), "up")
		}
	case "1850570":
		if sm["DeliveredBaggageNum"] >= 300 {
			title = orStr(title, T("Shipper chăm chỉ"))
			add(T("Giao hàng không nghỉ"), fmt.Sprintf(T("%.0f kiện, %.0f kg hàng đã giao."), sm["DeliveredBaggageNum"], sm["DeliveredBaggageWeight"]), "up")
		}
		if sm["sMissionLegendCount"] >= 20 {
			add(T("Chuẩn Legend"), fmt.Sprintf(T("%.0f đơn đạt hạng Legend."), sm["sMissionLegendCount"]), "up")
		}
	case "3097560":
		lc, ta := sm["DECK_LIARS_CAUGHT"]+sm["DICE_LIARS_CAUGHT"], sm["DECK_TRUTHS_ACCUSED"]+sm["DICE_TRUTHS_ACCUSED"]
		if lc+ta >= 10 {
			if lc >= ta {
				add(T("Bắt bài giỏi"), fmt.Sprintf(T("Bắt đúng %.0f kẻ nói dối, bị nghi oan %.0f lần."), lc, ta), "up")
			} else {
				add(T("Hay bị nghi oan"), fmt.Sprintf(T("Bị buộc tội khi nói thật %.0f lần, bắt đúng %.0f lần."), ta, lc), "flat")
			}
		}
	case "3404260":
		dg, ct := sm["STAT_020_CANT_TOUCH_THIS"], sm["STAT_022_BREAK_A_LEG"]
		if dg+ct >= 20 {
			if dg > ct*2 {
				add(T("Né là chính"), fmt.Sprintf(T("%.0f lần né hoàn hảo, %.0f lần phản đòn."), dg, ct), "flat")
			} else if ct > dg {
				add(T("Thích phản đòn"), fmt.Sprintf(T("%.0f lần phản đòn hoàn hảo, %.0f lần né."), ct, dg), "up")
			}
		}
	case "3287520":
		best, bv := "", 0.0
		for k, lbl := range map[string]string{"33Stat_33Stat": "Ryu", "34Stat_34Stat": "Ayane", "35Stat_35Stat": "Momiji", "36Stat_36Stat": "Rachel"} {
			if sm[k] > bv {
				best, bv = lbl, sm[k]
			}
		}
		if bv > 0 {
			add(T("Ninja tủ: ")+best, fmt.Sprintf(T("%.0f quái đã hạ bằng %s."), bv, best), "flat")
		}
	}

	// --- achievements that are yours ---
	if gs := in.GS; gs != nil && gs.Total > 0 {
		var bosses, hard, coll, style []string
		for _, a := range gs.Achievements {
			if !a.Mine {
				continue
			}
			ld := strings.ToLower(a.Desc)
			switch a.Cat {
			case "boss":
				b := strings.TrimSuffix(a.Desc, ".")
				for _, pre := range []string{"Defeat ", "Drive off ", "Beat ", "Slay ", "an ", "a "} {
					b = strings.TrimPrefix(b, pre)
				}
				bosses = append(bosses, b)
			case "kho":
				hard = append(hard, a.Name)
			case "suutam":
				coll = append(coll, a.Name)
			}
			switch {
			case strings.Contains(ld, "issen"):
				style = append(style, "Issen")
			case strings.Contains(ld, "parry") || strings.Contains(ld, "deflect") || strings.Contains(ld, "counter") || strings.Contains(ld, "perfect dodg"):
				style = append(style, T("phản đòn"))
			case strings.Contains(ld, "assassinat") || strings.Contains(ld, "stealth"):
				style = append(style, T("ám sát"))
			case strings.Contains(ld, "headshot") || strings.Contains(ld, " bow"):
				style = append(style, T("bắn cung"))
			}
		}
		if gs.Mine > 0 {
			pr.Basis = append(pr.Basis, fmt.Sprintf(T("%d achievement của bạn"), gs.Mine))
		}
		if len(bosses) > 0 {
			add(T("Đã hạ boss"), strings.Join(capList(bosses, 6), ", ")+".", "up")
		}
		if len(hard) > 0 {
			title = orStr(title, T("Ưa thử thách"))
			add(T("Mở achievement độ khó cao"), strings.Join(capList(hard, 4), ", ")+".", "up")
		}
		if len(coll) >= 2 {
			add(T("Thợ sưu tầm"), fmt.Sprintf(T("%d achievement kiểu gom đủ: %s."), len(coll), strings.Join(capList(coll, 3), ", ")), "up")
		}
		if len(style) > 0 {
			add(T("Lối đánh: ")+strings.Join(uniq(style), ", "), T("Suy ra từ achievement kỹ năng bạn mở."), "flat")
		}
	}

	// --- how you play ---
	if p.Sessions >= 3 {
		switch {
		case p.AvgMin >= 150:
			title = orStr(title, T("Thợ cày marathon"))
			add(T("Cày marathon"), T("Mỗi lần chơi trung bình ")+fmtMin(p.AvgMin)+".", "flat")
		case p.AvgMin <= 40 && p.Sessions >= 6:
			title = orStr(title, T("Chơi tranh thủ"))
			add(T("Chơi tranh thủ"), T("Mỗi lần chỉ khoảng ")+fmtMin(p.AvgMin)+".", "flat")
		}
		if p.NightShare >= 0.5 {
			add(T("Cú đêm"), fmt.Sprintf(T("%.0f%% số lần chơi bắt đầu từ 22h đến 4h sáng."), p.NightShare*100), "flat")
		}
		if p.DaysActive >= 10 && p.Last-p.First > 30*86400 {
			add(T("Chơi đều đặn"), fmt.Sprintf(T("Mở game vào %d ngày khác nhau."), p.DaysActive), "up")
		}
	}
	if p.Last > 0 && !p.Live && in.Now.Unix()-p.Last > 45*86400 {
		add(T("Đang tạm gác"), T("Lần cuối chơi ")+time.Unix(p.Last, 0).Format("02/01/2006")+".", "flat")
	}
	if title == "" {
		recent := p.Live || (p.Last > 0 && in.Now.Unix()-p.Last < 7*86400)
		switch {
		case p.Sessions == 0:
			title = T("Chưa chơi trên PC này")
		case recent && p.Hours >= 10:
			title = T("Đang nghiện")
		case p.Hours >= 30:
			title = T("Fan cứng")
		case p.FrontLoad >= 0.6 && p.Last-p.First > 14*86400:
			title = T("Cày bung rồi gác")
			add(T("Dồn sức tuần đầu"), fmt.Sprintf(T("%.0f%% số giờ chơi rơi vào 7 ngày đầu."), p.FrontLoad*100), "flat")
		case p.Hours < 2 && p.Sessions <= 4:
			title = T("Thử rồi thôi")
		case p.AvgMin >= 90:
			title = T("Chơi dài hơi")
		default:
			title = T("Chơi thong thả")
		}
	}
	pr.Title = title
	if m := missingNotes[in.App]; m != "" {
		pr.Missing = T(m)
	}
	pr.Summary = fmt.Sprintf(T("%s giờ trên PC, %d lần chơi"), trimFloat(p.Hours), p.Sessions)
	return pr
}

func orStr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func capList(s []string, n int) []string {
	if len(s) <= n {
		return s
	}
	return append(append([]string{}, s[:n]...), fmt.Sprintf(T("và %d nữa"), len(s)-n))
}

func uniq(s []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, x := range s {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

func trimFloat(h float64) string {
	if h < 10 {
		return strings.Replace(fmt.Sprintf("%.1f", h), ".", ",", 1)
	}
	return fmt.Sprintf("%.0f", math.Round(h))
}

// ---------- overall ----------

var genreOf = map[string]string{
	// soulslike
	"814380": "Soulslike", "1245620": "Soulslike", "2358720": "Soulslike", "2680010": "Soulslike", "1448440": "Soulslike", "1627720": "Soulslike",
	// hack & slash / character action
	"2638890": "Hack & slash", "3287520": "Hack & slash", "3050900": "Hack & slash", "3404260": "Hack & slash", "4115450": "Hack & slash",
	"3489700": "Hack & slash", "2322010": "Hack & slash", "1593500": "Hack & slash", "3841510": "Hack & slash", "2373990": "Hack & slash",
	// roguelike
	"2868840": "Roguelike", "1145350": "Roguelike", "1145360": "Roguelike",
	// RPG
	"1903340": "Nhập vai", "1462040": "Nhập vai", "2515020": "Nhập vai", "2344520": "Nhập vai", "3751260": "Nhập vai", "1449110": "Nhập vai",
	// open world
	"1174180": "Thế giới mở", "1091500": "Thế giới mở", "2215430": "Thế giới mở", "1151640": "Thế giới mở", "2420110": "Thế giới mở",
	"812140": "Thế giới mở", "3321460": "Thế giới mở",
	// story
	"1850570": "Cốt truyện", "1659420": "Cốt truyện", "1222140": "Cốt truyện", "1941540": "Cốt truyện",
	// action adventure
	"1774580": "Hành động", "1172380": "Hành động", "3669870": "Hành động", "3768760": "Hành động", "3357650": "Hành động",
	"2483190": "Đua xe", "3097560": "Party",
}

var genreKey = map[string]string{"Soulslike": "souls", "Hack & slash": "hack", "Roguelike": "rogue", "Nhập vai": "rpg", "Thế giới mở": "open",
	"Cốt truyện": "story", "Hành động": "action", "Đua xe": "race", "Party": "party", "Khác": "other"}

type Overall struct {
	Title    string      `json:"title"`
	Traits   []Trait     `json:"traits"`
	Genres   []NameVal   `json:"genres"`
	HourBins [24]float64 `json:"hourBins"`
	WeekBins [7]float64  `json:"weekBins"`
	Hours    float64     `json:"hours"`
	Sessions int         `json:"sessions"`
	Longest  *Session    `json:"longest,omitempty"`
}

type NameVal struct {
	Name  string    `json:"name"`
	Value float64   `json:"value"`
	Key   string    `json:"key,omitempty"`   // genres only: for the icon
	Games []NameVal `json:"games,omitempty"` // genres only: app ID and hours, most played first
}

func BuildOverall(ss []Session, games map[string]bool, names map[string]string) Overall {
	var o Overall
	genre := map[string]float64{}
	byGenre := map[string]map[string]float64{} // genre -> app -> hours, for the per-genre breakdown
	for _, s := range ss {
		if !games[s.App] {
			continue
		}
		h := s.Minutes() / 60
		o.Hours += h
		o.Sessions++
		g := genreOf[s.App]
		if g == "" {
			g = "Khác"
		}
		genre[g] += h
		if byGenre[g] == nil {
			byGenre[g] = map[string]float64{}
		}
		byGenre[g][s.App] += h
		// spread minutes across hour-of-day bins
		for t := s.Start; t < s.End; t += 600 {
			lt := time.Unix(t, 0)
			o.HourBins[lt.Hour()] += 10.0 / 60
		}
		o.WeekBins[(int(time.Unix(s.Start, 0).Weekday())+6)%7] += h
		if s.End-s.Start < 10*3600 && (o.Longest == nil || s.End-s.Start > o.Longest.End-o.Longest.Start) {
			cp := s
			o.Longest = &cp
		}
	}
	for k, v := range genre {
		nv := NameVal{Name: k, Value: v}
		for app, h := range byGenre[k] {
			nv.Games = append(nv.Games, NameVal{Name: app, Value: h})
		}
		sort.Slice(nv.Games, func(i, j int) bool {
			if nv.Games[i].Value != nv.Games[j].Value {
				return nv.Games[i].Value > nv.Games[j].Value
			}
			return nv.Games[i].Name < nv.Games[j].Name
		})
		o.Genres = append(o.Genres, nv)
	}
	sort.Slice(o.Genres, func(i, j int) bool { return o.Genres[i].Value > o.Genres[j].Value })
	o.Genres = localGenres(o.Genres)
	night := 0.0
	for h := 0; h < 24; h++ {
		if h >= 22 || h < 4 {
			night += o.HourBins[h]
		}
	}
	if len(o.Genres) > 0 {
		top := o.Genres[0]
		gname := top.Name
		if lang() == "vi" {
			gname = strings.ToLower(gname)
		}
		o.Title = T("Dân ") + gname
		o.Traits = append(o.Traits, Trait{T("Thể loại chơi nhiều nhất: ") + top.Name, fmt.Sprintf(T("%.0f%% tổng giờ chơi."), top.Value/o.Hours*100), "flat"})
	}
	if o.Hours > 0 && night/o.Hours >= 0.35 {
		o.Title += T(" cày đêm")
		o.Traits = append(o.Traits, Trait{T("Cú đêm"), fmt.Sprintf(T("%.0f%% giờ chơi rơi vào 22h–4h."), night/o.Hours*100), "flat"})
	}
	we := o.WeekBins[5] + o.WeekBins[6]
	if o.Hours > 0 && we/o.Hours >= 0.45 {
		o.Traits = append(o.Traits, Trait{T("Dồn vào cuối tuần"), fmt.Sprintf(T("%.0f%% giờ chơi vào thứ Bảy, Chủ nhật."), we/o.Hours*100), "flat"})
	}
	if o.Longest != nil {
		o.Traits = append(o.Traits, Trait{T("Phiên dài nhất"), fmt.Sprintf(T("%s, %s ngày %s."), names[o.Longest.App], fmtMin(o.Longest.Minutes()), time.Unix(o.Longest.Start, 0).Format("02/01")), "flat"})
	}
	return o
}

// fmtDur is a language-neutral duration (stored inside session data).
func fmtDur(m float64) string {
	if m < 60 {
		return fmt.Sprintf("%.0fm", m)
	}
	return fmt.Sprintf("%dh%02d", int(m)/60, int(m)%60)
}

func demoGenreKey(name string) string {
	for k, v := range genreKey {
		if T(k) == name {
			return v
		}
	}
	return "other"
}

// overall genre names in the current language
func localGenres(gs []NameVal) []NameVal {
	out := make([]NameVal, len(gs))
	for i, g := range gs {
		out[i] = NameVal{Name: T(g.Name), Value: g.Value, Key: genreKey[g.Name], Games: g.Games}
	}
	return out
}
