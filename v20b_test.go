package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFinishMoreThanOnce(t *testing.T) {
	tr, _ := newTestTracker(t)
	tr.db.SetupDone = true
	tr.SetFinished("42", true, false, 1000)
	tr.SetFinished("42", true, false, 2000) // playing on does not move the date
	tr.FinishAgain("42", 3000)
	tr.FinishAgain("42", 3000) // the same save: still another finish
	tr.Rebuild()
	st, _ := tr.State()
	if st.Finished["42"] != 1000 || fmt.Sprint(st.Finishes["42"]) != "[1000 3000 3001]" {
		t.Fatalf("%v %v", st.Finished, st.Finishes)
	}
	tr.EditFinish("42", 1000, 0)
	tr.EditFinish("42", 3001, 5000)
	tr.Rebuild()
	if st, _ = tr.State(); st.Finished["42"] != 3000 || fmt.Sprint(st.Finishes["42"]) != "[3000 5000]" {
		t.Fatalf("%v %v", st.Finished, st.Finishes)
	}
	tr.SetFinished("42", false, false, 0)
	tr.Rebuild()
	if st, _ = tr.State(); len(st.Finishes["42"]) != 0 || st.Finished["42"] != 0 {
		t.Fatal("still marked")
	}
}

func TestLeagueClientHistory(t *testing.T) {
	testNet = true
	defer func() { testNet = false }()
	part := func(id, team, champ int, stats map[string]any) map[string]any {
		return map[string]any{"participantId": id, "teamId": team, "championId": champ, "spell1Id": 4, "spell2Id": 32, "stats": stats}
	}
	me := map[string]any{"kills": 10, "deaths": 2, "assists": 20, "win": true, "goldEarned": 15000, "item0": 3031, "playerAugment1": 1205, "playerAugment2": 0, "champLevel": 18}
	game := func(id, queue int, mode string, full bool) map[string]any {
		g := map[string]any{"gameId": id, "platformId": "EUW1", "gameCreation": 1792558369736 - int64(id)*1000000, "gameDuration": 1200, "queueId": queue, "mapId": 12, "gameMode": mode, "gameType": "MATCHED_GAME"}
		ps := []any{part(1, 100, 222, me)}
		who := []any{map[string]any{"participantId": 1, "player": map[string]any{"puuid": "me", "gameName": "Some One", "tagLine": "EUW"}}}
		if full {
			ps = append(ps, part(2, 100, 1, map[string]any{"kills": 20}), part(3, 200, 2, map[string]any{"kills": 5}))
			who = append(who, map[string]any{"participantId": 2, "player": map[string]any{"puuid": "a", "gameName": "Friend", "tagLine": "X"}}, map[string]any{"participantId": 3, "player": map[string]any{"puuid": "b", "gameName": "Foe", "tagLine": "Y"}})
		}
		g["participants"], g["participantIdentities"] = ps, who
		return g
	}
	mux := http.NewServeMux()
	js := func(w http.ResponseWriter, v any) { b, _ := json.Marshal(v); _, _ = w.Write(b) }
	mux.HandleFunc("/lol-summoner/v1/current-summoner", func(w http.ResponseWriter, r *http.Request) {
		js(w, map[string]any{"puuid": "me", "gameName": "Some One", "tagLine": "EUW"})
	})
	mux.HandleFunc("/lol-game-data/assets/v1/champion-summary.json", func(w http.ResponseWriter, r *http.Request) {
		js(w, []any{map[string]any{"id": 222, "alias": "Jinx"}, map[string]any{"id": 1, "alias": "Annie"}, map[string]any{"id": 2, "alias": "Olaf"}})
	})
	mux.HandleFunc("/lol-match-history/v1/products/lol/me/matches", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("begIndex") != "0" {
			js(w, map[string]any{"games": map[string]any{"gameIndexBegin": 0, "games": []any{}}})
			return
		}
		js(w, map[string]any{"platformId": "EUW1", "games": map[string]any{"gameIndexBegin": 0, "games": []any{
			game(1, 2400, "KIWI", false), game(2, 420, "CLASSIC", false), game(3, 0, "PRACTICETOOL", false), game(4, 2400, "KIWI", false)}}})
	})
	mux.HandleFunc("/lol-match-history/v1/games/", func(w http.ResponseWriter, r *http.Request) {
		switch filepath.Base(r.URL.Path) {
		case "1":
			js(w, game(1, 2400, "KIWI", true))
		case "2":
			js(w, game(2, 420, "CLASSIC", true))
		default:
			http.NotFound(w, r)
		}
	})
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, _ := r.BasicAuth(); u != "riot" || p != "s3cret" {
			http.Error(w, "no", 401)
			return
		}
		mux.ServeHTTP(w, r)
	}))
	defer srv.Close()
	dir := t.TempDir()
	tr := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	tr.db.Config.LolID, tr.db.Config.LolRegion = "some one#euw", "euw1"
	port := srv.URL[strings.LastIndex(srv.URL, ":")+1:]
	_ = os.WriteFile(filepath.Join(dir, "lockfile"), []byte("LeagueClient:123:"+port+":s3cret:https"), 0o644)
	tr.db.Config.LolKey = "RGAPI-x" // the API works: only what it leaves out is taken from the client
	tr.lol.status.At = time.Now().Unix()
	if err := tr.lcuSync(dir); err != nil {
		t.Fatal(err)
	}
	a := tr.lolAnswer()
	if len(a.Matches) != 2 {
		t.Fatalf("%+v", a.Matches)
	}
	m := a.Matches[0]
	if m.ID != "EUW1_1" || m.Q != 2400 || m.Champ != "Jinx" || m.K != 10 || !m.Win || len(m.Aug) != 1 || len(m.Al) != 1 || m.Al[0][0] != "Annie" || m.En[0][1] != "Foe#Y" || m.N["killParticipation"] != 1 || m.N["goldEarned"] != 15000 {
		t.Fatalf("%+v", m)
	}
	if a.Matches[1].ID != "EUW1_4" || len(a.Matches[1].En) != 0 { // the match itself did not open: the list's copy stays
		t.Fatalf("%+v", a.Matches[1])
	}
	tr.db.Config.LolKey = "" // no key: the client fills everything
	if err := tr.lcuSync(dir); err != nil {
		t.Fatal(err)
	}
	if a = tr.lolAnswer(); len(a.Matches) != 3 {
		t.Fatalf("%d matches", len(a.Matches))
	}
	// the API's copy of a match replaces the client's, also after a restart
	_ = tr.lol.add(LolMatch{ID: "EUW1_2", Q: 420, T: 1792556369, Champ: "Ahri"})
	tr2 := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data2")))
	tr2.lol = newLolStore(filepath.Join(dir, "data", "lol"))
	tr2.db.Config.LolID, tr2.db.Config.LolRegion = "some one#euw", "euw1"
	b := tr2.lolAnswer()
	n := 0
	for _, m := range b.Matches {
		if m.ID == "EUW1_2" {
			n++
			if m.Champ != "Ahri" || m.Src != "" {
				t.Fatalf("%+v", m)
			}
		}
	}
	if len(b.Matches) != 3 || n != 1 {
		t.Fatalf("%+v", b.Matches)
	}
}

