package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func newTestTracker(t *testing.T) (*Tracker, string) {
	t.Helper()
	old := ddBase
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/versions.json":
			fmt.Fprint(w, `["16.1.1","15.1.1"]`)
		case "/cdn/16.1.1/data/vi_VN/champion.json", "/cdn/16.1.1/data/en_US/champion.json":
			fmt.Fprint(w, `{"data":{"MonkeyKing":{"name":"Ngộ Không"}}}`)
		case "/cdn/16.1.1/img/champion/Ahri.png":
			_, _ = w.Write(png1)
		default:
			w.WriteHeader(403)
		}
	}))
	ddBase = srv.URL
	t.Cleanup(func() { srv.Close(); ddBase = old })
	dir := t.TempDir()
	return NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data"))), dir
}

func riotPart(puuid, name, champ string, team int, win bool, k, d, a int) map[string]any {
	return map[string]any{"puuid": puuid, "riotIdGameName": name, "riotIdTagline": "EUW", "championName": champ, "teamId": team, "win": win,
		"kills": k, "deaths": d, "assists": a, "champLevel": 18, "teamPosition": "MIDDLE", "goldEarned": 12345, "enemyMissingPings": 4, "item0": 3157,
		"pentaKills": 0, "doubleKills": 2, "gameEndedInSurrender": true, "challenges": map[string]any{"skillshotsHit": 31.0, "killParticipation": 0.6123456}}
}

