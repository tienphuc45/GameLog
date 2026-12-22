package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const Version = "2.0"

const schemaVersion = 5

type SaveDir struct {
	Path string `json:"path"`
	Auto bool   `json:"auto"`
}

type SlotView struct {
	Name     string  `json:"name"`
	Hours    float64 `json:"hours"`
	Sessions int     `json:"sessions"`
	Last     int64   `json:"last"`
}

type GameView struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Genre       string        `json:"genre"`
	GenreKey    string        `json:"gk"` // the same in every language, for the icon
	Color       string        `json:"color"`
	Installed   bool          `json:"installed"`
	Play        PlayStats     `json:"play"`
	Stats       *GameStats    `json:"stats,omitempty"`
	Deep        *Deep         `json:"deep,omitempty"`
	Heur        *HeurResult   `json:"heur,omitempty"`
	Action      []ActionField `json:"action,omitempty"`
	Persona     Persona       `json:"persona"`
	Profile     Profile       `json:"profile"`
	Tier        string        `json:"tier"`
	Formats     string        `json:"formats"`
	SaveFiles   int           `json:"saveFiles"`
	SaveDirs    []SaveDir     `json:"saveDirs,omitempty"`
	Slots       []SlotView    `json:"slots,omitempty"`
	Backups     []BackupInfo  `json:"backups,omitempty"`
	BackupCount int           `json:"backupCount"`
	Manual      []ManualEntry `json:"manual,omitempty"`
}

type LiveInfo struct {
	App     string `json:"app"`
	Name    string `json:"name"`
	Start   int64  `json:"start"`
	Account string `json:"account,omitempty"`
	Afk     bool   `json:"afk,omitempty"` // no input for a while: the clock is paused
	Active  int64  `json:"active"`        // seconds counted so far (sleep and AFK left out), as of State.Generated
}

type Config struct {
	SteamPath     string              `json:"steamPath,omitempty"`
	ExtraDocs     []string            `json:"extraDocs,omitempty"`
	SaveDirs      map[string][]string `json:"saveDirs,omitempty"`
	IgnoreDirs    map[string][]string `json:"ignoreDirs,omitempty"`
	Theme         string              `json:"theme,omitempty"`
	Icons         string              `json:"icons,omitempty"` // icon set: menu (empty), colour, plain
	Lang          string              `json:"lang,omitempty"`  // vi, en, de
	Telemetry     bool                `json:"telemetry"`
	AfkEnabled    bool                `json:"afkEnabled"`
	AfkMinutes    int                 `json:"afkMinutes,omitempty"`
	BackupKeep    int                 `json:"backupKeep,omitempty"`
	BackupMaxMB   int                 `json:"backupMaxMB,omitempty"`
	MainAccount   string              `json:"mainAccount"`
	RemoteEnabled bool                `json:"remoteEnabled"`       // phone access (LAN / Tailscale) with a PIN
	RemotePIN     string              `json:"remotePin,omitempty"` // your own account (login, profile name or id): its games are not auto-backed up
	Offline       bool                `json:"offline"`             // never use the internet
	MidOff        bool                `json:"midOff"`              // no save points while playing
	MidMinutes    int                 `json:"midMinutes,omitempty"`
	MidDays       int                 `json:"midDays,omitempty"`
	MirrorDir     string              `json:"mirrorDir,omitempty"` // second copy of every backup, on another drive
	ShowSpoilers  bool                `json:"showSpoilers"`        // names of bosses and story achievements before you got them
	HideTabs      []string            `json:"hideTabs,omitempty"`  // tabs you do not want to see
	LolID         string              `json:"lolId,omitempty"`     // Riot ID, name#tag
	LolRegion     string              `json:"lolRegion,omitempty"`
	LolKey        string              `json:"lolKey,omitempty"` // Riot API key: never leaves the data file (see scrubConfig)
	ChessUser     string              `json:"chessUser,omitempty"`
}

func (c Config) afkMinutes() int {
	if c.AfkMinutes <= 0 {
		return 15
	}
	return c.AfkMinutes
}

func (c Config) midMinutes() int {
	if c.MidMinutes <= 0 {
		return 10
	}
	return c.MidMinutes
}

func (c Config) midDays() int {
	if c.MidDays <= 0 {
		return 7
	}
	return c.MidDays
}

// scrubConfig is the config as it may leave the data file: without the Riot key.
func scrubConfig(c Config) Config {
	c.LolKey = ""
	return c
}

func (c Config) backupKeep() int {
	if c.BackupKeep <= 0 {
		return 20
	}
	return c.BackupKeep
}

func (c Config) backupMaxBytes() int64 {
	if c.BackupMaxMB <= 0 {
		return 5 << 30
	}
	return int64(c.BackupMaxMB) << 20
}

type State struct {
	Generated     int64              `json:"generated"`
	Version       string             `json:"version"`
	Build         int64              `json:"build,omitempty"` // tells two builds of one version apart (updates)
	Demo          bool               `json:"demo,omitempty"`
	Games         []GameView         `json:"games"`
	Sessions      []Session          `json:"sessions"`
	Events        []DayEvent         `json:"events"`
	Overall       Overall            `json:"overall"`
	Live          []LiveInfo         `json:"live"`
	Accounts      map[string]Account `json:"accounts"`
	DataDir       string             `json:"dataDir"`
	SteamPath     string             `json:"steamPath"`
	Documents     []string           `json:"documents"`
	Autostart     bool               `json:"autostart"`
	TrackingSince int64              `json:"trackingSince"`
	LogSince      int64              `json:"logSince"`
	Config        Config             `json:"config"`
	ManualKinds   []NameVal2         `json:"manualKinds"`
	ProcWatch     bool               `json:"procWatch"`
	AntiCheat     []string           `json:"antiCheat"`
	LastBackup    *BackupInfo        `json:"lastBackup,omitempty"`
	LiveSlots     map[string]string  `json:"liveSlots,omitempty"`
	Gaps          int                `json:"gaps"`
	Lang          string             `json:"lang"`
	BackupBytes   int64              `json:"backupBytes"`
	BackupFiles   int                `json:"backupFiles"`
	Telemetry     int                `json:"telemetryModules"`
	Libraries     []NameVal          `json:"libraries"`
	Restore       []RestoreGame      `json:"restore"`       // every game with save backups, for the restore tab
	BackupRoot    string             `json:"backupRoot"`    // folder holding the save backups
	ActiveAccount string             `json:"activeAccount"` // account Steam is signed in with now (or last)
	MainAccountID string             `json:"mainAccountId"`
	RemoteURLs    []RemoteURL        `json:"remoteUrls"`          // addresses a phone can open (when phone access is on)      // the main account setting resolved to an id          // Steam library folders and how many installed games each holds
	DemoOnly      bool               `json:"demoOnly,omitempty"`  // started with --demo: real data is not available
	NeedSetup     bool               `json:"needSetup,omitempty"` // first run: the page shows the setup screen only
	Setup         *SetupInfo         `json:"setup,omitempty"`
	Finished      map[string]int64   `json:"finished"`   // games you finished: app -> when, the first time
	Finishes      map[string][]int64 `json:"finishes"`   // every time you finished them, oldest first
	FinishSkip    map[string]int64   `json:"finishSkip"` // "not now" to the question whether a game is finished
	HasLolKey     bool               `json:"hasLolKey"`
	Mirror        *MirrorInfo        `json:"mirror,omitempty"`
}

type openProcRec struct {
	App      string `json:"app"`
	Start    int64  `json:"start"`
	Account  string `json:"account"`
	LastSeen int64  `json:"lastSeen"`
}

type persisted struct {
	SchemaVersion int                           `json:"schemaVersion"`
	OpenProc      []openProcRec                 `json:"openProc"`
	Gaps          []Gap                         `json:"gaps"`
	SnapMine      map[string]map[string]int64   `json:"snapMine"`  // achievements that appeared during a watched session
	CounterAt     map[string]map[string]int64   `json:"counterAt"` // achievements you re-earned by their progress counter
	Claims        map[string]map[string]int64   `json:"claims"`    // achievements you marked as done yourself
	TrackingSince int64                         `json:"trackingSince"`
	Sessions      []Session                     `json:"sessions"`
	ProcSessions  []Session                     `json:"procSessions"`
	LastVals      map[string]map[string]float64 `json:"lastVals"`
	Mine          map[string]map[string]float64 `json:"mine"`
	BackupMark    map[string]string             `json:"backupMark"`
	ShortcutVer   int                           `json:"shortcutVer,omitempty"`
	RemoteTokens  map[string]int64              `json:"remoteTokens,omitempty"` // phones logged in with the PIN // desktop shortcut made by the app (version of how)
	BackupRoot    string                        `json:"backupRoot,omitempty"`   // chosen once, so moving GameLog.exe does not split the backups
	SetupDone     bool                          `json:"setupDone,omitempty"`    // the first-run screen (Steam folder, main account) was answered
	Names         map[string]string             `json:"names"`
	StoreNames    map[string]string             `json:"storeNames,omitempty"` // names from the Steam store, for games this PC only knows by id or folder
	Finished      map[string]int64              `json:"finished,omitempty"`   // the first time; Finishes holds the later ones too
	Finishes      map[string][]int64            `json:"finishes,omitempty"`
	FinishSkip    map[string]int64              `json:"finishSkip,omitempty"`
	Pins          map[string]map[string]string  `json:"pins,omitempty"`    // app -> backup id -> label: never deleted
	MidMark       map[string]bool               `json:"midMark,omitempty"` // the newest backup of this game is a save point
	Manual        []ManualEntry                 `json:"manual"`
	Config        Config                        `json:"config"`
}