func TestOpeningLines(t *testing.T) {
	if len(openings()) < 3500 {
		t.Fatal("the opening list is not there")
	}
	mine := []myLine{{"Caro Kann Defense", strings.Fields("e4 c6 d4 d5 e5 Bf5 Nf3 e6"), 1}, {"Caro Kann Defense Advance Variation", strings.Fields("e4 c6 d4 d5 e5 Bf5 h4 h5"), 0}}
	for _, nm := range []string{"Caro-Kann Defense", "Vienna Game", "Italian Game", "King's Pawn Opening", "Kings Pawn Opening", "Sicilian Defense", "Queens Gambit Declined", "French Defense", "Scandinavian Defense", "Ruy Lopez Opening", "Van 't Kruijs Opening", "Réti Opening", "Philidor's Defense", "Petrov's Defense", "Four Knights Game", "London System", "Alekhine's Defense"} {
		x := openingAnswer(nm, mine)
		if len(x) == 0 || len(x[0].Mv) == 0 {
			t.Errorf("%s: nothing", nm)
			continue
		}
		long := 0
		for _, l := range x {
			if l.Kind == "main" {
				long = len(l.Mv)
			}
		}
		t.Logf("%-26s %s %d moves, main %d, %d lines", nm, x[0].Name, len(x[0].Mv), long, len(x))
	}
	x := openingAnswer("Caro-Kann Defense", mine)
	you := false
	for _, l := range x {
		if l.Kind == "you" {
			you = len(l.Mv) == 6 && l.N == 2 && l.Score == 0.5
		}
	}
	kp := []myLine{{"Kings Pawn Opening", strings.Fields("e4 e5 Bc4"), 1}, {"Kings Pawn Opening", strings.Fields("e4 e5 d3"), 1}, {"Kings Pawn Opening", strings.Fields("e4 e5 f4"), 1}}
	if y := openingAnswer("King's Pawn Opening", kp); len(y[0].Mv) != 2 || y[0].Kind != "base" {
		t.Fatalf("where Chess.com means something else by the name, your games decide: %+v", y[0])
	}
	if !you {
		t.Fatalf("%+v", x)
	}
}