func TestLeagueSync(t *testing.T) {
	testNet = true
	defer func() { testNet = false }()
	const key = "RGAPI-aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	var matches, tooMany atomic.Int32
	mux := http.NewServeMux()
	reply := func(w http.ResponseWriter, v any) { _ = json.NewEncoder(w).Encode(v) }
	mux.HandleFunc("/riot/account/v1/accounts/by-riot-id/", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Riot-Token") != key {
			w.WriteHeader(403)
			return
		}
		if r.URL.Path != "/riot/account/v1/accounts/by-riot-id/Người Chơi/TEST" {
			w.WriteHeader(404)
			return
		}
		reply(w, map[string]any{"puuid": "ME", "gameName": "Người Chơi", "tagLine": "TEST"})
	})
	mux.HandleFunc("/lol/summoner/v4/summoners/by-puuid/ME", func(w http.ResponseWriter, r *http.Request) {
		reply(w, map[string]any{"profileIconId": 7, "summonerLevel": 321})
	})
	mux.HandleFunc("/lol/league/v4/entries/by-puuid/ME", func(w http.ResponseWriter, r *http.Request) {
		reply(w, []any{map[string]any{"queueType": "RANKED_SOLO_5x5", "tier": "GOLD", "rank": "II", "leaguePoints": 40, "wins": 10, "losses": 9}})
	})
	mux.HandleFunc("/lol/match/v5/matches/by-puuid/ME/ids", func(w http.ResponseWriter, r *http.Request) {
		var ids []string
		if r.URL.Query().Get("start") == "0" {
			for i := 0; i < 100; i++ {
				ids = append(ids, fmt.Sprintf("EUW1_%d", 200-i))
			}
		} else if r.URL.Query().Get("start") == "100" {
			ids = []string{"EUW1_100", "EUW1_99"}
		}
		reply(w, ids)
	})
	mux.HandleFunc("/lol/match/v5/matches/EUW1_", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("/lol/match/v5/matches/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/lol/match/v5/matches/")
		if id == "EUW1_150" && tooMany.Add(1) == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(429)
			return
		}
		matches.Add(1)
		var n int64
		fmt.Sscanf(id, "EUW1_%d", &n)
		reply(w, map[string]any{"metadata": map[string]any{"matchId": id}, "info": map[string]any{"queueId": 450, "mapId": 12, "gameMode": "ARAM",
			"gameStartTimestamp": (1760000000 + n*3600) * 1000, "gameEndTimestamp": (1760000000 + n*3600 + 1100) * 1000, "gameDuration": 1100,
			"participants": []any{riotPart("ME", "Người Chơi", "Ahri", 100, n%2 == 0, 5, 3, 9), riotPart("A", "Bạn", "Jinx", 100, n%2 == 0, 1, 1, 1), riotPart("B", "Địch", "Zed", 200, n%2 == 1, 1, 1, 1)},
			"teams":        []any{map[string]any{"teamId": 100, "objectives": map[string]any{"tower": map[string]any{"kills": 4}}}}}})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	tr, _ := newTestTracker(t)
	tr.lol.base = srv.URL
	if err := tr.SetLol("Người Chơi", "euw1", ""); err == nil {
		t.Fatal("a Riot ID needs its tag")
	}
	if err := tr.SetLol("Người Chơi#TEST", "euw1", key); err != nil {
		t.Fatal(err)
	}
	// the limit of 100 calls in two minutes: pretend time has passed
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		for {
			select {
			case <-done:
				return
			case <-time.After(5 * time.Millisecond):
				tr.lol.mu.Lock()
				if len(tr.lol.calls) > 95 {
					t.Error("more than 95 calls in the window")
				}
				if len(tr.lol.calls) >= 14 {
					tr.lol.calls = nil
				}
				tr.lol.mu.Unlock()
			}
		}
	}()
	tr.lolSync(stop)
	a := tr.lolAnswer()
	if a.Status.Error != "" || len(a.Matches) != 102 || a.Profile.Level != 321 || len(a.Ranks) != 1 {
		t.Fatalf("%d matches, %+v %+v", len(a.Matches), a.Status, a.Ranks)
	}
	m := a.Matches[0]
	if m.ID != "EUW1_200" || !m.Win || m.K != 5 || m.N["skillshotsHit"] != 31 || m.N["killParticipation"] != 0.612 || m.Pings["enemyMissing"] != 4 ||
		m.Obj["tower"] != 4 || m.Al[0] != [2]string{"Jinx", "Bạn#EUW"} || m.En[0][0] != "Zed" || m.Sur != 0 || a.Matches[1].Sur != 2 || m.Multi[0] != 2 {
		t.Fatalf("%+v", m)
	}
	if a.Champs["MonkeyKing"] != "Ngộ Không" {
		t.Fatalf("champion names: %v", a.Champs)
	}
	for id, want := range map[string]int{"Ahri": 200, "Nobody": 404, "../x": 400} {
		w := httptest.NewRecorder()
		tr.lolImage(w, httptest.NewRequest("GET", "/api/lol/img?k=icon&id="+url.QueryEscape(id), nil))
		if w.Code != want {
			t.Fatalf("picture %s: %d", id, w.Code)
		}
	}
	n := matches.Load()
	tr.lolSync(stop)
	close(done)
	if matches.Load() != n {
		t.Fatal("a known match must not be asked for again")
	}
	if r := tr.lolAnswer().Ranks; len(r) != 1 {
		t.Fatalf("an unchanged rank adds no point: %+v", r)
	}
	// the key stays in the data file
	tr.dbmu.Lock()
	tr.db.SetupDone = true
	tr.dbmu.Unlock()
	tr.Rebuild()
	st, _ := tr.State()
	b, _ := json.Marshal(st)
	ex, _ := tr.Export()
	fu, _ := tr.ExportFull()
	an, _ := json.Marshal(tr.lolAnswer())
	for what, x := range map[string][]byte{"state": b, "export": ex, "full export": fu, "league answer": an} {
		if strings.Contains(string(x), "RGAPI") {
			t.Fatalf("the Riot key shows up in the %s", what)
		}
	}
	if !st.HasLolKey {
		t.Fatal("the page must know that a key is set")
	}
	// settings from the page or a settings file never touch it
	if err := tr.SetConfig(Config{}); err != nil || tr.db.Config.LolKey != key || tr.db.Config.LolID != "Người Chơi#TEST" {
		t.Fatal("saving other settings must keep the Riot account")
	}
	// a key that ran out is explained
	tr.db.Config.LolKey = "RGAPI-old"
	tr.lolSync(stop)
	if s := tr.lolAnswer().Status; !strings.Contains(s.Error, "24") || s.Running {
		t.Fatalf("%+v", s)
	}
}

var png1 = []byte("\x89PNG\r\n\x1a\n" + strings.Repeat("x", 600))

