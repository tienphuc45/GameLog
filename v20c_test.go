package main

import (
	"encoding/json"
	"image"
	"image/color"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAchievementsOfGamesThatAreGone(t *testing.T) {
	testNet = true
	defer func() { testNet = false }()
	hash := strings.Repeat("ab", 20) + ".jpg"
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		if r.URL.Query().Get("appid") != "2358720" {
			_, _ = w.Write([]byte(`{"response":{}}`))
			return
		}
		_, _ = w.Write([]byte(`{"response":{"achievements":[
			{"internal_name":"81001","localized_name":"Home is Behind ","localized_desc":"The old monkey has told his tale.","icon":"` + hash + `","icon_gray":"../x.jpg","player_percent_unlocked":"97.7"},
			{"internal_name":"81002","localized_name":"Hidden","hidden":true,"player_percent_unlocked":"4.1"},
			{"internal_name":"81003","localized_name":"Old","archived":true}]}}`))
	}))
	defer srv.Close()
	old := achBase
	achBase = srv.URL + "/?appid="
	defer func() { achBase = old }()
	dir := t.TempDir()
	tr := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	if tr.goneStats("2358720", nil, nil) != nil {
		t.Fatal("made up")
	}
	if !tr.achFetch("2358720", lang()) || tr.achFetch("2358720", lang()) || n != 1 {
		t.Fatal("fetched", n)
	}
	l := tr.achKept("2358720", lang())
	if len(l) != 2 || l[0].Name != "Home is Behind" || l[0].Icon != hash || l[0].Gray != "" || l[0].Pct != 97.7 {
		t.Fatalf("%+v", l)
	}
	gs := tr.goneStats("2358720", nil, nil)
	if gs == nil || gs.Total != 2 || !gs.Achievements[1].Hidden {
		t.Fatalf("%+v", gs)
	}
	gs.Achievements[0].Mine = true // the next reader must not see this
	if tr.goneStats("2358720", nil, nil).Achievements[0].Mine {
		t.Fatal("shared")
	}
	if tr.achFetch("400", lang()) || len(tr.achKept("400", lang())) != 0 || !fileExists(tr.achFile("400", lang())) {
		t.Fatal("a game without achievements is remembered as such")
	}
	if steamGame("900001") || steamGame("11950215183634268160") || !steamGame("400") {
		t.Fatal("steamGame")
	}
}

func TestAugmentsAreMended(t *testing.T) {
	x := mendAugs(map[string]lolAug{"1": {Name: "Gold", Icon: "rcp-be-lol-game-data/global/default/a.png"}, "2": {Name: "   ", Icon: "plugins/x/Pentakill_small.png"}, "3": {Icon: "plugins/y.png"}},
		map[string]lolAug{"3": {Name: "English"}})
	if x = mendAugs(x, nil); x["1"].Icon != "plugins/rcp-be-lol-game-data/global/default/a.png" || x["2"].Name != "Pentakill" || x["3"].Name != "English" {
		t.Fatalf("%+v", x)
	}
}