type sig struct {
	size  int64
	mtime int64
}

type procSess struct {
	start     int64
	account   string
	files     map[string]sig
	er        []erChar
	acctAch   map[string]map[string]bool    // per account: unlocked achievements at session start
	acctStats map[string]map[string]float64 // per account: Steam stats at session start
	missing   int64                         // when the game's processes were last seen gone (grace period)
	lastSeen  int64
	midAt     int64          // when the last save point was taken (or the session began)
	midSig    map[string]sig // the save files as of then
}

type cacheEntry[T any] struct {
	key string
	v   T
}

type Tracker struct {
	env  *Env
	mu   sync.RWMutex
	st   *State
	ver  int64
	subs map[chan pushMsg]bool
	smu  sync.Mutex

	db       persisted
	dbmu     sync.Mutex
	prevLive map[string]string // Steam-log-only games live at the last rebuild -> account

	ach       *achStore
	deepCache map[string]cacheEntry[*Deep]
	heurCache map[string]cacheEntry[*HeurResult]
	detect    map[string][]string
	detectAt  time.Time

	saveCache   map[string][]string
	saveCacheAt time.Time
	lastFP      string

	procOpen map[string]*procSess
	appDirs  map[string]string
	apps     map[string]*App

	manMu    sync.Mutex
	manCache map[string]BackupInfo
	demo     bool
	demoSt   *State

	lastWall  time.Time
	afkFrom   int64
	lastBeat  time.Time
	antiCheat []string
	liveSlot  map[string]string
	watchable map[string]bool // installed apps whose processes the watcher can see
	liveApps  map[string]bool // games live at the last rebuild

	bkMu      sync.Mutex
	bkPending map[string]bool
	stopped   bool // Shutdown ran: no new sessions are opened

	backupRoot string             // where save backups live (Documents\GameLog\SaveBackups next to the exe)
	names      gameNames          // game names for backup folder names
	accounts   map[string]Account // Steam accounts on this PC, from the last rebuild
	initTried  map[string]bool    // games already given a first backup try this run
	remoteKick chan struct{}      // phone access setting changed
	port       int                // the dashboard's port
	newInstall bool               // first start of the personal build: nothing was asked
	baseSteam  string             // folders found at start, before settings
	baseDocs   []string
	nameTried  map[string]bool   // apps already looked up on the store this run
	abrupt     map[string]string // sessions cut off by a crash or power loss, found at start: app -> account
	mirror     MirrorInfo
	mirrorMu   sync.Mutex
	lol        *lolStore
	chess      *chessStore
	setupCh    chan struct{} // open while the first-run screen waits for an answer
}

// idleFn is how long the user has not touched keyboard, mouse or gamepad (replaceable in tests).
var idleFn = idleSeconds

var palette = []string{"#e5484d", "#f0b429", "#3e8ef7", "#12b39a", "#9b6bff", "#ff7a2f", "#7fb236", "#e45ba0", "#46b4e8", "#c08552", "#7b7ff0", "#2fae73", "#d6a21b", "#ef6a3a", "#1aa3b8", "#a874f0"}

func NewTracker(env *Env) *Tracker {
	t := &Tracker{env: env, subs: map[chan pushMsg]bool{}, prevLive: map[string]string{},
		deepCache: map[string]cacheEntry[*Deep]{}, heurCache: map[string]cacheEntry[*HeurResult]{},
		procOpen: map[string]*procSess{}, manCache: map[string]BackupInfo{}, bkPending: map[string]bool{}}
	_ = os.MkdirAll(env.DataDir, 0o755)
	existed := false
	if b, err := os.ReadFile(filepath.Join(env.DataDir, "gamelog.json")); err == nil {
		existed = true
		_ = json.Unmarshal(b, &t.db)
	}
	if env.Dev || (existed && t.db.SchemaVersion < 5) {
		t.db.SetupDone = true // data from before the first-run screen (1.5.0): nothing to ask
	}
	if t.db.TrackingSince == 0 {
		t.db.TrackingSince = time.Now().Unix()
	}
	if t.db.LastVals == nil {
		t.db.LastVals = map[string]map[string]float64{}
	}
	if t.db.Mine == nil {
		t.db.Mine = map[string]map[string]float64{}
	}
	if t.db.BackupMark == nil {
		t.db.BackupMark = map[string]string{}
	}
	if t.db.Names == nil {
		t.db.Names = map[string]string{}
	}
	for _, m := range []*map[string]map[string]int64{&t.db.SnapMine, &t.db.CounterAt, &t.db.Claims} {
		if *m == nil {
			*m = map[string]map[string]int64{}
		}
	}
	// migrations
	if t.db.SchemaVersion < 2 {
		t.db.SchemaVersion = 2
	}
	if t.db.SchemaVersion < 4 {
		// save backups for shared accounts: your own account is left out by default
		if t.db.Config.MainAccount == "" {
			t.db.Config.MainAccount = mainAccountDefault()
		}
	}
	if t.db.SchemaVersion < 3 {
		// stat baselines are now kept per account ("app|account"); old per-game ones mixed accounts
		for k := range t.db.LastVals {
			if !strings.Contains(k, "|") {
				delete(t.db.LastVals, k)
			}
		}
		t.db.Gaps = dedupGaps(t.db.Gaps)
		t.db.SchemaVersion = 3
	}
	if t.db.SchemaVersion < 5 {
		t.db.SchemaVersion = 5 // 5: setupDone is kept in the file
	}
	if t.db.SchemaVersion < 6 { // 6: internet use, League and chess accounts
		t.db.SchemaVersion = 6
		c := &t.db.Config
		c.Offline = shareEdition() // the shared edition stays off the internet until you allow it
		if c.LolID == "" && presetLol != "" {
			c.LolID, c.LolRegion = presetLol, presetLolRegion
		}
		if c.ChessUser == "" {
			c.ChessUser = presetChess
		}
	}
	t.backupRoot = t.db.BackupRoot
	// the shared build always uses GameLog-data\SaveBackups: the folder travels with the exe
	if fi, err := os.Stat(t.backupRoot); t.backupRoot == "" || err != nil || !fi.IsDir() || env.Dev || shareEdition() {
		t.backupRoot = backupRootFor(env)
	}
	t.db.BackupRoot = t.backupRoot
	_ = os.MkdirAll(t.backupRoot, 0o755)
	migrateBackups(filepath.Join(env.DataDir, "backups"), t.backupRoot)
	t.names.set(t.db.Names)
	t.initTried = map[string]bool{}
	t.nameTried, t.abrupt = map[string]bool{}, map[string]string{}
	t.ach = newAchStore()
	t.lol, t.chess = newLolStore(filepath.Join(env.DataDir, "lol")), newChessStore(filepath.Join(env.DataDir, "chess"))
	t.remoteKick = make(chan struct{}, 1)
	// sessions that were open when the app or PC stopped: close them at the last heartbeat
	for _, o := range t.db.OpenProc {
		if o.LastSeen-o.Start >= 60 {
			t.db.ProcSessions = append(t.db.ProcSessions, Session{App: o.App, Start: o.Start, End: o.LastSeen, Account: o.Account, Source: "process", Abrupt: true})
			t.abrupt[o.App] = o.Account
		}
	}
	t.db.OpenProc = nil
	t.liveSlot = map[string]string{}
	setLang(t.db.Config.Lang)
	t.applyConfig()
	t.skipSetup()
	if !t.db.SetupDone {
		t.setupCh = make(chan struct{})
	}
	return t
}

// fillEmpty turns missing lists into empty ones: a new install with no sessions yet must still render
// (the page iterates these without checking for null).
func (st *State) fillEmpty() {
	if st.Games == nil {
		st.Games = []GameView{}
	}
	if st.Sessions == nil {
		st.Sessions = []Session{}
	}
	if st.Events == nil {
		st.Events = []DayEvent{}
	}
	if st.Live == nil {
		st.Live = []LiveInfo{}
	}
	if st.Accounts == nil {
		st.Accounts = map[string]Account{}
	}
	if st.ManualKinds == nil {
		st.ManualKinds = []NameVal2{}
	}
	if st.AntiCheat == nil {
		st.AntiCheat = []string{}
	}
	if st.Restore == nil {
		st.Restore = []RestoreGame{}
	}
	if st.Libraries == nil {
		st.Libraries = []NameVal{}
	}
	if st.Overall.Traits == nil {
		st.Overall.Traits = []Trait{}
	}
	if st.Overall.Genres == nil {
		st.Overall.Genres = []NameVal{}
	}
}

// Demo returns the sample dataset in the current language.
func (t *Tracker) Demo() *State {
	t.dbmu.Lock()
	defer t.dbmu.Unlock()
	if t.demoSt == nil || t.demoSt.Lang != lang() {
		t.demoSt = DemoState(t.env.DataDir)
		t.demoSt.Lang = lang()
		t.demoSt.Config = t.db.Config
	}
	t.demoSt.DemoOnly = t.demo
	return t.demoSt
}

