package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func writeLog(t *testing.T, dir, body string) string {
	t.Helper()
	p := filepath.Join(dir, "gameprocess_log.txt")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestParseProcessLogLauncherAndRestart(t *testing.T) {
	dir := t.TempDir()
	p := writeLog(t, dir, strings.Join([]string{
		`[2026-06-30 13:20:32] AppID 1245620 adding PID 1 as a tracked process ""C:\Steam\steamapps\common\ELDEN RING\Game\start_protected_game.exe""`,
		`[2026-06-30 13:20:46] AppID 1245620 no longer tracking PID 1, exit code 0`,
		`[2026-06-30 13:20:46] Remove 1245620 from running list`,
		`[2026-06-30 13:20:49] AppID 1245620 adding PID 2 as a tracked process ""C:\Steam\steamapps\common\ELDEN RING\Game\eldenring.exe""`,
		`[2026-06-30 14:20:49] AppID 1245620 no longer tracking PID 2, exit code 0`,
		// a game left "open" when Steam restarted must end at the last line before the restart
		`[2026-06-30 15:00:00] AppID 814380 adding PID 3 as a tracked process ""C:\Steam\steamapps\common\Sekiro\sekiro.exe""`,
		`[2026-06-30 15:30:00] SSGL: something`,
		`[2026-07-01 09:00:00] Client version: 1`,
		`[2026-07-01 09:00:01] AppID 2638890 adding PID 4 as a tracked process ""C:\Steam\steamapps\common\OnimushaWotS\x.exe""`,
	}, "\n"))
	ss, names := ParseProcessLog([]string{p})
	if names["1245620"] != "ELDEN RING" {
		t.Fatalf("folder name: %q", names["1245620"])
	}
	var er, sek, live []Session
	for _, s := range ss {
		switch s.App {
		case "1245620":
			er = append(er, s)
		case "814380":
			sek = append(sek, s)
		case "2638890":
			live = append(live, s)
		}
	}
	if len(er) != 1 || er[0].End-er[0].Start != 3600+17 {
		t.Fatalf("launcher hop should merge into one session, got %+v", er)
	}
	if len(sek) != 1 || sek[0].End-sek[0].Start != 1800 {
		t.Fatalf("session open across a Steam restart should end at the last line, got %+v", sek)
	}
	if len(live) != 1 || !live[0].Live {
		t.Fatalf("open session at end of log should be live, got %+v", live)
	}
}

func TestCutGapsSplitsAroundSleep(t *testing.T) {
	s := []Session{{App: "1", Start: 1000, End: 10000, Slots: []string{"slot"}}}
	out := CutGaps(s, []Gap{{From: 2000, To: 8000, Kind: "sleep"}})
	if len(out) != 2 {
		t.Fatalf("want 2 pieces, got %+v", out)
	}
	if out[0].End != 2000 || out[1].Start != 8000 {
		t.Fatalf("bad split %+v", out)
	}
	if len(out[0].Slots) != 0 || len(out[1].Slots) != 1 {
		t.Fatalf("slots should stay on the last piece only: %+v", out)
	}
	// a gap covering everything removes the session
	if got := CutGaps(s, []Gap{{From: 0, To: 20000}}); len(got) != 0 {
		t.Fatalf("fully covered session should vanish, got %+v", got)
	}
}

func TestCleanSessionsMergesAndCaps(t *testing.T) {
	ss := CleanSessions([]Session{
		{App: "1", Start: 0, End: 1000, Source: "steam"},
		{App: "1", Start: 1100, End: 2000, Source: "process", Account: "42", Slots: []string{"a"}},
		{App: "1", Start: 100000, End: 100030}, // 30 s blip
		{App: "2", Start: 0, End: 20 * 3600},   // left open overnight
	})
	if len(ss) != 2 {
		t.Fatalf("want 2 sessions, got %+v", ss)
	}
	for _, s := range ss {
		if s.App == "1" && (s.End != 2000 || s.Account != "42" || s.Source != "steam+process") {
			t.Fatalf("merge lost data: %+v", s)
		}
		if s.App == "2" && s.End-s.Start != 10*3600 {
			t.Fatalf("long session should be capped at 10h: %+v", s)
		}
	}
}

func TestAccountAround(t *testing.T) {
	marks := []acctMark{{from: 1000, to: 5000, acct: "A"}, {from: 20000, to: 20500, acct: "B"}}
	cases := map[int64]string{3000: "A", 5000 + 3600: "A", 19800: "B", 60000: ""}
	for at, want := range cases {
		if got := accountAround(marks, at); got != want {
			t.Errorf("accountAround(%d) = %q, want %q", at, got, want)
		}
	}
}

func TestBinaryKV(t *testing.T) {
	var b []byte
	b = append(b, 0x00)
	b = append(b, "cache\x00"...)
	b = append(b, 0x02)
	b = append(b, "data\x00"...)
	b = binary.LittleEndian.AppendUint32(b, 5)
	b = append(b, 0x01)
	b = append(b, "name\x00hello\x00"...)
	b = append(b, 0x08, 0x08)
	pos := 0
	kv, err := parseBinKV(b, &pos)
	if err != nil {
		t.Fatal(err)
	}
	if kv.Map("cache").Int("data") != 5 || kv.Str("cache", "name") != "hello" {
		t.Fatalf("parsed %+v", kv)
	}
}

func TestClassifyAch(t *testing.T) {
	cases := map[string]string{
		"Defeat Daidara.": "boss",
		"Defeat 50 foes while in the Blazing State.":         "kynang",
		"Complete the game on difficulty level \"Carnage\".": "kho",
		"Collect all the Genma notes.":                       "suutam",
		"Complete Chapter 3.":                                "cottruyen",
		"Complete your first Chance Encounter.":              "phu",
	}
	for desc, want := range cases {
		if got := classifyAch("", desc); got != want {
			t.Errorf("classify(%q) = %s, want %s", desc, got, want)
		}
	}
}

func TestBackupRestoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	env := DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data"))
	tr := NewTracker(env)
	save := filepath.Join(dir, "saves", "slot1.sav")
	os.MkdirAll(filepath.Dir(save), 0o755)
	os.WriteFile(save, []byte("version one"), 0o644)

	id, err := tr.makeBackup("42", "Test", "auto", []string{save}, []string{"slot1"}, false, "")
	if err != nil || id == "" {
		t.Fatalf("first backup: %q %v", id, err)
	}
	if again, _ := tr.makeBackup("42", "Test", "auto", []string{save}, nil, false, ""); again != "" {
		t.Fatalf("identical content should be skipped, got %q", again)
	}
	time.Sleep(1100 * time.Millisecond)
	os.WriteFile(save, []byte("version two"), 0o644)
	if _, err := tr.restoreBackup("42", id); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(save); string(b) != "version one" {
		t.Fatalf("restore wrote %q", b)
	}
	list := tr.listBackups("42")
	pre := 0
	for _, b := range list {
		if strings.HasPrefix(b.ID, "pre_restore_") {
			pre++
		}
	}
	if pre != 1 {
		t.Fatalf("restore must keep a pre_restore copy, backups: %+v", list)
	}
	if _, err := tr.restoreBackup("42", "../evil"); err == nil {
		t.Fatal("path tricks in the id must be refused")
	}
}

