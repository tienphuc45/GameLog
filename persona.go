package main

import (
	"fmt"
	"sort"
	"strings"
)

type PersonaAxis struct {
	Key      string   `json:"key"`
	Name     string   `json:"name"`
	Score    float64  `json:"score"`
	HasData  bool     `json:"hasData"`
	Evidence []string `json:"evidence"`
}

type Persona struct {
	Name     string        `json:"name"`
	Axes     []PersonaAxis `json:"axes"`
	Evidence []string      `json:"evidence"`
}

var axisNames = []struct{ key, name string }{
	{"skill", "Lão làng / Kỹ thuật cao"},
	{"risk", "Nghiện mạo hiểm"},
	{"safe", "Chiến thuật an toàn"},
	{"complete", "Thợ săn 100%"},
	{"grit", "Kiên trì vượt khó"},
}

type PersonaInput struct {
	CoveredHours float64 // hours of play on days you wrote manual notes
	App          string
	Play         PlayStats
	GS           *GameStats
	Deep         *Deep
	Action       []ActionField
	Manual       []ManualEntry
}

// BuildPersona scores five play styles only from numbers that exist; an axis with no data stays empty.
func BuildPersona(in PersonaInput) Persona {
	ax := map[string]*PersonaAxis{}
	for _, a := range axisNames {
		ax[a.key] = &PersonaAxis{Key: a.key, Name: T(a.name)}
	}
	give := func(k string, pts float64, ev string) {
		a := ax[k]
		a.HasData = true
		a.Score += pts
		if ev != "" {
			a.Evidence = append(a.Evidence, ev)
		}
	}
	hours := in.Play.Hours
	// numbers you typed in only cover the days you typed them; rate them against those days
	rateHours := func(key string) float64 {
		for _, f := range in.Action {
			if f.Key == key && f.Source == "manual" && in.CoveredHours > 0 {
				return in.CoveredHours
			}
		}
		return hours
	}
	deaths, hasDeaths := actionNum(in.Action, "deaths_total")
	bossDeaths, _ := actionNum(in.Action, "deaths_boss")
	issen, hasIssen := actionNum(in.Action, "issen")
	pn, hasPN := actionNum(in.Action, "parry_normal")
	pb, hasPB := actionNum(in.Action, "parry_boss")
	risky := issen + pn + pb
	hasRisky := hasIssen || hasPN || hasPB

	// --- skill ---
	if gs := in.GS; gs != nil {
		var hard []string
		for _, a := range gs.Achievements {
			if a.Mine && a.Cat == "kho" {
				hard = append(hard, a.Name)
			}
		}
		if len(hard) > 0 {
			give("skill", 50, fmt.Sprintf(T("Mở %d achievement độ khó cao (%s)"), len(hard), strings.Join(capList(hard, 2), ", ")))
		}
	}
	if dh := rateHours("deaths_total"); hasDeaths && dh >= 0.5 {
		dph := deaths / dh
		switch {
		case dph < 0.5:
			give("skill", 40, fmt.Sprintf(T("Chỉ %.1f lần chết mỗi giờ"), dph))
		case dph < 1.5:
			give("skill", 25, fmt.Sprintf(T("%.1f lần chết mỗi giờ"), dph))
		default:
			give("skill", 0, fmt.Sprintf(T("%.1f lần chết mỗi giờ"), dph))
		}
	}
	if d := in.Deep; d != nil && d.Metrics != nil {
		m := d.Metrics
		if m["runs"] >= 5 {
			wr := m["wins"] / m["runs"]
			switch {
			case wr >= 0.3:
				give("skill", 50, fmt.Sprintf(T("Thắng %.0f%% số run"), wr*100))
			case wr > 0:
				give("skill", 20, fmt.Sprintf(T("Thắng %.0f/%.0f run"), m["wins"], m["runs"]))
			default:
				give("skill", 0, fmt.Sprintf(T("0/%.0f run thắng"), m["runs"]))
			}
			if m["maxAsc"] >= 5 {
				give("skill", 30, fmt.Sprintf(T("Lên Ascension %.0f"), m["maxAsc"]))
			}
		}
		if m["maxLevel"] >= 120 {
			give("skill", 20, fmt.Sprintf(T("Nhân vật cấp %.0f"), m["maxLevel"]))
		}
	}

	// --- risk ---
	// hours the Issen/parry numbers cover: whichever of the three kinds actually has data
	rh := 0.0
	for _, k := range []struct {
		key string
		has bool
	}{{"issen", hasIssen}, {"parry_normal", hasPN}, {"parry_boss", hasPB}} {
		if k.has {
			if h := rateHours(k.key); h > rh {
				rh = h
			}
		}
	}
	if hasRisky && rh >= 0.25 {
		rph := risky / rh
		switch {
		case rph >= 20:
			give("risk", 80, fmt.Sprintf(T("%.0f lần Issen/parry mỗi giờ"), rph))
		case rph >= 8:
			give("risk", 55, fmt.Sprintf(T("%.0f lần Issen/parry mỗi giờ"), rph))
		case rph > 0:
			give("risk", 30, fmt.Sprintf(T("%.1f lần Issen/parry mỗi giờ"), rph))
		}
		if hasDeaths && deaths > 0 && rph >= 8 {
			give("risk", 10, fmt.Sprintf(T("Vẫn liều dù đã chết %.0f lần"), deaths))
		}
		if rph < 3 && rh >= 2 {
			give("safe", 40, fmt.Sprintf(T("Ít dùng đòn liều (%.1f lần/giờ)"), rph))
		}
	}
	if gs := in.GS; gs != nil {
		var style []string
		for _, a := range gs.Achievements {
			ld := strings.ToLower(a.Desc)
			if a.Mine && (strings.Contains(ld, "issen") || strings.Contains(ld, "parry") || strings.Contains(ld, "deflect") || strings.Contains(ld, "perfect")) {
				style = append(style, a.Name)
			}
		}
		if len(style) > 0 {
			give("risk", 20, T("Achievement kỹ năng liều: ")+strings.Join(capList(style, 2), ", "))
		}
	}
	// stats that mean risky timing in specific games
	if gs := in.GS; gs != nil && hours >= 0.5 {
		for _, s := range gs.Stats {
			if s.Mine > 0 && (strings.Contains(s.Key, "CANT_TOUCH") || strings.Contains(s.Key, "BREAK_A_LEG") || strings.Contains(s.Key, "Shiva")) {
				give("risk", 15, fmt.Sprintf(T("+%.0f %s trong lúc bạn chơi"), s.Mine, strings.ToLower(s.Label)))
			}
		}
	}

	// --- safe ---
	for _, e := range in.Manual {
		if e.Kind == "difficulty" {
			n := strings.ToLower(e.Name)
			if strings.Contains(n, "dễ") || strings.Contains(n, "leicht") || strings.Contains(n, "easy") || strings.Contains(n, "story") || strings.Contains(n, "casual") || strings.Contains(n, "thường") || strings.Contains(n, "normal") {
				give("safe", 60, T("Chọn độ khó: ")+e.Name)
			} else if strings.Contains(n, "khó") || strings.Contains(n, "schwer") || strings.Contains(n, "hard") || strings.Contains(n, "carnage") || strings.Contains(n, "master") {
				give("skill", 40, T("Chọn độ khó: ")+e.Name)
			}
		}
	}
	if d := in.Deep; d != nil && d.Metrics != nil && d.Metrics["abandoned"] >= 5 {
		give("safe", 15, fmt.Sprintf(T("Bỏ %.0f run khi thấy bất lợi"), d.Metrics["abandoned"]))
	}

	// --- completionist ---
	if gs := in.GS; gs != nil && gs.Total > 0 && in.Play.Sessions > 0 {
		pctMine := float64(gs.Mine) / float64(gs.Total) * 100
		var coll int
		for _, a := range gs.Achievements {
			if a.Mine && a.Cat == "suutam" {
				coll++
			}
		}
		give("complete", pctMine, fmt.Sprintf(T("%d/%d achievement là của bạn"), gs.Mine, gs.Total))
		if coll >= 2 {
			give("complete", 15, fmt.Sprintf(T("%d achievement kiểu gom đủ"), coll))
		}
	}
	if d := in.Deep; d != nil && d.Metrics != nil && d.Metrics["maxPct"] >= 90 {
		give("complete", 30, fmt.Sprintf(T("Save hoàn thành %.0f%%"), d.Metrics["maxPct"]))
	}
	for _, k := range []string{"quests_hidden", "items_hidden"} {
		if v, ok := actionNum(in.Action, k); ok && v > 0 {
			give("complete", 10, fmt.Sprintf(T("Mở %.0f %s"), v, strings.ToLower(fieldLabel(k))))
		}
	}

	// --- grit ---
	if bossDeaths >= 50 {
		give("grit", 80, fmt.Sprintf(T("Chết %.0f lần trước boss mà vẫn chơi tiếp"), bossDeaths))
	} else if bossDeaths >= 20 {
		give("grit", 60, fmt.Sprintf(T("Chết %.0f lần trước boss"), bossDeaths))
	} else if bossDeaths > 0 {
		give("grit", 25, fmt.Sprintf(T("Chết %.0f lần trước boss"), bossDeaths))
	}
	if d := in.Deep; d != nil && d.Metrics != nil && d.Metrics["runs"] >= 30 && d.Metrics["wins"] == 0 {
		give("grit", 20, fmt.Sprintf(T("%.0f run chưa thắng vẫn quay lại"), d.Metrics["runs"]))
	}
	if v, ok := actionNum(in.Action, "bosses"); ok && v > 0 && bossDeaths >= 10 {
		give("grit", 15, T("Chết nhiều nhưng vẫn hạ được boss"))
	}
	if in.Play.Sessions >= 15 && in.Play.DaysActive >= 10 {
		give("grit", 10, fmt.Sprintf(T("Quay lại %d ngày khác nhau"), in.Play.DaysActive))
	}

	var axes []PersonaAxis
	for _, a := range axisNames {
		x := ax[a.key]
		if x.Score > 100 {
			x.Score = 100
		}
		if x.Score < 0 {
			x.Score = 0
		}
		axes = append(axes, *x)
	}
	p := Persona{Axes: axes}
	ranked := append([]PersonaAxis{}, axes...)
	sort.SliceStable(ranked, func(i, j int) bool { return ranked[i].Score > ranked[j].Score })
	if len(ranked) > 0 && ranked[0].HasData && ranked[0].Score >= 35 {
		p.Name = ranked[0].Name
		p.Evidence = ranked[0].Evidence
	} else {
		p.Name = T("Chưa rõ phong cách")
		p.Evidence = []string{T("Chưa có đủ số liệu về cách chiến đấu. Nhập tay vài phiên hoặc chờ đọc được save.")}
	}
	return p
}

func fieldLabel(k string) string {
	for _, d := range actionFields {
		if d.key == k {
			return T(d.label)
		}
	}
	return k
}