func setMine(m map[string]map[string]int64, app, api string, at int64) {
	if m[app] == nil {
		m[app] = map[string]int64{}
	}
	if _, ok := m[app][api]; !ok {
		m[app][api] = at
	}
}

// applyConfig rebuilds the folders from the detected defaults plus the settings, so removing an extra
// Documents folder or clearing the Steam path takes effect at once.
func (t *Tracker) applyConfig() {
	c := t.db.Config
	if t.baseSteam == "" {
		t.baseSteam = t.env.Steam
		t.baseDocs = append([]string(nil), t.env.Documents...)
	}
	steam := t.baseSteam
	if c.SteamPath != "" {
		if _, err := os.Stat(c.SteamPath); err == nil {
			steam = c.SteamPath
		}
	}
	docs := append([]string(nil), t.baseDocs...)
	for _, d := range c.ExtraDocs {
		found := false
		for _, x := range docs {
			if strings.EqualFold(x, d) {
				found = true
			}
		}
		if !found {
			docs = append(docs, d)
		}
	}
	changedSteam := steam != t.env.Steam
	t.env.Steam, t.env.Documents = steam, docs
	if changedSteam {
		t.env.RefreshLibraries()
	}
	t.detectAt = time.Time{}
	t.saveCacheAt = time.Time{}
}

func (t *Tracker) save() {
	b, err := json.Marshal(t.db)
	if err != nil {
		return
	}
	tmp := filepath.Join(t.env.DataDir, "gamelog.json.tmp")
	if os.WriteFile(tmp, b, 0o644) == nil {
		_ = os.Rename(tmp, filepath.Join(t.env.DataDir, "gamelog.json"))
	}
}

func (t *Tracker) State() (*State, int64) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.st, t.ver
}

// pushMsg tells open pages what changed: "" the diary, "lol" or "chess" those pages.
type pushMsg struct {
	Kind string
	V    int64
}

func (t *Tracker) Subscribe() chan pushMsg {
	c := make(chan pushMsg, 8)
	t.smu.Lock()
	t.subs[c] = true
	t.smu.Unlock()
	return c
}

func (t *Tracker) Unsubscribe(c chan pushMsg) {
	t.smu.Lock()
	delete(t.subs, c)
	t.smu.Unlock()
}

func (t *Tracker) publish(st *State) {
	t.mu.Lock()
	t.st = st
	t.ver++
	v := t.ver
	t.mu.Unlock()
	t.push("", v)
}

func (t *Tracker) push(kind string, v int64) {
	t.smu.Lock()
	defer t.smu.Unlock()
	for c := range t.subs {
		select {
		case c <- pushMsg{kind, v}:
		default:
		}
	}
}

func colorFor(id string, rank int) string {
	if rank >= 0 && rank < len(palette) {
		return palette[rank]
	}
	h := fnv.New32a()
	h.Write([]byte(id))
	return palette[int(h.Sum32())%len(palette)]
}

// envCopy is a private copy of the folders, taken under the lock: settings and the library scan change t.env.
func (t *Tracker) envCopy() *Env {
	t.dbmu.Lock()
	defer t.dbmu.Unlock()
	e := *t.env
	e.Libraries = append([]string(nil), t.env.Libraries...)
	e.Documents = append([]string(nil), t.env.Documents...)
	return &e
}

func (t *Tracker) logPaths(prefix string) []string { return logPathsIn(t.env.Steam, prefix) }

func logPathsIn(steam, prefix string) []string {
	var ps []string
	for _, n := range []string{prefix + ".previous.txt", prefix + ".txt"} {
		p := filepath.Join(steam, "logs", n)
		if _, err := os.Stat(p); err == nil {
			ps = append(ps, p)
		}
	}
	return ps
}

// ---------- save files ----------

func (t *Tracker) saveDirsFor(app string) []SaveDir {
	var out []SaveDir
	ign := map[string]bool{}
	for _, d := range t.db.Config.IgnoreDirs[app] {
		ign[strings.ToLower(d)] = true
	}
	for _, d := range t.db.Config.SaveDirs[app] {
		out = append(out, SaveDir{d, false})
	}
	for _, d := range t.detect[app] {
		if !ign[strings.ToLower(d)] {
			out = append(out, SaveDir{d, true})
		}
	}
	return out
}

func (t *Tracker) saveFilesFor(app string) []string {
	fs := SaveFiles(t.env, app)
	if app == "2868840" {
		h, _ := filepath.Glob(filepath.Join(t.env.Steam, "userdata", "*", "2868840", "remote", "profile*", "saves", "history", "*.run"))
		fs = append(fs, h...)
	}
	for _, d := range t.saveDirsFor(app) {
		fs = append(fs, filesIn(d.Path)...)
	}
	seen := map[string]bool{}
	var out []string
	for _, f := range fs {
		k := strings.ToLower(f)
		if !seen[k] {
			seen[k] = true
			out = append(out, f)
		}
	}
	sort.Strings(out)
	return out
}

func filesKey(fs []string) string {
	h := fnv.New64a()
	for _, f := range fs {
		if fi, err := os.Stat(f); err == nil {
			fmt.Fprintf(h, "%s|%d|%d;", f, fi.Size(), fi.ModTime().UnixNano())
		}
	}
	return fmt.Sprintf("%x", h.Sum64())
}

func sigsOf(fs []string) map[string]sig {
	m := map[string]sig{}
	for _, f := range fs {
		if fi, err := os.Stat(f); err == nil {
			m[f] = sig{fi.Size(), fi.ModTime().UnixNano()}
		}
	}
	return m
}

func slotName(path string) string {
	base := filepath.Base(path)
	name := strings.TrimSuffix(base, filepath.Ext(base))
	low := strings.ToLower(name)
	if len(name) <= 4 || low == "data" || low == "save" || low == "profile" || low == "progress" || low == "savegame" || low == "checkpoint" || low == "user" {
		return filepath.Base(filepath.Dir(path)) + "/" + name
	}
	return name
}

// ---------- live process watch ----------

var ignoredExe = []string{"unitycrashhandler", "crashreportclient", "crashpad", "vc_redist", "dxsetup", "dotnet", "uninstall", "easyanticheat_setup", "be_service", "steamerrorreporter", "cefsharp", "qtwebengineprocess"}

func (t *Tracker) refreshAppDirs() {
	apps := LoadApps(t.envCopy())
	dirs := map[string]string{}
	watch := map[string]bool{}
	for id, a := range apps {
		if a.InstallDir == "" || a.Library == "" {
			continue
		}
		p := strings.ToLower(filepath.Join(a.Library, "steamapps", "common", a.InstallDir)) + string(os.PathSeparator)
		dirs[p] = id
		watch[id] = true
	}
	t.dbmu.Lock()
	t.apps, t.appDirs, t.watchable = apps, dirs, watch
	t.dbmu.Unlock()
}

var antiCheatExe = map[string]string{
	"easyanticheat.exe": "EasyAntiCheat", "easyanticheat_eos.exe": "EasyAntiCheat", "easyanticheat_x64.exe": "EasyAntiCheat",
	"beservice.exe": "BattlEye", "beservice_x64.exe": "BattlEye", "vgc.exe": "Riot Vanguard", "vgtray.exe": "Riot Vanguard",
	"gamemon.exe": "nProtect GameGuard", "gamemon64.exe": "nProtect GameGuard", "gameguard.des": "nProtect GameGuard",
	"eaanticheat.gameservice.exe": "EA Javelin", "faceit.exe": "FACEIT", "faceitservice.exe": "FACEIT",
	"sguard64.exe": "Tencent ACE", "acesvc.exe": "Tencent ACE", "xigncode.exe": "XIGNCODE3", "x3.xem": "XIGNCODE3",
	"mhyprot2.sys": "miHoYo Protect", "nprotect.exe": "nProtect",
}

func (t *Tracker) runningApps() (map[string]bool, []string) {
	t.dbmu.Lock()
	appDirs := t.appDirs
	t.dbmu.Unlock()
	run := map[string]bool{}
	acSeen := map[string]bool{}
	var ac []string
	league := false
	var client []string
	for _, p := range listProcesses() {
		lp := strings.ToLower(p.Path)
		base := filepath.Base(lp)
		league = league || base == "league of legends.exe" // the match itself, not the client
		if base == "leagueclient.exe" || base == "leagueclientux.exe" {
			client = append(client, p.Path)
		}
		if name, ok := antiCheatExe[base]; ok && !acSeen[name] {
			acSeen[name] = true
			ac = append(ac, name)
		}
		skip := false
		for _, ig := range ignoredExe {
			if strings.Contains(base, ig) {
				skip = true
				break
			}
		}
		if skip {
			continue
		}
		for dir, id := range appDirs {
			if strings.HasPrefix(lp, dir) {
				run[id] = true
			}
		}
	}
	sort.Strings(ac)
	t.noteLeague(league)
	t.lol.mu.Lock()
	t.lol.client = lcuDir(client)
	t.lol.mu.Unlock()
	return run, ac
}

// snapshot copies every account's unlocks and stats, so the end of a session compares each account with itself.
func (gs *GameStats) snapshot() (map[string]map[string]bool, map[string]map[string]float64) {
	ach := map[string]map[string]bool{}
	st := map[string]map[string]float64{}
	for acct, sn := range gs.perAcct {
		a := map[string]bool{}
		for k, v := range sn.unlocked {
			a[k] = v
		}
		n := map[string]float64{}
		for k, v := range sn.stats {
			n[k] = v
		}
		ach[acct], st[acct] = a, n
	}
	return ach, st
}