func TestArtPrefersDoubleSize(t *testing.T) {
	testNet = true
	old := steamArtBase
	defer func() { testNet, steamArtBase = false, old }()
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Path)
		switch r.URL.Path {
		case "/42/abc/library_600x900_2x.jpg":
			_, _ = w.Write([]byte("\xff\xd8\xff" + strings.Repeat("big", 400)))
		case "/43/logo_2x.png":
			_, _ = w.Write(png1)
		default:
			w.WriteHeader(404)
			fmt.Fprint(w, "<html>")
		}
	}))
	defer srv.Close()
	steamArtBase = srv.URL + "/"
	tr, dir := newTestTracker(t)
	lc := filepath.Join(dir, "root", "Steam", "appcache", "librarycache")
	put := func(p string) {
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		_ = os.WriteFile(p, []byte("\xff\xd8\xff"+strings.Repeat("small", 200)), 0o644)
	}
	put(filepath.Join(lc, "42", "abc", "library_600x900.jpg"))
	put(filepath.Join(lc, "42", "library_hero.jpg"))
	if p, _ := tr.artFile("42", "cover"); !strings.HasPrefix(p, filepath.Join(dir, "data", "art", "42")) {
		t.Fatalf("the double-size cover should win: %s (%v)", p, asked)
	}
	if p, _ := tr.artFile("42", "hero"); p != filepath.Join(lc, "42", "library_hero.jpg") {
		t.Fatalf("no double-size banner: Steam's own file: %s", p)
	}
	n := len(asked)
	_, _ = tr.artFile("42", "hero")
	_, _ = tr.artFile("42", "cover")
	if len(asked) != n {
		t.Fatal("neither a picture on disk nor one known to be missing is asked for again")
	}
	if p, _ := tr.artFile("43", "logo"); p == "" {
		t.Fatal("a game Steam forgot on this PC still gets its picture")
	}
	custom := filepath.Join(dir, "data", "art", "42", "custom_cover.jpg")
	put(custom)
	if p, _ := tr.artFile("42", "cover"); p != custom {
		t.Fatalf("your own picture comes first: %s", p)
	}
	tr.db.Config.Offline = true
	n = len(asked)
	_, _ = tr.artFile("44", "cover")
	if len(asked) != n {
		t.Fatal("offline means offline")
	}
	for _, q := range []string{"app=../x&kind=cover", "app=42&kind=../../x", "app=&kind=cover"} {
		w := httptest.NewRecorder()
		tr.artHandler(w, httptest.NewRequest("GET", "/api/art?"+q, nil))
		if w.Code != 400 {
			t.Fatalf("%s: %d", q, w.Code)
		}
	}
}

func TestOnlyKnownHosts(t *testing.T) {
	for _, u := range []string{"https://example.com/x", "http://api.chess.com/x", "https://evilapi.riotgames.com.example.org/"} {
		if _, err := fetchURL(t.Context(), u, nil, 10); err == nil || !strings.Contains(err.Error(), "not allowed") {
			t.Fatalf("%s: %v", u, err)
		}
	}
}

func TestSavePoints(t *testing.T) {
	tr, dir := newTestTracker(t)
	save := filepath.Join(dir, "s.sav")
	write := func(s string, age time.Duration) {
		_ = os.WriteFile(save, []byte(s), 0o644)
		at := time.Now().Add(-age)
		_ = os.Chtimes(save, at, at)
	}
	write("one", time.Hour)
	now := time.Now().Unix()
	ps := &procSess{start: now - 3600, lastSeen: now, account: "222", files: sigsOf([]string{save}), midAt: now - 3600}
	ps.midSig = ps.files
	tick := func(now int64) {
		tr.dbmu.Lock()
		tr.savePoint("42", ps, []string{save}, sigsOf([]string{save}), now)
		tr.dbmu.Unlock()
		time.Sleep(400 * time.Millisecond)
	}
	tick(now)
	if len(tr.listBackups("42")) != 0 {
		t.Fatal("nothing changed, nothing to keep")
	}
	write("two", 0)
	tick(now)
	if len(tr.listBackups("42")) != 0 {
		t.Fatal("a file still being written must wait")
	}
	write("two", 20*time.Second)
	tick(now)
	bs := tr.listBackups("42")
	if len(bs) != 1 || !strings.HasPrefix(bs[0].ID, "mid_") {
		t.Fatalf("%+v", bs)
	}
	write("three", 15*time.Second)
	tick(now + 60)
	if len(tr.listBackups("42")) != 1 {
		t.Fatal("not more often than the interval")
	}
	// the end of the session keeps the same files for good
	write("two", 20*time.Second)
	id, err := tr.makeBackupAcct("42", "Test", "auto", "222", []string{save}, nil, false, "")
	if err != nil || id == "" || strings.HasPrefix(id, "mid_") {
		t.Fatalf("%q %v", id, err)
	}
	if id2, _ := tr.makeBackupAcct("42", "Test", "auto", "222", []string{save}, nil, false, ""); id2 != "" {
		t.Fatal("the same save twice is one backup")
	}
	// old save points go, pinned ones stay
	mid := filepath.Join(tr.backupDir("42"), bs[0].ID+".zip")
	old := time.Now().Add(-10 * 24 * time.Hour)
	_ = os.Chtimes(mid, old, old)
	if err := tr.Pin("42", bs[0].ID, "before the boss", true); err != nil {
		t.Fatal(err)
	}
	tr.pruneBackups("42", 10)
	if !fileExists(mid) {
		t.Fatal("a pinned backup must stay")
	}
	rl := tr.restoreList(map[string]bool{}, map[string]bool{})
	found := false
	for _, b := range rl[0].Backups {
		found = found || (b.Pinned && b.Mid && b.Label == "before the boss")
	}
	if !found {
		t.Fatalf("%+v", rl[0].Backups)
	}
	_ = tr.Pin("42", bs[0].ID, "", false)
	tr.pruneBackups("42", 10)
	if fileExists(mid) {
		t.Fatal("an old save point must go")
	}
	if tr.Pin("42", "../../x", "", true) == nil {
		t.Fatal("only existing backups can be pinned")
	}
}