func TestPersonaNeedsRealData(t *testing.T) {
	p := BuildPersona(PersonaInput{App: "1", Play: PlayStats{Hours: 10, Sessions: 5}})
	if p.Name != T("Chưa rõ phong cách") {
		t.Fatalf("no data must not produce a style, got %q", p.Name)
	}
	// Issen exists only in Onimusha: Way of the Sword (2638890)
	man := []ManualEntry{{App: "2638890", Kind: "issen", Count: 60, At: 1}, {App: "2638890", Kind: "death_boss", Name: "X", Count: 5, At: 1}}
	act := BuildActionStats("2638890", nil, nil, man)
	p = BuildPersona(PersonaInput{App: "2638890", Play: PlayStats{Hours: 10, Sessions: 5}, Action: act, Manual: man, CoveredHours: 2})
	if p.Name != T("Nghiện mạo hiểm") {
		t.Fatalf("30 Issen per covered hour should read as risky, got %q %+v", p.Name, p.Axes)
	}
	// the same entries on another game must not count as Issen
	man = []ManualEntry{{App: "1", Kind: "issen", Count: 60, At: 1}}
	if v, ok := actionNum(BuildActionStats("1", nil, nil, man), "issen"); ok {
		t.Fatalf("Issen must not be read for another game, got %v", v)
	}
}