// sessionChanges compares a session's start snapshot with the stats now: stat deltas and newly unlocked achievements.
// Only accounts that existed at the start count, each compared with itself; an account switch can then never
// pass another account's unlocks off as yours.
func sessionChanges(startAch map[string]map[string]bool, startStats map[string]map[string]float64, gs *GameStats) (map[string]float64, []string) {
	var delta map[string]float64
	newSet := map[string]bool{}
	for acct, sn := range gs.perAcct {
		if before, ok := startStats[acct]; ok {
			for k, v := range sn.stats {
				if old, ok := before[k]; ok && v != old {
					if delta == nil {
						delta = map[string]float64{}
					}
					delta[k] += v - old
				}
			}
		}
		if before, ok := startAch[acct]; ok {
			for api := range sn.unlocked {
				if !before[api] {
					newSet[api] = true
				}
			}
		}
	}
	var unlocked []string
	for api := range newSet {
		unlocked = append(unlocked, api)
	}
	sort.Strings(unlocked)
	return delta, unlocked
}

const procGrace = 10 // seconds a game may vanish (launcher -> game) before its session ends

// tickProcesses opens and closes sessions from the live process list. Returns true when something changed.
func (t *Tracker) tickProcesses() bool {
	t.dbmu.Lock()
	ready := t.appDirs != nil && !t.stopped
	t.dbmu.Unlock()
	if !ready {
		return false
	}
	run, ac := t.runningApps()
	changed := false
	now := time.Now().Unix()
	t.dbmu.Lock()
	t.antiCheat = ac
	for id := range run {
		if ps := t.procOpen[id]; ps != nil {
			ps.missing = 0
			ps.lastSeen = now
			continue
		}
		files := t.saveFilesFor(id)
		acct := activeSteamAccount()
		if acct == "" {
			acct = mostRecentAccount(t.env)
		}
		ps := &procSess{start: now, lastSeen: now, account: acct, files: sigsOf(files), midAt: now}
		ps.midSig = ps.files
		if gs := LoadGameStats(t.env, id, nil, nil); gs != nil {
			ps.acctAch, ps.acctStats = gs.snapshot()
		}
		if id == "1245620" {
			ps.er = erSummary(newestFile(filepath.Join(t.env.Roaming, "EldenRing", "*", "ER0000.sl2")))
		}
		t.procOpen[id] = ps
		log.Printf("process start %s account=%s", id, ps.account)
		changed = true
	}
	for id, ps := range t.procOpen {
		if run[id] {
			continue
		}
		if ps.missing == 0 {
			ps.missing = now
		}
		if now-ps.missing < procGrace {
			continue
		}
		end := ps.lastSeen
		s := Session{App: id, Start: ps.start, End: end, Account: ps.account, Source: "process"}
		files := t.saveFilesFor(id)
		cur := sigsOf(files)
		var touched []string
		for f, sg := range cur {
			if old, ok := ps.files[f]; !ok || old != sg {
				touched = append(touched, f)
			}
		}
		sort.Strings(touched)
		erDone := false
		if id == "1245620" && len(ps.er) > 0 {
			after := erSummary(newestFile(filepath.Join(t.env.Roaming, "EldenRing", "*", "ER0000.sl2")))
			for _, c := range after {
				for _, b := range ps.er {
					if b.Slot == c.Slot && c.Sec > b.Sec {
						s.Slots = append(s.Slots, fmt.Sprintf("%s · Lv %d · +%s", c.Name, c.Level, fmtDur((c.Sec-b.Sec)/60)))
						erDone = true
					}
				}
			}
		}
		for _, f := range touched {
			n := slotName(f)
			if erDone && strings.HasPrefix(n, "ER0000") {
				continue
			}
			if strings.HasSuffix(strings.ToLower(f), ".run") {
				continue
			}
			s.Slots = append(s.Slots, n)
		}
		if gs := LoadGameStats(t.env, id, nil, nil); gs != nil {
			// layer 1: anything an account unlocked between start and end of a watched session is yours
			delta, unlocked := sessionChanges(ps.acctAch, ps.acctStats, gs)
			s.StatDelta = delta
			for _, api := range unlocked {
				setMine(t.db.SnapMine, id, api, end)
			}
		}
		if s.End-s.Start >= 60 {
			t.db.ProcSessions = append(t.db.ProcSessions, s)
		}
		delete(t.procOpen, id)
		delete(t.liveSlot, id)
		log.Printf("process stop %s after %ds, slots=%v", id, s.End-s.Start, s.Slots)
		changed = true
		name := id
		if a := t.apps[id]; a != nil {
			name = a.Name
		}
		t.scheduleBackup(id, name, ps.account, "auto", files, s.Slots)
	}
	// heartbeat: remember open sessions so a crash or power cut loses at most 30 seconds.
	// Nothing is written while no game runs.
	if changed || (len(t.procOpen) > 0 && time.Since(t.lastBeat) >= 30*time.Second) {
		t.lastBeat = time.Now()
		t.db.OpenProc = nil
		for id, ps := range t.procOpen {
			t.db.OpenProc = append(t.db.OpenProc, openProcRec{App: id, Start: ps.start, Account: ps.account, LastSeen: ps.lastSeen})
			// which save is being written right now
			var newest string
			var nt int64
			files := t.saveFilesFor(id)
			cur := sigsOf(files)
			t.savePoint(id, ps, files, cur, now)
			for f, sg := range cur {
				if old, ok := ps.files[f]; (!ok || old != sg) && sg.mtime > nt && !strings.HasSuffix(strings.ToLower(f), ".run") {
					newest, nt = f, sg.mtime
				}
			}
			if newest != "" {
				t.liveSlot[id] = slotName(newest)
			}
		}
		t.save()
	}
	t.dbmu.Unlock()
	return changed
}

// scheduleBackup is the one place automatic backups start from: a few seconds after a game closes,
// at most one at a time per game.
// Games played on the main account are skipped: Steam Cloud already keeps those saves.
// Must be called with dbmu held.
func (t *Tracker) scheduleBackup(app, name, acct, reason string, files, slots []string) {
	if t.isMainAccount(acct) {
		log.Printf("backup %s skipped: played on the main account", app)
		return
	}
	files = filesOfAccount(files, acct) // other accounts' save folders stay out
	if len(files) == 0 {
		return
	}
	t.bkMu.Lock()
	if t.bkPending[app] {
		t.bkMu.Unlock()
		return
	}
	t.bkPending[app] = true
	t.bkMu.Unlock()
	go func() {
		defer func() {
			t.bkMu.Lock()
			delete(t.bkPending, app)
			t.bkMu.Unlock()
		}()
		time.Sleep(3 * time.Second) // let the game and Steam Cloud finish writing
		id, err := t.makeBackupAcct(app, name, reason, acct, files, slots, false, "")
		if err != nil {
			log.Printf("backup %s: %v", app, err)
			return
		}
		if id != "" {
			t.Rebuild() // saves the backup mark and shows the new backup on the page
		}
	}()
}

// Shutdown closes the sessions of games still running (app quit, Windows log-off) so they are
// stored as ended now, not as "ended abruptly" at the next start.
func (t *Tracker) Shutdown() {
	if t.demo {
		return
	}
	t.dbmu.Lock()
	defer t.dbmu.Unlock()
	now := time.Now().Unix()
	for id, ps := range t.procOpen {
		if now-ps.start >= 60 {
			t.db.ProcSessions = append(t.db.ProcSessions, Session{App: id, Start: ps.start, End: now, Account: ps.account, Source: "process"})
		}
		log.Printf("process %s still running at quit: session closed", id)
	}
	if t.afkFrom != 0 {
		t.db.Gaps = append(t.db.Gaps, Gap{From: t.afkFrom, To: now, Kind: "afk"})
		t.afkFrom = 0
	}
	t.procOpen = map[string]*procSess{}
	t.db.OpenProc = nil
	t.stopped = true
	t.save()
}

// noteClock records sleep (wall clock jumped) and AFK gaps.
func (t *Tracker) noteClock() bool {
	now := time.Now().Round(0) // wall clock, not monotonic
	changed := false
	t.dbmu.Lock()
	defer t.dbmu.Unlock()
	playing := len(t.procOpen) > 0 || len(t.liveApps) > 0
	if !t.lastWall.IsZero() && now.Sub(t.lastWall) > 60*time.Second && playing { // only sleep in the middle of play matters
		t.db.Gaps = append(t.db.Gaps, Gap{From: t.lastWall.Unix(), To: now.Unix(), Kind: "sleep"})
		log.Printf("clock jump %s: treating as sleep", now.Sub(t.lastWall))
		changed = true
	}
	t.lastWall = now
	if t.db.Config.AfkEnabled && len(t.procOpen) > 0 {
		idle := idleFn()
		limit := int64(t.db.Config.afkMinutes() * 60)
		switch {
		case idle >= limit && t.afkFrom == 0:
			t.afkFrom = now.Unix() - idle
			// never reach back before the newest open game started (idle may predate it, e.g. a non-XInput pad)
			for _, ps := range t.procOpen {
				if ps.start > t.afkFrom {
					t.afkFrom = ps.start
				}
			}
			changed = true // the page shows AFK and stops the clock right away
		case idle < limit && t.afkFrom != 0:
			if to := now.Unix() - idle; to > t.afkFrom {
				t.db.Gaps = append(t.db.Gaps, Gap{From: t.afkFrom, To: to, Kind: "afk"})
			}
			t.afkFrom = 0
			changed = true
		}
	} else if t.afkFrom != 0 {
		if now.Unix() > t.afkFrom {
			t.db.Gaps = append(t.db.Gaps, Gap{From: t.afkFrom, To: now.Unix(), Kind: "afk"})
		}
		t.afkFrom = 0
		changed = true
	}
	if len(t.db.Gaps) > 3000 {
		t.db.Gaps = t.db.Gaps[len(t.db.Gaps)-3000:]
	}
	return changed
}