func TestSecondCopy(t *testing.T) {
	tr, dir := newTestTracker(t)
	save := filepath.Join(dir, "s.sav")
	_ = os.WriteFile(save, []byte("one"), 0o644)
	if _, err := tr.makeBackupAcct("42", "Test", "auto", "", []string{save}, nil, false, ""); err != nil {
		t.Fatal(err)
	}
	if tr.SetConfig(Config{MirrorDir: filepath.Join(tr.backupRoot, "x")}) == nil || tr.SetConfig(Config{MirrorDir: "relative"}) == nil {
		t.Fatal("a second copy inside the first one is no second copy")
	}
	m := filepath.Join(dir, "drive2")
	if err := tr.SetConfig(Config{MirrorDir: m}); err != nil {
		t.Fatal(err)
	}
	tr.mirrorAll()
	have := func() int { x, _ := filepath.Glob(filepath.Join(m, "*", "*.zip")); return len(x) }
	if have() != 1 || tr.mirrorInfo().Files != 1 || tr.mirrorInfo().Error != "" {
		t.Fatalf("%d %+v", have(), tr.mirrorInfo())
	}
	_ = os.WriteFile(save, []byte("two"), 0o644)
	time.Sleep(1100 * time.Millisecond)
	if _, err := tr.makeBackupAcct("42", "Test", "auto", "", []string{save}, nil, false, ""); err != nil || have() != 2 {
		t.Fatalf("a new backup is copied at once: %d %v", have(), err)
	}
	_ = os.RemoveAll(filepath.Join(dir, "data", "backups"))
	_ = os.RemoveAll(tr.backupRoot)
	tr.mirrorAll()
	if have() != 2 {
		t.Fatal("losing the main folder must not empty the second one")
	}
}