func TestLeagueRightNow(t *testing.T) {
	testNet = true
	defer func() { testNet = false }()
	phase, lp := "InProgress", 97
	js := func(w http.ResponseWriter, v any) { b, _ := json.Marshal(v); _, _ = w.Write(b) }
	m := func(kv ...any) map[string]any {
		o := map[string]any{}
		for i := 0; i < len(kv); i += 2 {
			o[kv[i].(string)] = kv[i+1]
		}
		return o
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/lol-gameflow/v1/gameflow-phase":
			js(w, phase)
		case "/lol-gameflow/v1/session":
			js(w, m("gameData", m("gameId", 77)))
		case "/lol-summoner/v1/current-summoner":
			js(w, m("puuid", "me", "gameName", "Some One", "tagLine", "EUW", "summonerLevel", 300, "profileIconId", 5))
		case "/lol-ranked/v1/current-ranked-stats":
			js(w, m("queues", []any{m("queueType", "RANKED_SOLO_5x5", "tier", "PLATINUM", "division", "IV", "leaguePoints", lp, "wins", 12, "losses", 0),
				m("queueType", "RANKED_FLEX_SR", "tier", "", "division", "NA"), m("queueType", "RANKED_TFT", "tier", "GOLD", "division", "I")}))
		case "/lol-game-data/assets/v1/champion-summary.json":
			js(w, []any{m("id", 222, "alias", "Jinx"), m("id", 1, "alias", "Annie")})
		case "/lol-match-history/v1/games/77":
			js(w, m("gameId", 77, "platformId", "EUW1", "gameCreation", 1792558369736, "gameDuration", 1200, "queueId", 420, "mapId", 11, "gameMode", "CLASSIC", "gameType", "MATCHED_GAME",
				"participants", []any{m("participantId", 1, "teamId", 100, "championId", 222, "stats", m("kills", 3, "win", true)), m("participantId", 2, "teamId", 200, "championId", 1, "stats", m("kills", 1))},
				"participantIdentities", []any{m("participantId", 1, "player", m("puuid", "me")), m("participantId", 2, "player", m("puuid", "x"))}))
		case "/liveclientdata/allgamedata":
			js(w, m("activePlayer", m("riotId", "Some One#EUW", "currentGold", 812.4), "gameData", m("gameMode", "KIWI", "gameTime", 75.2, "mapNumber", 12),
				"allPlayers", []any{m("championName", "Miss Fortune", "rawChampionName", "game_character_displayname_MissFortune", "riotId", "Some One#EUW", "team", "ORDER", "level", 6, "items", []any{m("itemID", 1001)}, "scores", m("kills", 4, "creepScore", 31)),
					m("championName", "Kai'Sa", "riotId", "Foe#X", "team", "CHAOS", "isDead", true)}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	dir := t.TempDir()
	tr := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	tr.db.Config.LolID, tr.db.Config.LolRegion = "some one#euw", "euw1"
	_ = os.WriteFile(filepath.Join(dir, "lockfile"), []byte("LeagueClient:1:"+srv.URL[strings.LastIndex(srv.URL, ":")+1:]+":x:http"), 0o644)
	tr.lol.open("euw1", "some one#euw")
	tr.lol.ranks = []LolRank{{T: 5, Q: "RANKED_SOLO_5x5", Tier: "PLATINUM", Div: "IV", LP: 97, W: 12, L: 9}}
	var w lcuWatch
	tr.lcuNow(dir, &w) // playing: nothing about the rank moved, the unknown defeats do not count as a move
	a := tr.lolAnswer()
	if a.Phase != "InProgress" || w.game != 77 || len(a.Ranks) != 1 || a.Profile.Level != 300 {
		t.Fatalf("%+v %+v", a, w)
	}
	phase, lp = "EndOfGame", 18
	tr.lcuNow(dir, &w) // over: the match and the new rank are there at once
	a = tr.lolAnswer()
	if len(a.Matches) != 1 || a.Matches[0].Champ != "Jinx" || !a.Matches[0].Win || w.ended != 0 || len(a.Ranks) != 2 || a.Ranks[1].LP != 18 || a.Ranks[1].L != 9 {
		t.Fatalf("%+v %+v", a, w)
	}
	if tr.lol.noteRanks([]LolRank{{Q: "RANKED_SOLO_5x5", Tier: "PLATINUM", Div: "IV", LP: 18, W: 12, L: 10}}, false); len(tr.lol.ranks) != 2 || tr.lol.ranks[1].L != 10 {
		t.Fatalf("%+v", tr.lol.ranks) // Riot's own numbers complete the same step
	}
	var d liveData
	if err := (&lcuClient{base: srv.URL, hc: lcuHTTP}).getIn(time.Second, "/liveclientdata/allgamedata", &d); err != nil {
		t.Fatal(err)
	}
	g := d.live()
	if g == nil || g.T != 75 || g.Gold != 812 || len(g.Al) != 1 || !g.Al[0].Me || g.Al[0].C != "MissFortune" || g.Al[0].K != 4 || g.En[0].C != "KaiSa" || !g.En[0].Dead || g.Items[0] != 1001 {
		t.Fatalf("%+v", g)
	}
	d.Active.ID = "Somebody#Else"
	if d.live() != nil {
		t.Fatal("not your match")
	}
}

func TestTwiceTheSize(t *testing.T) {
	in := image.NewNRGBA(image.Rect(0, 0, 40, 30))
	for y := 0; y < 30; y++ {
		for x := 0; x < 20; x++ {
			in.SetNRGBA(x, y, color.NRGBA{200, 100, 40, 255})
		}
	}
	out := twice(in)
	if out.Bounds().Dx() != 80 || out.Bounds().Dy() != 60 {
		t.Fatal(out.Bounds())
	}
	if s := sharpen(out, 2, 1); s.NRGBAAt(16, 30).A < 250 || s.NRGBAAt(64, 30).A > 4 || s.NRGBAAt(10, 30).R < 190 || s.NRGBAAt(10, 30).R > 210 {
		t.Fatal("sharpen changes flat parts", s.NRGBAAt(10, 30))
	}
	l, r := out.NRGBAAt(16, 30), out.NRGBAAt(64, 30)
	if l.A < 250 || math.Abs(float64(l.R)-200) > 6 || math.Abs(float64(l.G)-100) > 6 || r.A > 4 {
		t.Fatal(l, r)
	}
}