// ---------- rebuild ----------

func (t *Tracker) Rebuild() {
	if t.demo {
		return
	}
	t.dbmu.Lock()
	defer t.dbmu.Unlock()
	setLang(t.db.Config.Lang)
	if !t.db.SetupDone {
		t.publish(t.setupStateLocked())
		return
	}
	env := t.env
	env.RefreshLibraries()
	apps := LoadApps(env)
	accounts := LoadAccounts(env)
	t.accounts = accounts
	now := time.Now()

	fresh, folderNames := ParseProcessLog(t.logPaths("gameprocess_log"))
	for k, v := range folderNames {
		t.db.Names[k] = v
	}
	var logSince int64
	if len(fresh) > 0 {
		logSince = fresh[0].Start
	}
	// Steam's log says a game is still open: believe it only if the game is really running
	for i := range fresh {
		s := &fresh[i]
		if !s.Live || t.procOpen[s.App] != nil {
			continue
		}
		known, running := steamAppRunning(s.App)
		if (known && !running) || (!known && t.watchable[s.App]) {
			s.Live = false
			s.End = s.LogEnd
		}
	}
	logS := MergeSessionHistory(t.db.Sessions, fresh)
	t.db.Sessions = t.db.Sessions[:0]
	for _, s := range logS {
		if !s.Live {
			t.db.Sessions = append(t.db.Sessions, s)
		}
	}
	all := append([]Session{}, logS...)
	all = append(all, t.db.ProcSessions...)
	for id, ps := range t.procOpen {
		all = append(all, Session{App: id, Start: ps.start, End: now.Unix(), Live: true, Account: ps.account, Source: "process"})
	}
	sessions := CleanSessions(all)
	// what is running is decided before AFK/sleep gaps are cut out, so being away never ends a session
	liveStart := map[string]Session{}
	for _, s := range sessions {
		if s.Live {
			liveStart[s.App] = s
		}
	}
	gaps := t.db.Gaps
	if t.afkFrom != 0 { // away right now
		gaps = append(append([]Gap{}, gaps...), Gap{From: t.afkFrom, To: now.Unix(), Kind: "afk"})
	}
	sessions = CutGaps(sessions, gaps)
	// a running game whose newest piece was cut by AFK/sleep: that piece is "paused", not over
	activeSec := map[string]int64{}
	for app, ls := range liveStart {
		last := -1
		for i := range sessions {
			s := &sessions[i]
			if s.App != app || s.Start < ls.Start {
				continue
			}
			if s.Live {
				activeSec[app] += now.Unix() - s.Start
			} else {
				activeSec[app] += s.End - s.Start
			}
			if last < 0 || s.Start > sessions[last].Start {
				last = i
			}
		}
		if last >= 0 && !sessions[last].Live {
			sessions[last].Paused = true
		}
	}
	if logSince == 0 && len(sessions) > 0 {
		logSince = sessions[0].Start
	}

	// account for sessions that were not watched live
	statAccts := map[string][]string{}
	if ms, err := filepath.Glob(filepath.Join(env.Steam, "appcache", "stats", "UserGameStats_*_*.bin")); err == nil {
		for _, m := range ms {
			parts := strings.Split(strings.TrimSuffix(filepath.Base(m), ".bin"), "_")
			if len(parts) == 3 {
				statAccts[parts[2]] = append(statAccts[parts[2]], parts[1])
			}
		}
	}
	marks := ParseConnectionLog(t.logPaths("connection_log"))
	for i := range sessions {
		s := &sessions[i]
		if s.Account != "" {
			continue
		}
		cands := statAccts[s.App]
		a := accountAround(marks, s.Start)
		switch {
		case a != "" && contains(cands, a):
			s.Account = a
		case len(cands) == 1:
			s.Account = cands[0]
		case len(cands) == 0 && a != "":
			s.Account = a
		}
		s.AcctGuess = s.Account != ""
	}

	// which apps are games
	byApp := map[string][]Session{}
	for _, s := range sessions {
		byApp[s.App] = append(byApp[s.App], s)
	}
	isGame := map[string]bool{}
	names := map[string]string{}
	for id, ss := range byApp {
		if nonGames[id] || nonGameExtra[id] {
			continue
		}
		mins := make([]float64, 0, len(ss))
		for _, s := range ss {
			mins = append(mins, s.Minutes())
		}
		sort.Float64s(mins)
		if len(mins) > 0 && mins[len(mins)/2] > 8*60 {
			continue
		}
		isGame[id] = true
	}
	for id, a := range apps {
		if !nonGameExtra[id] {
			isGame[id] = true
		}
		names[id] = a.Name
	}
	var shortcuts map[string]string
	for id := range isGame {
		if names[id] == "" {
			names[id] = t.db.StoreNames[id]
		}
		if names[id] == "" && isShortcutID(id) {
			if shortcuts == nil {
				shortcuts = shortcutNames(env.Steam)
			}
			if n := shortcuts[id]; n != "" {
				names[id] = n
				t.db.Names[id] = n // kept when the shortcut is removed from Steam
			}
		}
		if names[id] == "" {
			names[id] = t.db.Names[id]
			if names[id] == "" {
				names[id] = "App " + id
				if isShortcutID(id) {
					names[id] = T("Game ngoài Steam")
				}
			}
		}
	}

	// save folders named after the game (refreshed every 10 minutes)
	if t.detect == nil || time.Since(t.detectAt) > 10*time.Minute {
		t.detect = DetectSaveDirs(env, apps)
		t.detectAt = now
		t.saveCacheAt = time.Time{}
	}

	// save slots for sessions that were not watched live: files last written during the session
	saveFiles := map[string][]string{}
	for id := range apps {
		saveFiles[id] = t.saveFilesFor(id)
	}
	for id, fs := range saveFiles {
		for _, f := range fs {
			if strings.HasSuffix(strings.ToLower(f), ".run") {
				continue
			}
			fi, err := os.Stat(f)
			if err != nil {
				continue
			}
			mt := fi.ModTime().Unix()
			for i := range sessions {
				s := &sessions[i]
				if s.App == id && s.Source != "process" && mt >= s.Start-60 && mt <= s.End+300 {
					n := slotName(f)
					if !contains(s.Slots, n) {
						s.Slots = append(s.Slots, n)
					}
				}
			}
		}
	}
	byApp = map[string][]Session{}
	for _, s := range sessions {
		byApp[s.App] = append(byApp[s.App], s)
	}

	type hv struct {
		id string
		h  float64
	}
	var order []hv
	for id := range isGame {
		order = append(order, hv{id, ComputePlay(byApp[id]).Hours})
	}
	sort.Slice(order, func(i, j int) bool {
		if order[i].h != order[j].h {
			return order[i].h > order[j].h
		}
		return order[i].id < order[j].id
	})

	liveNow := map[string]bool{}
	var live []LiveInfo
	for app, s := range liveStart {
		if !isGame[app] {
			continue
		}
		liveNow[app] = true
		acct := s.Account
		for _, x := range sessions { // account inferred above for the newest piece
			if x.App == app && x.Account != "" && x.End >= s.End-60 {
				acct = x.Account
			}
		}
		live = append(live, LiveInfo{App: app, Name: names[app], Start: s.Start, Account: acct, Afk: t.afkFrom != 0 && t.procOpen[app] != nil, Active: activeSec[app]})
	}
	sort.Slice(live, func(i, j int) bool { return live[i].Start < live[j].Start })

	manualBy := map[string][]ManualEntry{}
	for _, e := range t.db.Manual {
		manualBy[e.App] = append(manualBy[e.App], e)
	}

	var games []GameView
	var events []DayEvent
	for rank, o := range order {
		id := o.id
		gv := GameView{ID: id, Name: names[id], Genre: T(genreOf[id]), GenreKey: genreKey[genreOf[id]], Color: colorFor(id, rank), Play: ComputePlay(byApp[id]), Manual: manualBy[id]}
		gv.Play.Live = gv.Play.Live || liveNow[id] // still running while you are AFK
		gv.Tier = T("Tầng 1: giờ chơi")
		if apps[id] != nil {
			gv.Installed = true
			gv.Stats = LoadGameStats(env, id, sessions, accounts)
			if gv.Stats != nil && gv.Stats.Total > 0 {
				gv.Tier = T("Tầng 1: giờ chơi + achievement")
			}
			fs := saveFiles[id]
			gv.SaveFiles = len(fs)
			gv.SaveDirs = t.saveDirsFor(id)
			fkey := filesKey(fs)
			if ad := adapters[id]; ad != nil {
				key := fkey + fmt.Sprint(len(sessions)) + lang()
				if c, ok := t.deepCache[id]; ok && c.key == key {
					gv.Deep = c.v
				} else {
					func() {
						defer func() {
							if r := recover(); r != nil {
								log.Printf("adapter %s: %v", id, r)
							}
						}()
						gv.Deep = ad(env, sessions)
					}()
					t.deepCache[id] = cacheEntry[*Deep]{key, gv.Deep}
				}
				if gv.Deep != nil {
					gv.Tier = T("Tầng 2: plugin đọc save")
				}
			}
			if c, ok := t.heurCache[id]; ok && c.key == fkey+lang() {
				gv.Heur = c.v
			} else {
				gv.Heur = heuristicScan(fs)
				t.heurCache[id] = cacheEntry[*HeurResult]{fkey + lang(), gv.Heur}
			}
			if gv.Deep == nil && gv.Heur != nil && len(gv.Heur.Hits) > 0 {
				gv.Tier = fmt.Sprintf(T("Heuristic: %d khóa đọc được"), len(gv.Heur.Hits))
			}
			gv.Formats = summarizeFormats(gv.Heur)
			gv.Backups = t.listBackups(id)
			gv.BackupCount = len(gv.Backups)
			if len(gv.Backups) > 12 {
				gv.Backups = gv.Backups[:12]
			}
		}
		if !gv.Installed {
			gv.Stats = t.goneStats(id, sessions, accounts)
		}
		if gv.Stats != nil && lang() != "en" {
			for i := range gv.Stats.Achievements {
				if l, ok := gv.Stats.Achievements[i].Loc[lang()]; ok {
					gv.Stats.Achievements[i].Name, gv.Stats.Achievements[i].Desc = l[0], l[1]
				}
			}
		}
		statMap := map[string]float64{}
		if gv.Stats != nil {
			// the table shows the account that played this game last, from that account's own file:
			// never another account's numbers. No own file for it, no table.
			shown := lastPlayedAccount(byApp[id], now.Unix(), mainAccountID(t.db.Config.MainAccount, accounts))
			gv.Stats.AccountID = shown
			gv.Stats.Account = acctDisplay(accounts, shown)
			gv.Stats.Stats = gv.Stats.statsOf(shown)
			mine := t.db.Mine[id]
			if mine == nil {
				mine = map[string]float64{}
				t.db.Mine[id] = mine
			}
			// each account is compared with its own earlier values, and only counts while that account
			// is the one playing (or just played): another account syncing its stats adds nothing
			recentAcct := func(acct string) bool {
				if ps := t.procOpen[id]; ps != nil && (ps.account == acct || ps.account == "") {
					return true
				}
				for _, s := range byApp[id] {
					if (s.Live || s.Paused || now.Unix()-s.End < 30*60) && (s.Account == acct || s.Account == "") {
						return true
					}
				}
				return false
			}
			for acct, sn := range gv.Stats.perAcct {
				recent := recentAcct(acct)
				k := id + "|" + acct
				last := t.db.LastVals[k]
				if last == nil {
					last = map[string]float64{}
					t.db.LastVals[k] = last
				}
				for key, v := range sn.stats {
					if pv, ok := last[key]; ok && v > pv && recent {
						mine[key] += v - pv
					}
					last[key] = v
				}
			}
			for i := range gv.Stats.Stats {
				s := &gv.Stats.Stats[i]
				statMap[s.Key] = s.Value
				s.Mine = mine[s.Key]
			}
			// achievements Steam cannot attribute to you by time alone
			gs := gv.Stats
			gs.Mine = 0
			for i := range gs.Achievements {
				a := &gs.Achievements[i]
				if !a.Mine {
					if at, ok := t.db.SnapMine[id][a.API]; ok {
						a.Mine, a.MineAt, a.MineSrc = true, at, "snapshot"
					} else if a.ProgStat != "" && a.ProgMax > 0 && mine[a.ProgStat] >= a.ProgMax {
						setMine(t.db.CounterAt, id, a.API, now.Unix())
						a.Mine, a.MineAt, a.MineSrc = true, t.db.CounterAt[id][a.API], "counter"
					} else if at, ok := t.db.Claims[id][a.API]; ok {
						a.Mine, a.MineAt, a.MineSrc = true, at, "manual"
					}
				}
				a.ByOther = a.Unlocked && !a.Mine
				if a.Mine {
					gs.Mine++
				}
			}
			for _, a := range gs.Achievements {
				if a.Mine && a.MineAt > 0 {
					kind := "ach"
					if a.Cat == "boss" {
						kind = "boss"
					}
					src := map[string]string{"time": T("achievement"), "snapshot": T("achievement"), "counter": T("Từ bộ đếm Steam"), "manual": T("Tự đánh dấu")}[a.MineSrc]
					events = append(events, DayEvent{App: id, At: a.MineAt, Kind: kind, Text: a.Name + ": " + a.Desc, Mine: true, Source: src, Ach: a.API})
				}
			}
		}
		if gv.Deep != nil {
			for _, e := range gv.Deep.Events {
				e.Source = T("Từ save file")
				events = append(events, e)
			}
		}
		for _, e := range gv.Manual {
			kind := "note"
			if e.Kind == "boss_defeated" {
				kind = "boss"
			}
			txt := kindLabel(e.Kind)
			if e.Name != "" {
				txt += ": " + e.Name
			}
			if e.Count > 1 {
				txt += fmt.Sprintf(" ×%d", e.Count)
			}
			if e.Note != "" {
				txt += " (" + e.Note + ")"
			}
			events = append(events, DayEvent{App: id, At: e.At, Kind: kind, Text: txt, Mine: true, Source: T("Nhập tay")})
		}
		gv.Slots = slotViews(byApp[id])
		if showsActionTemplate(id, gv.Deep, gv.Manual) {
			gv.Action = BuildActionStats(id, gv.Deep, gv.Stats, gv.Manual)
		}
		gv.Persona = BuildPersona(PersonaInput{App: id, Play: gv.Play, GS: gv.Stats, Deep: gv.Deep, Action: gv.Action, Manual: gv.Manual, CoveredHours: coveredHours(byApp[id], gv.Manual)})
		gv.Profile = BuildProfile(ProfileInput{App: id, Play: gv.Play, GS: gv.Stats, Deep: gv.Deep, Now: now, StatMap: statMap})
		games = append(games, gv)
	}

	// games the process watcher does not see (Steam log only): back up when Steam says they stopped.
	// Watched games are backed up by tickProcesses.
	t.names.set(names)
	for app, acct := range t.prevLive {
		if !liveNow[app] {
			t.scheduleBackup(app, names[app], acct, "auto", saveFiles[app], nil)
		}
	}
	t.prevLive = map[string]string{}
	for _, l := range live {
		if t.procOpen[l.App] == nil {
			t.prevLive[l.App] = l.Account
		}
	}
	t.liveApps = liveNow
	// a session cut off by a power loss or crash: keep the save as it is on disk now
	for app, acct := range t.abrupt {
		if !liveNow[app] {
			fs, ok := saveFiles[app]
			if !ok {
				fs = t.saveFilesFor(app)
			}
			t.scheduleBackup(app, names[app], acct, "abrupt", fs, nil)
		}
		delete(t.abrupt, app)
	}
	// saves that existed before this feature (or before a game was first played here): one first backup
	// for installed games last played on a shared account
	t.tidyBackupDirs()
	haveBackup := map[string]bool{}
	for _, a := range t.backupApps() {
		haveBackup[a] = true
	}
	for id := range apps {
		ss := byApp[id]
		if haveBackup[id] || t.initTried[id] || liveNow[id] || len(ss) == 0 || len(saveFiles[id]) == 0 {
			continue
		}
		acct := ss[len(ss)-1].Account
		if acct == "" || t.isMainAccount(acct) {
			continue
		}
		t.initTried[id] = true
		t.scheduleBackup(id, names[id], acct, "initial", saveFiles[id], nil)
	}

	var gameSessions []Session
	for _, s := range sessions {
		if isGame[s.App] {
			gameSessions = append(gameSessions, s)
		}
	}
	sort.Slice(events, func(i, j int) bool { return events[i].At < events[j].At })
	var lastB *BackupInfo
	for _, g := range games {
		if len(g.Backups) > 0 && (lastB == nil || g.Backups[0].Created > lastB.Created) {
			b := g.Backups[0]
			lastB = &b
		}
	}
	liveSlots := map[string]string{}
	for k, v := range t.liveSlot {
		liveSlots[k] = v
	}
	for _, l := range live { // fall back to the save written last time
		if liveSlots[l.App] == "" {
			ss := byApp[l.App]
			for i := len(ss) - 1; i >= 0; i-- {
				if len(ss[i].Slots) > 0 {
					liveSlots[l.App] = ss[i].Slots[len(ss[i].Slots)-1]
					break
				}
			}
		}
	}
	st := &State{
		Generated: now.Unix(), Version: Version, Build: build(), Games: games, Sessions: gameSessions, Events: events,
		Overall: BuildOverall(gameSessions, isGame, names), Live: live, Accounts: accounts, DataDir: env.DataDir,
		SteamPath: env.Steam, Documents: env.Documents, Autostart: AutostartEnabled(), TrackingSince: t.db.TrackingSince,
		LogSince: logSince, Config: scrubConfig(t.db.Config), HasLolKey: t.db.Config.LolKey != "", Finished: copyMap(t.db.Finished), Finishes: t.finishList(), FinishSkip: copyMap(t.db.FinishSkip), ManualKinds: localKinds(), ProcWatch: t.appDirs != nil,
		AntiCheat: t.antiCheat, LastBackup: lastB, LiveSlots: liveSlots, Gaps: len(t.db.Gaps), Lang: lang(),
		Telemetry: len(telemetryHooks),
	}
	st.BackupBytes, st.BackupFiles = backupTotal(t.backupRoot)
	installed := map[string]bool{}
	for id := range apps {
		installed[id] = true
	}
	st.Restore = t.restoreList(installed, liveNow)
	st.Mirror = t.mirrorInfo()
	st.BackupRoot = t.backupRoot
	st.ActiveAccount = activeSteamAccount()
	if st.ActiveAccount == "" {
		st.ActiveAccount = mostRecentAccount(env)
	}
	st.MainAccountID = mainAccountID(t.db.Config.MainAccount, accounts)
	if t.db.Config.RemoteEnabled && t.port > 0 {
		st.RemoteURLs = remoteURLs(t.port)
	}
	libCount := map[string]float64{}
	for _, l := range env.Libraries {
		libCount[strings.ToLower(filepath.Clean(l))] += 0
	}
	for id, a := range apps {
		if a.Library != "" && isGame[id] {
			libCount[strings.ToLower(filepath.Clean(a.Library))]++
		}
	}
	for _, l := range env.Libraries {
		k := strings.ToLower(filepath.Clean(l))
		if v, ok := libCount[k]; ok {
			st.Libraries = append(st.Libraries, NameVal{Name: l, Value: v})
			delete(libCount, k)
		}
	}
	t.save()
	st.fillEmpty()
	t.publish(st)
}