func TestSessionCutOffGetsABackup(t *testing.T) {
	tr, dir := newTestTracker(t)
	tr.db.OpenProc = []openProcRec{{App: "42", Start: time.Now().Unix() - 900, LastSeen: time.Now().Unix() - 300, Account: "222"}}
	tr.db.SetupDone = true
	tr.save()
	env := DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data"))
	tr = NewTracker(env)
	if tr.abrupt["42"] != "222" {
		t.Fatalf("%+v", tr.abrupt)
	}
	save := filepath.Join(dir, "root", "Steam", "userdata", "222", "42", "remote", "a.sav")
	_ = os.MkdirAll(filepath.Dir(save), 0o755)
	_ = os.WriteFile(save, []byte("x"), 0o644)
	tr.Rebuild()
	for i := 0; i < 40; i++ {
		if bs := tr.listBackups("42"); len(bs) > 0 {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatal("no backup after a session that was cut off")
}

func TestFinished(t *testing.T) {
	tr, _ := newTestTracker(t)
	tr.db.SetupDone = true
	tr.SetFinished("42", true, false, 0)
	tr.Rebuild()
	st, _ := tr.State()
	if st.Finished["42"] == 0 {
		t.Fatal("not marked")
	}
	tr.SetFinished("42", false, false, 0)
	tr.Rebuild()
	if st, _ = tr.State(); st.Finished["42"] != 0 || st.FinishSkip["42"] == 0 {
		t.Fatal("taking the mark away also answers the question")
	}
}

func TestRiotIDFromLink(t *testing.T) {
	for in, want := range map[string][2]string{
		"Some One#EUW": {"Some One#EUW", "kr"},
		" Some One#1 ": {"Some One#1", "kr"},
		"https://www.op.gg/summoners/euw/Some%20One-EUW":                {"Some One#EUW", "euw1"},
		"https://op.gg/lol/summoners/vn/Người%20Chơi-VN2/champions?a=b": {"Người Chơi#VN2", "vn2"},
		"https://u.gg/lol/profile/eun1/some-one-tag/overview":           {"some-one#tag", "eun1"},
		"www.leagueofgraphs.com/summoner/na/Some+One-NA1":               {"Some One#NA1", "na1"},
		"https://www.op.gg/summoners/kr/Hide%20on%20bush-KR1#anchor":    {"Hide on bush#KR1", "kr"},
		"": {"", "kr"},
	} {
		id, reg, err := parseRiotID(in, "kr")
		if err != nil || id != want[0] || reg != want[1] {
			t.Errorf("%q: %q %q %v", in, id, reg, err)
		}
	}
	for _, bad := range []string{"NoTag", "https://www.op.gg/summoners/euw/", "#x"} {
		if id, _, err := parseRiotID(bad, "euw1"); err == nil {
			t.Errorf("%q accepted as %q", bad, id)
		}
	}
	if _, _, err := parseRiotID("A#B", ""); err == nil {
		t.Error("no server accepted")
	}
	for in, want := range map[string]string{"some_body": "some_body", "https://www.chess.com/member/Some-Body?x=1": "Some-Body",
		"https://www.chess.com/member/somebody/stats": "somebody", "https://www.chess.com/stats/overview/somebody": "somebody", "@somebody": "somebody"} {
		if u, err := parseChessUser(in); err != nil || u != want {
			t.Errorf("%q: %q %v", in, u, err)
		}
	}
}

// The personal build opens straight away when Steam is found; the copy for friends always asks, and takes
// the accounts of the person who sets it up.
func TestWhoIsAsked(t *testing.T) {
	defer func(e, l, c string) { edition, presetLol, presetChess = e, l, c }(edition, presetLol, presetChess)
	defer setLang("vi")
	root := t.TempDir()
	steam, _ := fakeSteam(t, root)
	edition = ""
	env := realEnv(filepath.Join(root, "mine"), steam)
	tr := NewTracker(env)
	if tr.setupCh != nil || !tr.newInstall || !tr.db.SetupDone || tr.db.Config.Offline {
		t.Fatalf("personal build asked: ch=%v new=%v offline=%v", tr.setupCh != nil, tr.newInstall, tr.db.Config.Offline)
	}
	tr.Shutdown()
	if again := NewTracker(env); again.setupCh != nil || again.newInstall {
		t.Fatal("second start of the personal build")
	}

	edition = "share"
	fr := NewTracker(realEnv(filepath.Join(root, "friend"), steam))
	if fr.setupCh == nil || fr.db.Config.LolID != "" || fr.db.Config.ChessUser != "" {
		t.Fatalf("the friends' copy must ask and bring no account: %+v", fr.db.Config)
	}
	if err := fr.CompleteSetup(SetupAnswer{SteamPath: steam, Lol: "nonsense"}); err == nil || fr.db.SetupDone {
		t.Fatal("a wrong Riot ID must not finish the setup")
	}
	if err := fr.CompleteSetup(SetupAnswer{SteamPath: steam, Lang: "en", Lol: "https://www.op.gg/summoners/euw/Friend-EUW", LolRegion: "kr", Chess: "https://www.chess.com/member/friend", Online: true}); err != nil {
		t.Fatal(err)
	}
	if c := fr.db.Config; c.LolID != "Friend#EUW" || c.LolRegion != "euw1" || c.ChessUser != "friend" || c.Offline {
		t.Fatalf("friend's accounts: %+v", c)
	}
	quiet := NewTracker(realEnv(filepath.Join(root, "quiet"), steam))
	if err := quiet.CompleteSetup(SetupAnswer{SteamPath: steam}); err != nil || !quiet.db.Config.Offline || quiet.db.Config.LolID != "" {
		t.Fatalf("nothing entered: %v %+v", err, quiet.db.Config)
	}
}

func TestShortcutNames(t *testing.T) {
	// appid 0xa5d7b165, as Steam stores it (little endian), next to a second one
	b := []byte("\x00shortcuts\x00\x000\x00\x02appid\x00\x65\xb1\xd7\xa5\x01AppName\x00Người Hùng\x00\x01Exe\x00\"D:\\x.exe\"\x00\x08\x001\x00\x02appid\x00\x00\x0a\x00\x80\x01appname\x00Second\x00\x08\x08")
	out := map[string]string{}
	parseShortcuts(b, out)
	if out["11950215183634268160"] != "Người Hùng" || len(out) != 2 {
		t.Fatalf("shortcuts: %q", out)
	}
	if !isShortcutID("11950215183634268160") || isShortcutID("2909400") || isShortcutID("x") {
		t.Fatal("isShortcutID")
	}
	if !nonGames["1182480"] {
		t.Fatal("the EA helper counts as a game")
	}
}
