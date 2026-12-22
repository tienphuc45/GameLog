package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type Env struct {
	Steam      string
	Libraries  []string
	Roaming    string
	Local      string
	LocalLow   string
	SavedGames string
	Documents  []string
	DataDir    string
	Dev        bool
}

func DevEnv(root, data string) *Env {
	return &Env{
		Steam:      filepath.Join(root, "Steam"),
		Libraries:  []string{filepath.Join(root, "Steam"), filepath.Join(root, "SteamLibrary")},
		Roaming:    filepath.Join(root, "Roaming"),
		Local:      filepath.Join(root, "Local"),
		LocalLow:   filepath.Join(root, "LocalLow"),
		SavedGames: filepath.Join(root, "Saved Games"),
		Documents:  []string{filepath.Join(root, "Documents")},
		DataDir:    data,
		Dev:        true,
	}
}

func (e *Env) RefreshLibraries() {
	if e.Dev {
		return
	}
	e.Libraries = steamLibraries(e.Steam)
}

// steamLibraries is the Steam folder plus every game library Steam lists in libraryfolders.vdf.
func steamLibraries(steam string) []string {
	libs := []string{steam}
	if kv, err := ParseTextVDFFile(filepath.Join(steam, "steamapps", "libraryfolders.vdf")); err == nil {
		root := kv.Map("libraryfolders")
		for _, k := range root.SortedKeys() {
			if m, ok := root[k].(KV); ok {
				if p := m.Str("path"); p != "" {
					libs = append(libs, filepath.Clean(strings.ReplaceAll(p, `\\`, `\`)))
				}
			}
		}
	}
	seen := map[string]bool{}
	var out []string
	for _, l := range libs {
		key := strings.ToLower(filepath.Clean(l))
		if !seen[key] {
			seen[key] = true
			out = append(out, l)
		}
	}
	return out
}

// ---------- installed apps ----------

type App struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	LastPlayed int64   `json:"lastPlayed"`
	SizeGB     float64 `json:"sizeGB"`
	Installed  bool    `json:"installed"`
	InstallDir string  `json:"installDir"`
	Library    string  `json:"library"`
}

// nonGames: tools Steam logs like games. 1182480 is the helper Steam starts together with EA games.
var nonGames = map[string]bool{"1182480": true, "228980": true, "431960": true, "250820": true, "1070560": true, "1391110": true, "1628350": true}

// isShortcutID: programs you added to Steam yourself are logged under a 64-bit id (shortcut id, then 0x02000000).
func isShortcutID(app string) bool {
	n, err := strconv.ParseUint(app, 10, 64)
	return err == nil && n>>32 != 0
}

var reShortcut = regexp.MustCompile(`(?is)\x02appid\x00(.{4})\x01appname\x00([^\x00]*)\x00`)

// shortcutNames reads the names of those programs from every account's shortcuts.vdf (binary).
func shortcutNames(steam string) map[string]string {
	out := map[string]string{}
	fs, _ := filepath.Glob(filepath.Join(steam, "userdata", "*", "config", "shortcuts.vdf"))
	for _, f := range fs {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		parseShortcuts(b, out)
	}
	return out
}

func parseShortcuts(b []byte, out map[string]string) {
	// one byte per rune, so the pattern can match the raw id bytes; the name is turned back afterwards
	r := make([]rune, len(b))
	for i, c := range b {
		r[i] = rune(c)
	}
	for _, m := range reShortcut.FindAllStringSubmatch(string(r), -1) {
		var id uint64
		for i, c := range []rune(m[1]) {
			id |= uint64(byte(c)) << (8 * i)
		}
		var name []byte
		for _, c := range m[2] {
			name = append(name, byte(c))
		}
		if len(name) > 0 {
			out[strconv.FormatUint(id<<32|0x02000000, 10)] = string(name)
		}
	}
}

func LoadApps(e *Env) map[string]*App {
	apps := map[string]*App{}
	for _, lib := range e.Libraries {
		files, _ := filepath.Glob(filepath.Join(lib, "steamapps", "appmanifest_*.acf"))
		for _, f := range files {
			kv, err := ParseTextVDFFile(f)
			if err != nil {
				continue
			}
			st := kv.Map("AppState")
			id := st.Str("appid")
			if id == "" || nonGames[id] {
				continue
			}
			apps[id] = &App{ID: id, Name: st.Str("name"), LastPlayed: st.Int("LastPlayed"),
				SizeGB: float64(st.Int("SizeOnDisk")) / 1e9, Installed: true,
				InstallDir: st.Str("installdir"), Library: lib}
		}
	}
	return apps
}

// ---------- accounts ----------

const steamID64Base = 76561197960265728

type Account struct {
	AccountID string `json:"accountId"`
	Login     string `json:"login"`
	Persona   string `json:"persona"`
	Recent    bool   `json:"recent,omitempty"` // the account Steam used last
}

func LoadAccounts(e *Env) map[string]Account {
	out := map[string]Account{}
	kv, err := ParseTextVDFFile(filepath.Join(e.Steam, "config", "loginusers.vdf"))
	if err != nil {
		return out
	}
	for sid, v := range kv.Map("users") {
		m, ok := v.(KV)
		if !ok {
			continue
		}
		n, err := strconv.ParseUint(sid, 10, 64)
		if err != nil || n < steamID64Base {
			continue
		}
		aid := strconv.FormatUint(n-steamID64Base, 10)
		out[aid] = Account{AccountID: aid, Login: m.Str("AccountName"), Persona: m.Str("PersonaName"), Recent: m.Str("MostRecent") == "1"}
	}
	return out
}

// ---------- achievements & stats ----------

type Achievement struct {
	API      string               `json:"api"`
	Name     string               `json:"name"`
	Desc     string               `json:"desc"`
	Hidden   bool                 `json:"hidden"`
	Cat      string               `json:"cat"`
	Unlocked bool                 `json:"-"` // unlocked on the account (maybe by someone else); not shown
	At       int64                `json:"-"`
	Mine     bool                 `json:"mine"`
	MineAt   int64                `json:"mineAt,omitempty"`
	MineSrc  string               `json:"mineSrc,omitempty"` // time, snapshot, counter, manual
	ByOther  bool                 `json:"byOther,omitempty"` // already unlocked by someone else, so Steam cannot tell you redid it
	ProgStat string               `json:"progStat,omitempty"`
	ProgMax  float64              `json:"progMax,omitempty"`
	Loc      map[string][2]string `json:"-"` // language -> name, desc
}

type StatVal struct {
	Key   string  `json:"key"`
	Label string  `json:"label"`
	Value float64 `json:"value"`
	Max   float64 `json:"max,omitempty"`
	Mine  float64 `json:"mine"` // change seen during your sessions since tracking began
}

type GameStats struct {
	Account      string        `json:"account"`
	AccountID    string        `json:"accountId"`
	AccountsUsed int           `json:"accountsUsed"`
	Total        int           `json:"total"`
	Unlocked     int           `json:"unlocked"`
	Mine         int           `json:"mine"`
	Achievements []Achievement `json:"achievements"`
	Stats        []StatVal     `json:"stats"`
	files        []string
	perAcct      map[string]acctSnap // every account's unlocks and numbers, so sessions compare an account with itself
	statDefs     []StatVal           // every number this game's schema has, with its label (no values)
}

// statsOf is one account's own Steam numbers for the game; nil when that account has no file here.
func (gs *GameStats) statsOf(acct string) []StatVal {
	sn, ok := gs.perAcct[acct]
	if !ok || acct == "" {
		return nil
	}
	var out []StatVal
	for _, d := range gs.statDefs {
		if v, ok := sn.stats[d.Key]; ok {
			d.Value = v
			out = append(out, d)
		}
	}
	return out
}

// lastPlayedAccount is the account that played the game most recently (a running session counts as now).
func lastPlayedAccount(ss []Session, now int64, fallback string) string {
	best, acct := int64(-1), ""
	for _, s := range ss {
		if s.Account == "" {
			continue
		}
		end := s.End
		if s.Live {
			end = now
		}
		if end > best {
			best, acct = end, s.Account
		}
	}
	if acct == "" {
		return fallback
	}
	return acct
}

// acctDisplay is the name shown for an account: its profile name, else its login, else its id.
func acctDisplay(accounts map[string]Account, id string) string {
	if a, ok := accounts[id]; ok {
		if a.Persona != "" {
			return a.Persona
		}
		if a.Login != "" {
			return a.Login
		}
	}
	return id
}

// acctSnap is one account's view of a game's Steam stats.
type acctSnap struct {
	unlocked map[string]bool
	stats    map[string]float64
}

var reDigit = regexp.MustCompile(`\d`)

func classifyAch(name, desc string) string {
	d := strings.ToLower(desc + " ")
	has := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(d, w) {
				return true
			}
		}
		return false
	}
	switch {
	case has("difficulty", "hard mode", "on hard", "grand master", "carnage", "nightmare", "without dying", "no damage", "without taking damage", "deathless", "without being hit", "legend of legends", "master ninja", "permadeath", "ascension"):
		return "kho"
	case has("ending", "complete the game", "complete the story", "finish the game", "credits", "epilogue", "true end", "beat the game", "finish the story"):
		return "ket"
	}
	boss := regexp.MustCompile(`^(defeat|drive off|beat|slay|kill|vanquish|overcome|best) `)
	if boss.MatchString(d) && !reDigit.MatchString(d) && !has("enemies", "foes", "opponents", "times", "enemy", " any ") {
		return "boss"
	}
	switch {
	case has("all ", "every ", "collect", "acquire", "obtain all", "100%", "find all", "unlock all"):
		return "suutam"
	case has("chapter", "mission", "complete '", "complete \"", "story", "act "):
		return "cottruyen"
	case has("side", "quest", "request", "encounter", "myster", "task", "activity", "bounty", "hunt", "favor", "errand"):
		return "phu"
	case reDigit.MatchString(d):
		return "kynang"
	}
	return "khac"
}

func englishOf(m KV) string {
	if s := m.Str("english"); s != "" {
		return s
	}
	for _, k := range m.SortedKeys() {
		if s, ok := m[k].(string); ok && k != "token" && s != "" {
			return s
		}
	}
	return ""
}

func inSessions(t int64, ss []Session) bool {
	for _, s := range ss {
		if t >= s.Start-300 && t <= s.End+300 {
			return true
		}
	}
	return false
}

// LoadGameStats reads the schema and every account's cached stats for one app.
func LoadGameStats(e *Env, app string, sessions []Session, accounts map[string]Account) *GameStats {
	dir := filepath.Join(e.Steam, "appcache", "stats")
	schemaKV, err := ParseBinaryKVFile(filepath.Join(dir, "UserGameStatsSchema_"+app+".bin"))
	if err != nil {
		return nil
	}
	schema := schemaKV.Map(app)
	if len(schema) == 0 {
		for _, v := range schemaKV {
			if m, ok := v.(KV); ok {
				schema = m
			}
		}
	}
	statsDef := schema.Map("stats")

	type achDef struct {
		statID string
		bit    int
		a      Achievement
	}
	var defs []achDef
	progressLabel := map[string]string{}
	progressMax := map[string]float64{}
	type numDef struct{ id, name, disp string }
	var nums []numDef
	for _, sid := range statsDef.SortedKeys() {
		st, ok := statsDef[sid].(KV)
		if !ok {
			continue
		}
		typ := st.Str("type")
		if typ == "4" || typ == "5" || strings.EqualFold(typ, "ACHIEVEMENTS") || strings.EqualFold(typ, "GROUPACHIEVEMENTS") {
			bits := st.Map("bits")
			for _, bk := range bits.SortedKeys() {
				bm, ok := bits[bk].(KV)
				if !ok {
					continue
				}
				bi, _ := strconv.Atoi(bk)
				disp := bm.Map("display")
				name := englishOf(disp.Map("name"))
				desc := englishOf(disp.Map("desc"))
				hidden := disp.Str("hidden") == "1"
				a := Achievement{API: bm.Str("name"), Name: name, Desc: desc, Hidden: hidden, Cat: classifyAch(name, desc), Loc: map[string][2]string{}}
				for lang, key := range map[string]string{"de": "german", "vi": "vietnamese"} {
					if n := disp.Map("name").Str(key); n != "" {
						d := disp.Map("desc").Str(key)
						if d == "" {
							d = desc
						}
						a.Loc[lang] = [2]string{n, d}
					}
				}
				if p := bm.Map("progress"); len(p) > 0 {
					if op := p.Str("value", "operand1"); op != "" {
						mx, _ := strconv.ParseFloat(p.Str("max_val"), 64)
						a.ProgStat, a.ProgMax = op, mx
						if _, dup := progressLabel[op]; !dup {
							progressLabel[op] = desc
							progressMax[op] = mx
						}
					}
				}
				defs = append(defs, achDef{statID: sid, bit: bi, a: a})
			}
			continue
		}
		disp := ""
		if dm, ok := st.Get("display").(KV); ok {
			disp = dm.Str("name")
		}
		nums = append(nums, numDef{id: sid, name: st.Str("name"), disp: disp})
	}

	// every account that has played this app on this PC
	files, _ := filepath.Glob(filepath.Join(dir, "UserGameStats_*_"+app+".bin"))
	type acctData struct {
		id    string
		mtime int64
		cache KV
	}
	var accts []acctData
	for _, f := range files {
		base := filepath.Base(f)
		parts := strings.Split(strings.TrimSuffix(base, ".bin"), "_")
		if len(parts) != 3 {
			continue
		}
		kv, err := ParseBinaryKVFile(f)
		if err != nil {
			continue
		}
		fi, _ := os.Stat(f)
		var mt int64
		if fi != nil {
			mt = fi.ModTime().Unix()
		}
		accts = append(accts, acctData{id: parts[1], mtime: mt, cache: kv.Map("cache")})
	}
	gs := &GameStats{Total: len(defs), AccountsUsed: len(accts), files: files}
	if len(accts) == 0 {
		for _, d := range defs {
			gs.Achievements = append(gs.Achievements, d.a)
		}
		return gs
	}
	sort.Slice(accts, func(i, j int) bool { return accts[i].mtime > accts[j].mtime })
	active := accts[0]
	gs.AccountID = active.id
	if a, ok := accounts[active.id]; ok {
		gs.Account = a.Persona
		if gs.Account == "" {
			gs.Account = a.Login
		}
	}

	unlockAt := func(cache KV, d achDef) (bool, int64) {
		blk := cache.Map(d.statID)
		data := blk.Int("data")
		on := (uint32(data)>>uint(d.bit))&1 == 1
		t := blk.Map("AchievementTimes").Int(strconv.Itoa(d.bit))
		return on, t
	}
	appSessions := make([]Session, 0)
	for _, s := range sessions {
		if s.App == app {
			appSessions = append(appSessions, s)
		}
	}
	for _, d := range defs {
		a := d.a
		a.Unlocked, a.At = unlockAt(active.cache, d)
		// yours = unlocked (on any account) at a moment you were playing this game here
		for _, ac := range accts {
			if on, t := unlockAt(ac.cache, d); on && t > 0 && inSessions(t, appSessions) {
				a.Mine, a.MineAt, a.MineSrc = true, t, "time"
				break
			}
		}
		a.ByOther = a.Unlocked && !a.Mine
		if a.Unlocked {
			gs.Unlocked++
		}
		if a.Mine {
			gs.Mine++
		}
		gs.Achievements = append(gs.Achievements, a)
	}
	numVal := func(cache KV, id string) (float64, bool) {
		blk := cache.Map(id)
		if _, has := blk["data"]; !has {
			return 0, false
		}
		if f, ok := blk["data"].(float64); ok {
			return f, true
		}
		return float64(blk.Int("data")), true
	}
	gs.perAcct = map[string]acctSnap{}
	for _, ac := range accts {
		snap := acctSnap{unlocked: map[string]bool{}, stats: map[string]float64{}}
		for _, d := range defs {
			if on, _ := unlockAt(ac.cache, d); on {
				snap.unlocked[d.a.API] = true
			}
		}
		for _, n := range nums {
			if v, ok := numVal(ac.cache, n.id); ok {
				snap.stats[n.name] = v
			}
		}
		gs.perAcct[ac.id] = snap
	}
	labels := statLabelsVI[app]
	for _, n := range nums {
		label := T(labels[n.name])
		if label == "" {
			label = progressLabel[n.name]
		}
		if label == "" {
			label = n.disp
		}
		if label == "" {
			label = n.name
		}
		def := StatVal{Key: n.name, Label: label, Max: progressMax[n.name]}
		gs.statDefs = append(gs.statDefs, def)
		if v, ok := numVal(active.cache, n.id); ok {
			def.Value = v
			gs.Stats = append(gs.Stats, def)
		}
	}
	return gs
}

// Vietnamese labels for named Steam stats worth reading.
var statLabelsVI = map[string]map[string]string{
	"2515020": { // FINAL FANTASY XVI
		"DeadlyKill":                "Kết liễu (Punish)",
		"LBMonsterSubjugationCount": "Hạ quái khi bán hóa Eikon",
		"PhoenixTechnique1Count":    "Phoenix: Shift Strike/Shot",
		"RamuhTechnique2Count":      "Ramuh: cầu sét Blind Justice",
		"TitanTechnique2Count":      "Titan: đỡ đòn Titanic Block",
		"BahamutTechnique2Count":    "Bahamut: trúng Megaflare",
		"ShivaTechnique1Count":      "Shiva: né hoàn hảo Cold Snap",
		"OdinTechnique1Count":       "Odin: Zantetsuken cấp 2+",
		"GarudaTechnique3Count":     "Garuda: kỹ năng 3",
		"JustShootCount":            "Bắn chuẩn thời điểm",
		"DiscoveryProgress":         "Khu vực đã khám phá",
		"CollectionCount":           "Đồ sưu tầm (curiosities)",
		"FameCount":                 "Phần thưởng từ người bảo trợ",
		"LetterCount":               "Thư đã đọc",
		"DrinkTreatedGils":          "Gil tiêu ở quán Tub & Crown",
		"TorgalContactedCount":      "Số lần vuốt ve Torgal",
		"MemorandumLevel":           "Cấp ghi chép",
		"CraftCount":                "Đồ đã chế tạo",
		"BearerRescueQuest":         "Nhiệm vụ cứu Bearer",
		"ToolsQuest":                "Nhiệm vụ công cụ",
		"SmobSlain":                 "Quái truy nã đã hạ",
	},
	"1850570": { // DEATH STRANDING
		"MailOpenCount":          "Thư đã đọc",
		"sMissionClearCount":     "Đơn hàng tiêu chuẩn đã xong",
		"sMissionLegendCount":    "Đơn hạng Legend",
		"sMissionExLegendCount":  "Đơn hạng Legend of Legends",
		"BuildedCount":           "Loại công trình đã xây",
		"DocumentOpenCount":      "Bài phỏng vấn đã đọc",
		"HighestPorterGrade":     "Điểm porter cao nhất (thang của game)",
		"DeliveredBaggageNum":    "Kiện hàng đã giao",
		"DeliveredBaggageWeight": "Khối lượng đã giao (kg)",
		"MigrationLength":        "Quãng đường xa nhất 1 đơn (km)",
		"MaxBuildedCount":        "Công trình nâng cấp tối đa",
		"FabricatedCount":        "Vũ khí/đồ đã chế tạo",
		"UnlockTrophyCount":      "Achievement đã mở (trong game)",
	},
	"3097560": { // Liar's Bar
		"DECK_LIARS_CAUGHT":          "Deck: bắt đúng kẻ nói dối",
		"DECK_TRUTHS_ACCUSED":        "Deck: bị buộc tội oan",
		"DECK_FIRST_BULLET_DEATHS":   "Deck: chết ngay phát đạn đầu",
		"DECK_DEVIL_CARDS":           "Deck: dùng lá Devil thành công",
		"DECK_DEVIL_DEALS":           "Deck: thắng Devil's Deal",
		"POKER_ALL_IN_WINS":          "Poker: thắng khi all-in",
		"POKER_GOD_SAVES":            "Poker: được 'Chúa cứu'",
		"DICE_LIARS_CAUGHT":          "Dice: bắt đúng kẻ nói dối",
		"DICE_TRUTHS_ACCUSED":        "Dice: bị buộc tội oan",
		"DICE_SPOT_ONS":              "Dice: gọi Spot On đúng",
		"SLOTS_EXECUTIONS":           "Slots: xử tử người khác",
		"SLOTS_DEATH_SPINS_SURVIVED": "Slots: sống sót vòng quay tử thần",
		"SLOTS_JACKPOTS":             "Slots: trúng jackpot",
	},
	"3050900": { // ROMEO IS A DEAD MAN
		"EnemyDead_EnemyDead":         "Quái đã hạ",
		"WeakPoint_WeakPoint":         "Đánh trúng điểm yếu",
		"Infection_Infection":         "Lây nhiễm",
		"Junk_Junk":                   "Phế liệu nhặt",
		"Emerald_Emerald":             "Emerald",
		"GetBusters_GetBusters":       "Buster nhận được",
		"SummonBusters_SummonBusters": "Lần triệu hồi Buster",
	},
	"3287520": { // NINJA GAIDEN 2 BLACK
		"31Stat_31Stat": "Crystal Skull đã nhặt",
		"32Stat_32Stat": "Combo cao nhất",
		"33Stat_33Stat": "Quái hạ bằng Ryu Hayabusa",
		"34Stat_34Stat": "Quái hạ bằng Ayane",
		"35Stat_35Stat": "Quái hạ bằng Momiji",
		"36Stat_36Stat": "Quái hạ bằng Rachel",
		"40Stat_40Stat": "Tag Mission đã xong",
	},
	"3404260": { // Dead as Disco
		"STAT_020_CANT_TOUCH_THIS":    "Né hoàn hảo",
		"STAT_022_BREAK_A_LEG":        "Phản đòn hoàn hảo",
		"STAT_025_FEELING_THE_FLOW":   "Combo cao nhất",
		"STAT_027_DISCO_STAR":         "Thử thách đã xong",
		"STAT_028_DISCO_LEGEND":       "Thử thách 5 sao",
		"STAT_030_FASHION_ICON":       "Trang phục đã mua",
		"STAT_031_FIXIN_UP_THE_PLACE": "Kỷ vật đã có",
	},
	"3768760": { // 007 First Light
		"Collectibles":         "Tổng đồ sưu tầm",
		"CollectiblesPost":     "Bưu thiếp",
		"CollectiblesIntel":    "Hồ sơ MI6",
		"CollectiblesMementos": "Kỷ vật",
		"CollectiblesCards":    "Lá bài",
		"CollectiblesLegacy":   "Di vật Legacy",
		"TSIM_MissionsDone":    "Nhiệm vụ mô phỏng đã xong",
		"TSIM_Level":           "Cấp mô phỏng",
	},
	"3669870": { // CONTROL Resonant
		"STAT_19": "Artifact đã chế tạo",
		"STAT_20": "Nhiệm vụ FBC đã xong",
	},
}

// mostRecentAccount is the account marked MostRecent in loginusers.vdf (fallback when Steam's registry key is empty).
func mostRecentAccount(e *Env) string {
	kv, err := ParseTextVDFFile(filepath.Join(e.Steam, "config", "loginusers.vdf"))
	if err != nil {
		return ""
	}
	for sid, v := range kv.Map("users") {
		m, ok := v.(KV)
		if !ok || m.Str("MostRecent") != "1" {
			continue
		}
		if n, err := strconv.ParseUint(sid, 10, 64); err == nil && n >= steamID64Base {
			return strconv.FormatUint(n-steamID64Base, 10)
		}
	}
	return ""
}