func summarizeFormats(h *HeurResult) string {
	if h == nil || len(h.Formats) == 0 {
		return ""
	}
	c := map[string]int{}
	for _, f := range h.Formats {
		c[f]++
	}
	type kv struct {
		k string
		n int
	}
	var arr []kv
	for k, n := range c {
		arr = append(arr, kv{k, n})
	}
	sort.Slice(arr, func(i, j int) bool { return arr[i].n > arr[j].n })
	var parts []string
	for _, x := range arr {
		parts = append(parts, fmt.Sprintf("%s (%d)", x.k, x.n))
	}
	return strings.Join(parts, ", ")
}

func slotViews(ss []Session) []SlotView {
	m := map[string]*SlotView{}
	for _, s := range ss {
		for _, sl := range s.Slots {
			name := sl
			if i := strings.Index(name, " · "); i >= 0 {
				name = name[:i]
			}
			v := m[name]
			if v == nil {
				v = &SlotView{Name: name}
				m[name] = v
			}
			v.Hours += s.Minutes() / 60
			v.Sessions++
			if s.End > v.Last {
				v.Last = s.End
			}
		}
	}
	var out []SlotView
	for _, v := range m {
		out = append(out, *v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Last > out[j].Last })
	return out
}

// coveredHours is the play time on the days you wrote manual notes for this game.
func coveredHours(ss []Session, manual []ManualEntry) float64 {
	days := map[string]bool{}
	for _, e := range manual {
		days[time.Unix(e.At, 0).Format("2006-01-02")] = true
	}
	var h float64
	for _, s := range ss {
		if days[time.Unix(s.Start, 0).Format("2006-01-02")] {
			h += s.Minutes() / 60
		}
	}
	return h
}

