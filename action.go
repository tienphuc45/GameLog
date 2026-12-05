package main

import (
	"fmt"
	"sort"
	"strings"
)

// ---------- manual entries ----------

type ManualEntry struct {
	ID    string `json:"id"`
	App   string `json:"app"`
	At    int64  `json:"at"`
	Kind  string `json:"kind"`
	Name  string `json:"name,omitempty"` // boss, ending, difficulty…
	Count int    `json:"count"`
	Note  string `json:"note,omitempty"`
}

var ManualKinds = []NameVal2{
	{"death_road", "Chết dọc đường"}, {"death_boss", "Chết vì boss"}, {"death_training", "Chết ở sân tập"},
	{"issen", "Issen"}, {"parry_normal", "Parry/Deflect quái thường"}, {"parry_boss", "Parry/Deflect boss"},
	{"heal", "Hồi máu"}, {"boss_defeated", "Hạ boss"}, {"ending", "Đạt ending"}, {"difficulty", "Độ khó đang chơi"},
	{"costume", "Mở trang phục"}, {"weapon", "Mở vũ khí / kiếm"}, {"quest_main", "Xong nhiệm vụ chính"},
	{"quest_side", "Xong nhiệm vụ phụ"}, {"quest_hidden", "Mở quest ẩn"}, {"item_hidden", "Nhặt item ẩn"}, {"note", "Ghi chú"},
}

type NameVal2 struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

func kindLabel(k string) string {
	for _, m := range ManualKinds {
		if m.Key == k {
			return T(m.Label)
		}
	}
	return k
}

// ---------- action / boss-rush stat template ----------

type ActionField struct {
	Key    string    `json:"key"`
	Group  string    `json:"group"`
	Label  string    `json:"label"`
	Value  string    `json:"value"`
	Source string    `json:"source"` // save, achievement, manual, none
	Note   string    `json:"note,omitempty"`
	Detail []NameVal `json:"detail,omitempty"`
	num    float64
	has    bool
}

var actionFields = []struct{ key, group, label string }{
	{"deaths_total", "Tử vong", "Tổng số lần chết"},
	{"deaths_road", "Tử vong", "Chết dọc đường"},
	{"deaths_boss", "Tử vong", "Chết vì boss"},
	{"deaths_by_boss", "Tử vong", "Từng boss chết bao nhiêu lần"},
	{"deaths_training", "Tử vong", "Chết ở sân tập"},
	{"issen", "Kỹ năng chiến đấu", "Issen"},
	{"parry_normal", "Kỹ năng chiến đấu", "Parry/Deflect quái thường"},
	{"parry_boss", "Kỹ năng chiến đấu", "Parry/Deflect boss"},
	{"heals", "Kỹ năng chiến đấu", "Số lần hồi máu"},
	{"difficulty", "Tiến độ & mở khóa", "Độ khó đang chơi"},
	{"bosses", "Tiến độ & mở khóa", "Boss đã hạ"},
	{"endings", "Tiến độ & mở khóa", "Ending đã đạt"},
	{"costumes", "Tiến độ & mở khóa", "Trang phục"},
	{"weapons", "Tiến độ & mở khóa", "Vũ khí / kiếm"},
	{"quests_main", "Tiến độ & mở khóa", "Nhiệm vụ chính"},
	{"quests_side", "Tiến độ & mở khóa", "Nhiệm vụ phụ"},
	{"quests_hidden", "Tiến độ & mở khóa", "Quest ẩn"},
	{"items_hidden", "Tiến độ & mở khóa", "Item ẩn"},
}

var actionGenres = map[string]bool{"Hack & slash": true, "Soulslike": true, "Hành động": true, "Roguelike": true}

func showsActionTemplate(app string, deep *Deep, manual []ManualEntry) bool {
	if actionGenres[genreOf[app]] || len(manual) > 0 {
		return true
	}
	return deep != nil && deep.Metrics["deaths"] > 0
}