func TestTrickyShape(t *testing.T) {
	try := func(fen, uci string, prev *move) bool {
		b, err := parseFEN(fen)
		if err != nil {
			t.Fatal(err)
		}
		m, ok := b.uciMove(uci)
		if !ok {
			t.Fatalf("%s not possible in %s", uci, fen)
		}
		return trickyShape(b, b.after(m), m, prev)
	}
	fk := "r1bqkb1r/ppp2ppp/2n5/3np1N1/2B5/8/PPPP1PPP/RNBQK2R w KQkq - 0 6"
	if !try(fk, "g5f7", nil) { // the Fried Liver sacrifice
		t.Fatal("a knight sacrifice")
	}
	if try(fk, "g5f3", nil) || try(fk, "a2a3", nil) {
		t.Fatal("a retreat or a quiet pawn move is not tricky")
	}
}

func TestSteamBackground(t *testing.T) {
	b, v := faceBack([]byte(`<div class="profile_animated_background">
	<video playsinline autoplay muted loop poster="https://shared.akamai.steamstatic.com/community_assets/images/items/1/a.jpg?x=1">
		<source src="https://shared.akamai.steamstatic.com/community_assets/images/items/1/a.webm" type="video/webm"><source src="https://shared.akamai.steamstatic.com/community_assets/images/items/1/a.mp4"></video>`))
	if !strings.HasSuffix(b, "/1/a.jpg") || !strings.HasSuffix(v, "/1/a.webm") {
		t.Fatal(b, v)
	}
	b, v = faceBack([]byte(`<div class="no_header profile_page has_profile_background " style="background-image: url( 'https://shared.akamai.steamstatic.com/community_assets/images/items/2/b.jpg' );">`))
	if !strings.HasSuffix(b, "/2/b.jpg") || v != "" {
		t.Fatal(b, v)
	}
	if b, _ = faceBack([]byte(`<div class="profile_page has_profile_background" style="background-image: url('https://evil.example/x.jpg')">`)); b != "" {
		t.Fatal("only Steam's servers")
	}
}

func TestLeagueIconsAreCut(t *testing.T) {
	testNet = true
	defer func() { testNet = false }()
	img := image.NewNRGBA(image.Rect(0, 0, 80, 560)) // seven icons under each other
	for y := 0; y < 560; y++ {
		for x := 0; x < 80; x++ {
			img.SetNRGBA(x, y, color.NRGBA{uint8(y / 80 * 30), 0, 0, 255})
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(b.Bytes()) }))
	defer srv.Close()
	old := cdBase
	cdBase = srv.URL + "/"
	defer func() { cdBase = old }()
	dir := t.TempDir()
	tr := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	w := httptest.NewRecorder()
	tr.lolImage(w, httptest.NewRequest("GET", "/api/lol/img?k=ui&id=horde", nil))
	got, _, err := image.Decode(w.Body)
	if err != nil || w.Code != 200 || got.Bounds().Dx() != 80 || got.Bounds().Dy() != 80 {
		t.Fatal(w.Code, err)
	}
	if r, _, _, _ := got.At(5, 5).RGBA(); r>>8 != 180 {
		t.Fatalf("not the seventh icon: %d", r>>8)
	}
}

func TestLeagueFrames(t *testing.T) {
	if lolUI["ring1"].path == "" || !strings.HasSuffix(lolUI["ring21"].path, "/theme-21-border.png") || lolUI["ring22"].path != "" {
		t.Error("the borders of the summoner level")
	}
	for _, r := range []string{"iron", "bronze", "silver", "gold", "platinum", "emerald", "diamond", "master", "grandmaster", "challenger"} {
		f := lolUI["frame"+r]
		var b bytes.Buffer
		_ = png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, 1024, 1024)))
		if !f.up {
			t.Error(r, "should be enlarged")
		}
		f.up = false
		got, err := png.Decode(bytes.NewReader(cutPicture(b.Bytes(), f)))
		if err != nil {
			t.Fatal(r, err)
		}
		// web/frames.js counts on these sizes
		if js, _ := webFS.ReadFile("web/frames.js"); !strings.Contains(string(js), fmt.Sprintf("%s:[%d,%d,", r, got.Bounds().Dx(), got.Bounds().Dy())) {
			t.Error(r, got.Bounds())
		}
	}
}

func TestEveryFaceIsInThePicture(t *testing.T) {
	js, _ := webFS.ReadFile("web/lol.js")
	_, rest, ok := strings.Cut(string(js), "const FACES=Object.fromEntries('")
	list, _, _ := strings.Cut(rest, "'")
	n := 0
	for _, e := range strings.Split(list, ",") {
		var name string
		var x, y, w int
		if c, err := fmt.Sscanf(e, "%s %d %d %d", &name, &x, &y, &w); c != 4 || err != nil || x < 5 || x > 95 || y < 5 || y > 95 || w < 5 || w > 50 {
			t.Errorf("%q: %v", e, err)
		}
		n++
	}
	if !ok || n < 170 {
		t.Fatal(n)
	}
}