func contains(a []string, s string) bool {
	for _, x := range a {
		if x == s {
			return true
		}
	}
	return false
}

var nonGameExtra = map[string]bool{"3548580": true} // Chill with You (lo-fi timer)

// ---------- loop ----------

func (t *Tracker) fingerprint(apps []string) string {
	h := fnv.New64a()
	stat := func(p string) {
		if fi, err := os.Stat(p); err == nil {
			fmt.Fprintf(h, "%s|%d|%d;", p, fi.Size(), fi.ModTime().UnixNano())
		}
	}
	env := t.envCopy()
	for _, p := range logPathsIn(env.Steam, "gameprocess_log") {
		stat(p)
	}
	dir := filepath.Join(env.Steam, "appcache", "stats")
	for _, a := range apps {
		fs, _ := filepath.Glob(filepath.Join(dir, "UserGameStats_*_"+a+".bin"))
		for _, f := range fs {
			stat(f)
		}
	}
	t.dbmu.Lock() // settings reset saveCacheAt under the lock
	if t.saveCache == nil || time.Since(t.saveCacheAt) > time.Minute {
		t.saveCache = map[string][]string{}
		for _, a := range apps {
			t.saveCache[a] = t.saveFilesFor(a)
		}
		t.saveCacheAt = time.Now()
	}
	cache := t.saveCache
	t.dbmu.Unlock()
	for _, a := range apps {
		for _, f := range cache[a] {
			stat(f)
		}
	}
	return fmt.Sprintf("%x", h.Sum64())
}

func (t *Tracker) Run(stop <-chan struct{}) {
	if !t.waitSetup(stop) {
		return
	}
	go t.ensureShortcut() // desktop shortcut, made by Windows itself
	go t.onlineLoop(stop)
	go t.mirrorAll()
	tick := time.NewTicker(4 * time.Second)
	defer tick.Stop()
	var appsCache []string
	lastApps := time.Time{}
	first := true
	for {
		if !first {
			select {
			case <-stop:
				return
			case <-tick.C:
			}
		}
		first = false
		if time.Since(lastApps) > time.Minute {
			t.refreshAppDirs()
			appsCache = appsCache[:0]
			for id := range t.apps {
				appsCache = append(appsCache, id)
			}
			sort.Strings(appsCache)
			lastApps = time.Now()
		}
		clockChanged := t.noteClock()
		procChanged := t.tickProcesses() || clockChanged
		fp := t.fingerprint(appsCache)
		if fp != t.lastFP || procChanged {
			t.lastFP = fp
			t.Rebuild()
		}
	}
}

// ---------- user actions ----------

func (t *Tracker) AddManual(e ManualEntry) error {
	if e.App == "" || e.Kind == "" {
		return errors.New(T("thiếu game hoặc loại"))
	}
	if e.At == 0 {
		e.At = time.Now().Unix()
	}
	if e.Count <= 0 {
		e.Count = 1
	}
	e.ID = fmt.Sprintf("%d", time.Now().UnixNano())
	t.dbmu.Lock()
	t.db.Manual = append(t.db.Manual, e)
	t.save()
	t.dbmu.Unlock()
	return nil
}

func (t *Tracker) DeleteManual(id string) {
	t.dbmu.Lock()
	out := t.db.Manual[:0]
	for _, e := range t.db.Manual {
		if e.ID != id {
			out = append(out, e)
		}
	}
	t.db.Manual = out
	t.save()
	t.dbmu.Unlock()
}

func (t *Tracker) SetSaveDir(app, path, op string) error {
	path = strings.TrimSpace(strings.Trim(path, `"`))
	t.dbmu.Lock()
	defer t.dbmu.Unlock()
	c := &t.db.Config
	if c.SaveDirs == nil {
		c.SaveDirs = map[string][]string{}
	}
	if c.IgnoreDirs == nil {
		c.IgnoreDirs = map[string][]string{}
	}
	switch op {
	case "add":
		fi, err := os.Stat(path)
		if err != nil || !fi.IsDir() {
			return fmt.Errorf(T("không tìm thấy thư mục %s"), path)
		}
		if !contains(c.SaveDirs[app], path) {
			c.SaveDirs[app] = append(c.SaveDirs[app], path)
		}
	case "remove":
		var keep []string
		for _, d := range c.SaveDirs[app] {
			if !strings.EqualFold(d, path) {
				keep = append(keep, d)
			}
		}
		c.SaveDirs[app] = keep
		for _, d := range t.detect[app] {
			if strings.EqualFold(d, path) && !contains(c.IgnoreDirs[app], d) {
				c.IgnoreDirs[app] = append(c.IgnoreDirs[app], d)
			}
		}
	}
	t.saveCacheAt = time.Time{}
	t.save()
	return nil
}

func (t *Tracker) SetConfig(c Config) error {
	if c.SteamPath != "" {
		chk := checkSteamDir(c.SteamPath)
		if !chk.OK {
			return errors.New(chk.Error)
		}
		c.SteamPath = chk.Path
	}
	t.dbmu.Lock()
	cur := t.db.Config
	cur.SteamPath = c.SteamPath
	cur.ExtraDocs = c.ExtraDocs
	cur.Theme = c.Theme
	if c.Icons == "colour" || c.Icons == "plain" || c.Icons == "menu" {
		cur.Icons = c.Icons
	}
	cur.Telemetry = false // no tier-3 module ships with this build
	cur.AfkEnabled = c.AfkEnabled
	cur.AfkMinutes = c.AfkMinutes
	cur.BackupKeep = c.BackupKeep
	cur.BackupMaxMB = c.BackupMaxMB
	cur.MainAccount = strings.TrimSpace(c.MainAccount)
	cur.Offline = c.Offline
	cur.MidOff, cur.MidMinutes, cur.MidDays = c.MidOff, c.MidMinutes, c.MidDays
	cur.ShowSpoilers, cur.HideTabs = c.ShowSpoilers, c.HideTabs
	mirror := strings.TrimSpace(c.MirrorDir)
	if mirror != cur.MirrorDir {
		if err := checkMirror(mirror, t.backupRoot); err != nil {
			t.dbmu.Unlock()
			return err
		}
		cur.MirrorDir = mirror
	}
	// the Riot ID, its key and the Chess.com name have their own endpoints
	// phone access and its PIN change only through SetRemote
	if c.Lang == "vi" || c.Lang == "en" || c.Lang == "de" {
		cur.Lang = c.Lang
	}
	t.db.Config = cur
	setLang(cur.Lang)
	t.applyConfig()
	t.save()
	t.dbmu.Unlock()
	go t.mirrorAll()
	return nil
}