// BuildActionStats fills the template from save data first, then your manual notes, then your achievements.
// Anything it cannot back with real data says so.
func BuildActionStats(app string, deep *Deep, gs *GameStats, manual []ManualEntry) []ActionField {
	f := map[string]*ActionField{}
	for _, d := range actionFields {
		f[d.key] = &ActionField{Key: d.key, Group: T(d.group), Label: T(d.label)}
	}
	set := func(k, src string, v float64, text string) {
		x := f[k]
		if x.has {
			return
		}
		x.has, x.num, x.Source = true, v, src
		if text != "" {
			x.Value = text
		} else {
			x.Value = trimNum(v)
		}
	}

	// 1) save file
	if deep != nil && deep.Metrics != nil {
		m := deep.Metrics
		if m["deaths"] > 0 {
			set("deaths_total", "save", m["deaths"], "")
			set("deaths_boss", "save", m["bossDeaths"], "")
			set("deaths_road", "save", m["eliteDeaths"]+m["normalDeaths"], "")
			f["deaths_road"].Note = fmt.Sprintf(T("elite %.0f, quái thường %.0f"), m["eliteDeaths"], m["normalDeaths"])
			if len(deep.Killers) > 0 {
				x := f["deaths_by_boss"]
				x.has, x.Source, x.Detail = true, "save", deep.Killers
				x.Value = fmt.Sprintf("%d boss", len(deep.Killers))
			}
		}
		if m["bossWins"] > 0 {
			set("bosses", "save", m["bossWins"], fmt.Sprintf(T("%.0f lần thắng boss"), m["bossWins"]))
		}
		if _, ok := m["maxAsc"]; ok && app == "2868840" {
			set("difficulty", "save", m["maxAsc"], fmt.Sprintf(T("Ascension cao nhất %.0f"), m["maxAsc"]))
		}
		if c := deep.Text["difficultyCode"]; c != "" {
			set("difficulty", "save", 0, T("mã ")+c+T(" (chưa rõ tên mức)"))
		}
	}

	// 2) your manual notes
	if len(manual) > 0 {
		sum := map[string]float64{}
		names := map[string][]string{}
		byBoss := map[string]float64{}
		for _, e := range manual {
			c := float64(e.Count)
			if c <= 0 {
				c = 1
			}
			sum[e.Kind] += c
			if e.Name != "" {
				names[e.Kind] = append(names[e.Kind], e.Name)
			}
			if e.Kind == "death_boss" && e.Name != "" {
				byBoss[e.Name] += c
			}
		}
		mk := func(k, kind string) {
			if v := sum[kind]; v > 0 {
				set(k, "manual", v, "")
			}
		}
		if t := sum["death_road"] + sum["death_boss"] + sum["death_training"]; t > 0 {
			set("deaths_total", "manual", t, "")
		}
		mk("deaths_road", "death_road")
		mk("deaths_boss", "death_boss")
		mk("deaths_training", "death_training")
		if app == "2638890" { // Issen exists only in Onimusha: Way of the Sword
			mk("issen", "issen")
		}
		mk("parry_normal", "parry_normal")
		mk("parry_boss", "parry_boss")
		mk("heals", "heal")
		if len(byBoss) > 0 && !f["deaths_by_boss"].has {
			x := f["deaths_by_boss"]
			x.has, x.Source = true, "manual"
			for k, v := range byBoss {
				x.Detail = append(x.Detail, NameVal{Name: k, Value: v})
			}
			sort.Slice(x.Detail, func(i, j int) bool { return x.Detail[i].Value > x.Detail[j].Value })
			x.Value = fmt.Sprintf("%d boss", len(byBoss))
		}
		if v := sum["boss_defeated"]; v > 0 {
			set("bosses", "manual", v, fmt.Sprintf("%.0f: %s", v, strings.Join(capList(uniq(names["boss_defeated"]), 4), ", ")))
		}
		if v := sum["ending"]; v > 0 {
			set("endings", "manual", v, strings.Join(uniq(names["ending"]), ", "))
		}
		if n := names["difficulty"]; len(n) > 0 {
			set("difficulty", "manual", 0, n[len(n)-1])
		}
		mk("costumes", "costume")
		mk("weapons", "weapon")
		mk("quests_main", "quest_main")
		mk("quests_side", "quest_side")
		mk("quests_hidden", "quest_hidden")
		mk("items_hidden", "item_hidden")
	}

	// 3) achievements you unlocked
	if gs != nil && gs.Total > 0 {
		type grp struct {
			mine, total int
			names       []string
		}
		g := map[string]*grp{}
		bump := func(k string, a Achievement) {
			if g[k] == nil {
				g[k] = &grp{}
			}
			g[k].total++
			if a.Mine {
				g[k].mine++
				g[k].names = append(g[k].names, a.Name)
			}
		}
		for _, a := range gs.Achievements {
			d := strings.ToLower(a.Desc + " " + a.Name)
			switch {
			case a.Cat == "boss":
				bump("bosses", a)
			case a.Cat == "ket":
				bump("endings", a)
			}
			if strings.Contains(d, "costume") || strings.Contains(d, "outfit") || strings.Contains(d, "attire") || strings.Contains(d, "skin") {
				bump("costumes", a)
			}
			if strings.Contains(d, "weapon") || strings.Contains(d, "sword") || strings.Contains(d, "armament") || strings.Contains(d, "blade") {
				bump("weapons", a)
			}
			if a.Cat == "phu" {
				bump("quests_side", a)
			}
			if a.Cat == "cottruyen" {
				bump("quests_main", a)
			}
		}
		for k, x := range g {
			if f[k].has {
				continue
			}
			val := fmt.Sprintf(T("%d/%d achievement của bạn"), x.mine, x.total)
			set(k, "achievement", float64(x.mine), val)
			if k == "bosses" {
				for _, n := range x.names {
					f[k].Detail = append(f[k].Detail, NameVal{Name: n, Value: 1})
				}
			}
		}
	}

	var out []ActionField
	for _, d := range actionFields {
		x := f[d.key]
		if !x.has {
			x.Source, x.Value = "none", T("Không có dữ liệu trong file save")
		}
		out = append(out, *x)
	}
	return out
}

func actionNum(fs []ActionField, key string) (float64, bool) {
	for _, f := range fs {
		if f.Key == key && f.has {
			return f.num, true
		}
	}
	return 0, false
}

// localKinds is ManualKinds in the current language.
func localKinds() []NameVal2 {
	out := make([]NameVal2, len(ManualKinds))
	for i, k := range ManualKinds {
		out[i] = NameVal2{k.Key, T(k.Label)}
	}
	return out
}