// Every string wrapped in T() must have an English and German translation.
func TestCatalogCoversSource(t *testing.T) {
	re := regexp.MustCompile(`T\("((?:[^"\\]|\\.)*)"\)`)
	files, _ := filepath.Glob("*.go")
	missing := map[string]bool{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || f == "i18n.go" {
			continue
		}
		b, _ := os.ReadFile(f)
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			s := strings.ReplaceAll(strings.ReplaceAll(m[1], `\"`, `"`), `\\`, `\`)
			if e, ok := catalog[s]; !ok || e[0] == "" || e[1] == "" {
				missing[s] = true
			}
		}
	}
	// package-level labels translated at use
	for _, m := range [][]string{statLabelValues(), genreValues(), missingValues(), kindValues(), fieldValues(), axisValues()} {
		for _, s := range m {
			if e, ok := catalog[s]; !ok || e[0] == "" || e[1] == "" {
				missing[s] = true
			}
		}
	}
	for s := range missing {
		t.Errorf("no translation for %q", s)
	}
}

func statLabelValues() (out []string) {
	for _, m := range statLabelsVI {
		for _, v := range m {
			out = append(out, v)
		}
	}
	return
}
func genreValues() (out []string) {
	for _, v := range genreOf {
		out = append(out, v)
	}
	return append(out, "Khác")
}
func missingValues() (out []string) {
	for _, v := range missingNotes {
		out = append(out, v)
	}
	return
}
func kindValues() (out []string) {
	for _, k := range ManualKinds {
		out = append(out, k.Label)
	}
	return
}
func fieldValues() (out []string) {
	for _, f := range actionFields {
		out = append(out, f.group, f.label)
	}
	return
}
func axisValues() (out []string) {
	for _, a := range axisNames {
		out = append(out, a.name)
	}
	return
}

func TestOlderLogNeverLive(t *testing.T) {
	dir := t.TempDir()
	prev := filepath.Join(dir, "gameprocess_log.previous.txt")
	os.WriteFile(prev, []byte(strings.Join([]string{
		`[2026-06-30 13:00:00] AppID 814380 adding PID 3 as a tracked process ""C:\Steam\steamapps\common\Sekiro\sekiro.exe""`,
		`[2026-06-30 13:45:00] SSGL: last line of the old log`,
	}, "\n")), 0o644)
	cur := writeLog(t, dir, `[2026-07-01 09:00:00] Client version: 1`)
	ss, _ := ParseProcessLog([]string{prev, cur})
	if len(ss) != 1 || ss[0].Live || ss[0].End-ss[0].Start != 45*60 {
		t.Fatalf("a session left open in the previous log must end at its last line, got %+v", ss)
	}
}

func TestSessionChangesComparesEachAccountWithItself(t *testing.T) {
	startAch := map[string]map[string]bool{"A": {}, "B": {"BOSS1": true}}
	startStats := map[string]map[string]float64{"A": {"kills": 10}, "B": {"kills": 50}}
	gs := &GameStats{perAcct: map[string]acctSnap{
		"A": {unlocked: map[string]bool{"BOSS2": true}, stats: map[string]float64{"kills": 12}},
		"B": {unlocked: map[string]bool{"BOSS1": true}, stats: map[string]float64{"kills": 50}},
		// an account whose file appeared during the session (first login) proves nothing
		"C": {unlocked: map[string]bool{"BOSS3": true}, stats: map[string]float64{"kills": 999}},
	}}
	delta, unlocked := sessionChanges(startAch, startStats, gs)
	if len(unlocked) != 1 || unlocked[0] != "BOSS2" {
		t.Fatalf("only the playing account's new unlock is yours, got %v", unlocked)
	}
	if delta["kills"] != 2 {
		t.Fatalf("stat delta must not mix accounts, got %v", delta)
	}
}

func TestDedupGaps(t *testing.T) {
	g := []Gap{{100, 200, "sleep"}, {50, 60, "afk"}, {100, 200, "sleep"}, {50, 60, "afk"}}
	out := dedupGaps(g)
	if len(out) != 2 || out[0].From != 50 || out[1].From != 100 {
		t.Fatalf("got %+v", out)
	}
}

func TestBackupNeverWritesPartialZip(t *testing.T) {
	dir := t.TempDir()
	tr := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	ok := filepath.Join(dir, "saves", "slot1.sav")
	locked := filepath.Join(dir, "saves", "slot2.sav") // a directory: exists but cannot be read as a file
	os.MkdirAll(locked, 0o755)
	os.WriteFile(ok, []byte("data"), 0o644)
	if id, err := tr.makeBackup("42", "Test", "auto", []string{ok, locked}, nil, false, ""); err == nil || id != "" {
		t.Fatalf("unreadable save must fail the backup, got %q %v", id, err)
	}
	ms, _ := filepath.Glob(filepath.Join(dir, "data", "backups", "42", "*"))
	if len(ms) != 0 {
		t.Fatalf("no zip or temp file may remain, found %v", ms)
	}
	if tr.db.BackupMark["42"] != "" {
		t.Fatal("a failed backup must not mark the content as saved")
	}
}

func TestNoHeartbeatWriteWhenIdle(t *testing.T) {
	dir := t.TempDir()
	tr := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	tr.appDirs, tr.watchable = map[string]string{}, map[string]bool{}
	for i := 0; i < 3; i++ {
		tr.tickProcesses()
	}
	if _, err := os.Stat(filepath.Join(dir, "data", "gamelog.json")); err == nil {
		t.Fatal("nothing should be written while no game runs")
	}
}

func TestShutdownClosesRunningSessions(t *testing.T) {
	dir := t.TempDir()
	tr := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	tr.procOpen["42"] = &procSess{start: time.Now().Unix() - 600, lastSeen: time.Now().Unix()}
	tr.db.OpenProc = []openProcRec{{App: "42", Start: time.Now().Unix() - 600}}
	tr.Shutdown()
	if len(tr.db.ProcSessions) != 1 || tr.db.ProcSessions[0].Abrupt || len(tr.db.OpenProc) != 0 {
		t.Fatalf("quit must store a normal session and clear the heartbeat, got %+v / %+v", tr.db.ProcSessions, tr.db.OpenProc)
	}
	tr2 := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	for _, s := range tr2.db.ProcSessions {
		if s.Abrupt {
			t.Fatal("next start must not see an abrupt session")
		}
	}
}

func TestExportWhileRebuilding(t *testing.T) {
	dir := t.TempDir()
	tr := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	done := make(chan bool)
	go func() {
		for i := 0; i < 20; i++ {
			tr.Rebuild()
			tr.Claim("42", "ACH_"+string(rune('A'+i)), true)
		}
		done <- true
	}()
	for i := 0; i < 50; i++ {
		if _, err := tr.ExportFull(); err != nil {
			t.Fatal(err)
		}
		if _, err := tr.Export(); err != nil {
			t.Fatal(err)
		}
	}
	<-done
}

func TestAfkKeepsGameLive(t *testing.T) {
	dir := t.TempDir()
	tr := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	now := time.Now().Unix()
	tr.procOpen["42"] = &procSess{start: now - 1200, lastSeen: now}
	tr.afkFrom = now - 600 // away for the last 10 minutes
	tr.Rebuild()
	st, _ := tr.State()
	if len(st.Live) != 1 || st.Live[0].App != "42" || !st.Live[0].Afk {
		t.Fatalf("an AFK game is still running, got %+v", st.Live)
	}
	var mins float64
	for _, s := range st.Sessions {
		if s.App == "42" {
			mins += s.Minutes()
		}
	}
	if mins < 9 || mins > 11 {
		t.Fatalf("only the 10 active minutes count, got %.1f", mins)
	}
	if a := st.Live[0].Active; a < 590 || a > 610 {
		t.Fatalf("the clock should stand at the 10 active minutes, got %ds", a)
	}
	paused := false
	for _, s := range st.Sessions {
		if s.App == "42" && s.Paused {
			paused = true
		}
	}
	if !paused {
		t.Fatal("the piece cut by AFK should be marked paused")
	}
	for _, g := range st.Games {
		if g.ID == "42" && !g.Play.Live {
			t.Fatal("the game list should still show the game as running")
		}
	}
	if len(tr.prevLive) != 0 {
		t.Fatal("a watched game must not be queued for the log-based backup")
	}
}

func TestVersionCompareAndMarker(t *testing.T) {
	if !versionLess("1.0.0", "1.2.1") || !versionLess("1.2", "1.2.1") || versionLess("1.10.0", "1.9.9") || versionLess("1.2.1", "1.2.1") {
		t.Fatal("versionLess")
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "GameLog.exe")
	os.WriteFile(p, []byte("xx"+versionMarker+"yy"), 0o644)
	if r := exeRelease(p); r.Version != Version || r.Build != 0 {
		t.Fatalf("marker not read: %+v", r)
	}
	// a later build of the same version replaces the earlier one, never the other way round
	os.WriteFile(p, []byte("GAMELOG_BUILD=0;xx"+versionMarker+"yyGAMELOG_BUILD=20261221093000;"), 0o644)
	r := exeRelease(p)
	if r.Build != 20261221093000 {
		t.Fatalf("build not read: %+v", r)
	}
	if !(release{"2.0", 1}).older(release{"2.0", 2}) || (release{"2.0", 2}).older(release{"2.0", 2}) || (release{"2.0", 2}).older(release{"2.0", 1}) ||
		!(release{"1.7.0", 9}).older(release{"2.0", 0}) || (release{"2.1", 0}).older(release{"2.0", 9}) {
		t.Fatal("release order")
	}
	for name, want := range map[string]bool{"GameLog.exe": true, "GameLog-1.2.1.exe": true, "gamelog-1.1.exe": true, "GameLogger.exe": false, "GameLog-setup.exe": false} {
		if reGameLogExe.MatchString(name) != want {
			t.Fatalf("%s", name)
		}
	}
}

func TestImportKeepsSettingsAndNames(t *testing.T) {
	dir := t.TempDir()
	tr := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	tr.Import(exportFile{App: "GameLog", Config: Config{Lang: "de", AfkEnabled: true, AfkMinutes: 7, BackupKeep: 9, BackupMaxMB: 2048}})
	c := tr.db.Config
	if c.Lang != "de" || !c.AfkEnabled || c.AfkMinutes != 7 || c.BackupKeep != 9 || c.BackupMaxMB != 2048 {
		t.Fatalf("settings lost on import: %+v", c)
	}
	setLang("vi")
	var x fullExport
	x.DB.Names = map[string]string{"777": "Old Game"}
	x.DB.Config = Config{SaveDirs: map[string][]string{"777": {"D:/saves"}}}
	tr.ImportFull(x)
	if tr.db.Names["777"] != "Old Game" || len(tr.db.Config.SaveDirs["777"]) != 1 {
		t.Fatalf("full import must bring names and save folders: %+v %+v", tr.db.Names, tr.db.Config.SaveDirs)
	}
}

func TestAppRequiredOnGameEndpoints(t *testing.T) {
	dir := t.TempDir()
	tr := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	srv := httptest.NewServer(tr.Handler(func() {}))
	defer srv.Close()
	for _, path := range []string{"/api/claim?api=X&on=1", "/api/backup-now", "/api/restore?id=x", "/api/savedir?op=add&path=/tmp", "/api/claim?app=1/2&api=X"} {
		r, err := http.Post(srv.URL+path, "application/json", nil)
		if err != nil {
			t.Fatal(err)
		}
		var out map[string]any
		json.NewDecoder(r.Body).Decode(&out)
		r.Body.Close()
		if out["ok"] != false {
			t.Fatalf("%s must be refused without a valid app id, got %v", path, out)
		}
	}
	if len(tr.db.Claims[""]) != 0 {
		t.Fatal("no claim may be stored under an empty app")
	}
}

func TestAutoBackupShowsUp(t *testing.T) {
	dir := t.TempDir()
	tr := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	save := filepath.Join(dir, "s.sav")
	os.WriteFile(save, []byte("x"), 0o644)
	tr.Rebuild()
	tr.dbmu.Lock()
	tr.scheduleBackup("42", "Test", "", "auto", []string{save}, nil)
	tr.dbmu.Unlock()
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if st, _ := tr.State(); st != nil && st.BackupFiles == 1 {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatal("the page should learn about an automatic backup without waiting for another rebuild")
}

func TestAfkStartRebuildsAndStaysInsideTheGame(t *testing.T) {
	dir := t.TempDir()
	tr := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	tr.db.Config.AfkEnabled, tr.db.Config.AfkMinutes = true, 5
	now := time.Now().Unix()
	tr.procOpen["42"] = &procSess{start: now - 120, lastSeen: now}
	defer func(f func() int64) { idleFn = f }(idleFn)
	idleFn = func() int64 { return 3600 } // idle since before the game started
	tr.lastWall = time.Now()
	if !tr.noteClock() {
		t.Fatal("going AFK must trigger a rebuild so the page stops the clock")
	}
	if tr.afkFrom < now-120 {
		t.Fatalf("AFK may not start before the game did: %d < %d", tr.afkFrom, now-120)
	}
}

func TestSettingsTakeEffectWithoutRestart(t *testing.T) {
	dir := t.TempDir()
	tr := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	base := len(tr.env.Documents)
	extra := filepath.Join(dir, "MoreDocs")
	if err := tr.SetConfig(Config{ExtraDocs: []string{extra}}); err != nil {
		t.Fatal(err)
	}
	if len(tr.env.Documents) != base+1 {
		t.Fatalf("extra folder not added: %v", tr.env.Documents)
	}
	tr.SetConfig(Config{})
	if len(tr.env.Documents) != base {
		t.Fatalf("removed folder must be dropped at once: %v", tr.env.Documents)
	}
	tr.mergeConfig(Config{AfkEnabled: true}) // minutes left at the default
	if !tr.db.Config.AfkEnabled {
		t.Fatal("AFK on must survive an import without minutes")
	}
}

func TestFingerprintWhileChangingSettings(t *testing.T) {
	dir := t.TempDir()
	tr := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	done := make(chan bool)
	go func() {
		for i := 0; i < 50; i++ {
			tr.SetConfig(Config{ExtraDocs: []string{filepath.Join(dir, fmt.Sprint(i))}})
			tr.SetSaveDir("42", dir, "add")
		}
		done <- true
	}()
	for i := 0; i < 50; i++ {
		tr.fingerprint([]string{"42"})
		tr.refreshAppDirs()
	}
	<-done
}

func TestReversedGapIsIgnored(t *testing.T) {
	ss := []Session{{App: "42", Start: 1000, End: 5000}}
	out := CutGaps(ss, []Gap{{From: 3000, To: 2000, Kind: "afk"}})
	total := int64(0)
	for _, s := range out {
		total += s.End - s.Start
	}
	if len(out) != 1 || total != 4000 {
		t.Fatalf("a reversed gap must not split or duplicate play time, got %+v", out)
	}
	dir := t.TempDir()
	tr := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	tr.db.Config.AfkEnabled, tr.db.Config.AfkMinutes = true, 60 // raised while AFK
	now := time.Now().Unix()
	tr.procOpen["42"] = &procSess{start: now - 120, lastSeen: now}
	tr.afkFrom = now - 60
	defer func(f func() int64) { idleFn = f }(idleFn)
	idleFn = func() int64 { return 600 } // below the new limit, but older than afkFrom
	tr.lastWall = time.Now()
	tr.noteClock()
	for _, g := range tr.db.Gaps {
		if g.To <= g.From {
			t.Fatalf("reversed gap stored: %+v", g)
		}
	}
	if len(dedupGaps([]Gap{{5, 3, "afk"}, {1, 2, "afk"}})) != 1 {
		t.Fatal("dedupGaps must drop reversed gaps")
	}
}

func TestSaveBackupFoldersAndAccounts(t *testing.T) {
	if appOfDir("ELDEN RING (1245620)") != "1245620" || appOfDir("42") != "42" || appOfDir("Notes") != "" {
		t.Fatal("appOfDir")
	}
	if n := niceDirName("UNCHARTED™: Legacy of Thieves", "1659420"); n != "UNCHARTED Legacy of Thieves (1659420)" {
		t.Fatalf("niceDirName: %q", n)
	}
	files := []string{
		`C:\Steam\userdata\111\42\remote\a.sav`,
		`C:\Steam\userdata\222\42\remote\a.sav`,
		`C:\Users\x\AppData\Roaming\Game\76561197960266839\b.sav`, // SteamID64 of 1111
		`C:\Users\x\AppData\Roaming\Game\common.sav`,
	}
	got := filesOfAccount(files, "111")
	if len(got) != 2 || got[0] != files[0] || got[1] != files[3] {
		t.Fatalf("only account 111's and shared saves: %v", got)
	}
	if r := remapPath(files[0], "111", "333"); r != `C:\Steam\userdata\333\42\remote\a.sav` {
		t.Fatalf("remap userdata: %s", r)
	}
	if r := remapPath(files[2], "1111", "2222"); r != `C:\Users\x\AppData\Roaming\Game\76561197960267950\b.sav` {
		t.Fatalf("remap steamid64: %s", r)
	}
}

func TestMainAccountIsNotBackedUp(t *testing.T) {
	defer func(m string) { presetMain = m }(presetMain)
	presetMain = "PlayerOne"
	dir := t.TempDir()
	tr := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	if tr.db.Config.MainAccount != presetMain {
		t.Fatalf("default main account: %q", tr.db.Config.MainAccount)
	}
	tr.accounts = map[string]Account{"111": {AccountID: "111", Login: "phuc", Persona: "PlayerOne"}, "222": {AccountID: "222", Login: "shared", Persona: "x"}}
	save := filepath.Join(dir, "s.sav")
	os.WriteFile(save, []byte("x"), 0o644)
	tr.dbmu.Lock()
	tr.scheduleBackup("42", "Test", "111", "auto", []string{save}, nil)
	tr.dbmu.Unlock()
	time.Sleep(4 * time.Second)
	if len(tr.listBackups("42")) != 0 {
		t.Fatal("the main account's games must not be backed up automatically")
	}
	tr.dbmu.Lock()
	tr.scheduleBackup("42", "Test", "222", "auto", []string{save}, nil)
	tr.dbmu.Unlock()
	time.Sleep(4 * time.Second)
	bs := tr.listBackups("42")
	if len(bs) != 1 || bs[0].Account != "222" {
		t.Fatalf("a shared account's game must be backed up with its account, got %+v", bs)
	}
}

func TestRestoreIntoAnotherAccount(t *testing.T) {
	dir := t.TempDir()
	tr := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	old := filepath.Join(dir, "Steam", "userdata", "111", "42", "remote", "slot.sav")
	os.MkdirAll(filepath.Dir(old), 0o755)
	os.WriteFile(old, []byte("progress"), 0o644)
	id, err := tr.makeBackupAcct("42", "Test", "auto", "111", []string{old}, nil, false, "")
	if err != nil || id == "" {
		t.Fatal(err)
	}
	os.RemoveAll(filepath.Join(dir, "Steam", "userdata", "111")) // uninstalled, other account now
	if _, err := tr.restoreBackupTo("42", id, "222"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "Steam", "userdata", "222", "42", "remote", "slot.sav"))
	if err != nil || string(b) != "progress" {
		t.Fatalf("save should land in account 222's folder: %q %v", b, err)
	}
	rl := tr.restoreList(map[string]bool{}, map[string]bool{})
	if len(rl) != 1 || rl[0].App != "42" || !rl[0].Backups[0].Remappable {
		t.Fatalf("restore tab should list the game: %+v", rl)
	}
}

func TestMigrateOldBackups(t *testing.T) {
	dir := t.TempDir()
	from, to := filepath.Join(dir, "old"), filepath.Join(dir, "new")
	os.MkdirAll(filepath.Join(from, "42"), 0o755)
	os.WriteFile(filepath.Join(from, "42", "a.zip"), []byte("z"), 0o644)
	os.MkdirAll(to, 0o755)
	migrateBackups(from, to)
	if _, err := os.Stat(filepath.Join(to, "42", "a.zip")); err != nil {
		t.Fatal("backup not moved")
	}
}

func TestIconIsValid(t *testing.T) {
	ico := makeIcon()
	if binary.LittleEndian.Uint16(ico[4:]) != 6 {
		t.Fatal("icon should hold 6 sizes")
	}
	os.WriteFile(filepath.Join(os.TempDir(), "gamelog-test.ico"), ico, 0o644)
}

func TestGenreBreakdownAddsUp(t *testing.T) {
	ss := []Session{{App: "1850570", Start: 1000, End: 1000 + 3*3600}, {App: "1659420", Start: 20000, End: 20000 + 3600}, {App: "999", Start: 40000, End: 40000 + 1800}}
	o := BuildOverall(ss, map[string]bool{"1850570": true, "1659420": true, "999": true}, map[string]string{})
	for _, g := range o.Genres {
		sum := 0.0
		for _, x := range g.Games {
			sum += x.Value
		}
		if len(g.Games) == 0 || math.Abs(sum-g.Value) > 1e-9 {
			t.Fatalf("genre %q: games %v do not add up to %v", g.Name, g.Games, g.Value)
		}
	}
	if o.Genres[0].Games[0].Name != "1850570" {
		t.Fatalf("the most played game must come first: %v", o.Genres[0].Games)
	}
}