type exportFile struct {
	App     string        `json:"app"`
	Version string        `json:"version"`
	Config  Config        `json:"config"`
	Manual  []ManualEntry `json:"manual"`
}

// Export serializes while holding the lock: the data holds maps the background loop keeps writing.
func (t *Tracker) Export() ([]byte, error) {
	t.dbmu.Lock()
	defer t.dbmu.Unlock()
	cfg := t.db.Config
	cfg.RemotePIN = "" // the phone PIN is not part of a settings file
	cfg = scrubConfig(cfg)
	return json.MarshalIndent(exportFile{App: "GameLog", Version: Version, Config: cfg, Manual: t.db.Manual}, "", " ")
}

func (t *Tracker) Import(x exportFile) {
	t.dbmu.Lock()
	ids := map[string]bool{}
	for _, e := range t.db.Manual {
		ids[e.ID] = true
	}
	for _, e := range x.Manual {
		if !ids[e.ID] {
			t.db.Manual = append(t.db.Manual, e)
		}
	}
	t.mergeConfig(x.Config)
	t.applyConfig()
	t.save()
	t.dbmu.Unlock()
}

// mergeConfig takes settings from an imported file: folders are added, scalar settings replace ours when set.
func (t *Tracker) mergeConfig(x Config) {
	c := &t.db.Config
	if x.SteamPath != "" {
		c.SteamPath = x.SteamPath
	}
	if x.Lang == "vi" || x.Lang == "en" || x.Lang == "de" {
		c.Lang = x.Lang
		setLang(c.Lang)
	}
	c.AfkEnabled = x.AfkEnabled // always in files since 1.2; older files leave it off, the default
	if x.AfkMinutes > 0 {
		c.AfkMinutes = x.AfkMinutes
	}
	if x.BackupKeep > 0 {
		c.BackupKeep = x.BackupKeep
	}
	if x.BackupMaxMB > 0 {
		c.BackupMaxMB = x.BackupMaxMB
	}
	if x.MainAccount != "" {
		c.MainAccount = x.MainAccount
	}
	if c.SaveDirs == nil {
		c.SaveDirs = map[string][]string{}
	}
	for app, ds := range x.SaveDirs {
		for _, d := range ds {
			if !contains(c.SaveDirs[app], d) {
				c.SaveDirs[app] = append(c.SaveDirs[app], d)
			}
		}
	}
	if c.IgnoreDirs == nil {
		c.IgnoreDirs = map[string][]string{}
	}
	for app, ds := range x.IgnoreDirs {
		for _, d := range ds {
			if !contains(c.IgnoreDirs[app], d) {
				c.IgnoreDirs[app] = append(c.IgnoreDirs[app], d)
			}
		}
	}
	for _, d := range x.ExtraDocs {
		if !contains(c.ExtraDocs, d) {
			c.ExtraDocs = append(c.ExtraDocs, d)
		}
	}
	if x.Theme != "" {
		c.Theme = x.Theme
	}
}

// Claim marks (or unmarks) an achievement as done by you, for ones someone else unlocked on the account first.
func (t *Tracker) Claim(app, api string, on bool) {
	t.dbmu.Lock()
	if on {
		setMine(t.db.Claims, app, api, time.Now().Unix())
	} else if t.db.Claims[app] != nil {
		delete(t.db.Claims[app], api)
	}
	t.save()
	t.dbmu.Unlock()
}

type fullExport struct {
	App     string    `json:"app"`
	Version string    `json:"version"`
	Kind    string    `json:"kind"`
	DB      persisted `json:"db"`
}

func (t *Tracker) ExportFull() ([]byte, error) {
	t.dbmu.Lock()
	defer t.dbmu.Unlock()
	db := t.db
	db.Config.RemotePIN = ""
	db.Config = scrubConfig(db.Config)
	db.RemoteTokens = nil // logged-in phone sessions are not exported
	return json.MarshalIndent(fullExport{App: "GameLog", Version: Version, Kind: "full", DB: db}, "", " ")
}

// ImportFull merges a full export into the current data (nothing is deleted).
func (t *Tracker) ImportFull(x fullExport) int {
	t.dbmu.Lock()
	defer t.dbmu.Unlock()
	key := func(s Session) string { return s.App + "|" + fmt.Sprint(s.Start) }
	added := 0
	mergeS := func(dst *[]Session, src []Session) {
		seen := map[string]bool{}
		for _, s := range *dst {
			seen[key(s)] = true
		}
		for _, s := range src {
			if !seen[key(s)] {
				*dst = append(*dst, s)
				added++
			}
		}
	}
	mergeS(&t.db.Sessions, x.DB.Sessions)
	mergeS(&t.db.ProcSessions, x.DB.ProcSessions)
	ids := map[string]bool{}
	for _, e := range t.db.Manual {
		ids[e.ID] = true
	}
	for _, e := range x.DB.Manual {
		if !ids[e.ID] {
			t.db.Manual = append(t.db.Manual, e)
		}
	}
	for _, pair := range []struct{ dst, src map[string]map[string]int64 }{{t.db.SnapMine, x.DB.SnapMine}, {t.db.CounterAt, x.DB.CounterAt}, {t.db.Claims, x.DB.Claims}} {
		for app, m := range pair.src {
			for api, at := range m {
				setMine(pair.dst, app, api, at)
			}
		}
	}
	t.db.Gaps = dedupGaps(append(t.db.Gaps, x.DB.Gaps...))
	for app, m := range x.DB.Mine {
		if t.db.Mine[app] == nil {
			t.db.Mine[app] = map[string]float64{}
		}
		for k, v := range m {
			if v > t.db.Mine[app][k] {
				t.db.Mine[app][k] = v
			}
		}
	}
	for id, n := range x.DB.Names { // names of games no longer installed
		if t.db.Names[id] == "" {
			t.db.Names[id] = n
		}
	}
	t.mergeConfig(x.DB.Config)
	t.applyConfig()
	if x.DB.TrackingSince > 0 && x.DB.TrackingSince < t.db.TrackingSince {
		t.db.TrackingSince = x.DB.TrackingSince
	}
	t.save()
	return added
}

func (t *Tracker) gameName(app string) string {
	if st, _ := t.State(); st != nil {
		for _, g := range st.Games {
			if g.ID == app {
				return g.Name
			}
		}
	}
	return app
}

func (t *Tracker) BackupNow(app string) (string, error) {
	t.dbmu.Lock()
	fs := t.saveFilesFor(app)
	acct := activeSteamAccount()
	if acct == "" {
		acct = mostRecentAccount(t.env)
	}
	t.dbmu.Unlock()
	if len(fs) == 0 {
		return "", errors.New(T("chưa tìm thấy file save nào của game này"))
	}
	id, err := t.makeBackupAcct(app, t.gameName(app), "manual", acct, fs, nil, true, "")
	return id, err
}

// dedupGaps sorts gaps and drops exact repeats (importing the same backup twice).
func dedupGaps(gs []Gap) []Gap {
	sort.Slice(gs, func(i, j int) bool {
		if gs[i].From != gs[j].From {
			return gs[i].From < gs[j].From
		}
		return gs[i].To < gs[j].To
	})
	out := make([]Gap, 0, len(gs))
	for i, g := range gs {
		if g.To <= g.From || (i > 0 && g == gs[i-1]) { // reversed gaps from older versions are dropped too
			continue
		}
		out = append(out, g)
	}
	if len(out) > 3000 {
		out = out[len(out)-3000:]
	}
	return out
}

// ensureShortcut puts a GameLog shortcut on the desktop once (again only when the way it is made changes),
// so deleting it yourself is respected.
func (t *Tracker) ensureShortcut() {
	const ver = 1
	t.dbmu.Lock()
	done := t.db.ShortcutVer >= ver
	t.dbmu.Unlock()
	if done || t.env.Dev || otherInstall { // the owner trying the shared build keeps his own GameLog.lnk
		return
	}
	ico := filepath.Join(t.env.DataDir, "gamelog-app.ico") // not the tray's file, written at the same moment
	if err := os.WriteFile(ico, makeIcon(), 0o644); err != nil {
		log.Printf("shortcut icon: %v", err)
		return
	}
	if err := createDesktopShortcut(exePath(), ico); err != nil {
		log.Printf("desktop shortcut: %v", err)
		return
	}
	log.Printf("desktop shortcut created for %s", exePath())
	t.dbmu.Lock()
	t.db.ShortcutVer = ver
	t.save()
	t.dbmu.Unlock()
}
