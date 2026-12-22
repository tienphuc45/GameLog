package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func put(t *testing.T, p, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// fakeSteam builds a Steam client folder with two accounts (B signed in last) and a second library.
func fakeSteam(t *testing.T, root string) (steam, lib string) {
	steam = filepath.Join(root, "Program Files (x86)", "Steam")
	lib = filepath.Join(root, "SteamLibrary")
	put(t, filepath.Join(steam, "steam.exe"), "MZ")
	put(t, filepath.Join(steam, "config", "loginusers.vdf"), `"users"
{
	"76561197960265739"
	{
		"AccountName"		"alpha"
		"PersonaName"		"Alpha"
		"MostRecent"		"0"
	}
	"76561197960265750"
	{
		"AccountName"		"bravo"
		"PersonaName"		"Bravo"
		"MostRecent"		"1"
	}
}
`)
	put(t, filepath.Join(steam, "steamapps", "libraryfolders.vdf"), `"libraryfolders"
{
	"0"	{ "path"	"`+strings.ReplaceAll(steam, `\`, `\\`)+`" }
	"1"	{ "path"	"`+strings.ReplaceAll(lib, `\`, `\\`)+`" }
}
`)
	put(t, filepath.Join(steam, "steamapps", "appmanifest_42.acf"), `"AppState" { "appid" "42" "name" "Game A" }`)
	put(t, filepath.Join(lib, "steamapps", "appmanifest_43.acf"), `"AppState" { "appid" "43" "name" "Game B" }`)
	put(t, filepath.Join(lib, "steamapps", "appmanifest_228980.acf"), `"AppState" { "appid" "228980" "name" "Redist" }`)
	return steam, lib
}

func TestCheckSteamDir(t *testing.T) {
	root := t.TempDir()
	steam, lib := fakeSteam(t, root)

	c := checkSteamDir(`  "` + steam + string(filepath.Separator) + `"  `)
	if !c.OK || c.Path != steam {
		t.Fatalf("steam folder: %+v", c)
	}
	if len(c.Accounts) != 2 || c.Accounts[0].Login != "bravo" || !c.Accounts[0].Recent || c.Recent != "22" {
		t.Fatalf("accounts, signed in last first: %+v", c.Accounts)
	}
	if c.Games != 2 || c.Libraries != 2 {
		t.Fatalf("games %d (redist left out), libraries %d", c.Games, c.Libraries)
	}
	// pasted steam.exe or steamapps, or the folder above Steam: all lead to the Steam folder
	for _, in := range []string{filepath.Join(steam, "steam.exe"), filepath.Join(steam, "steamapps"), filepath.Dir(steam)} {
		if c := checkSteamDir(in); !c.OK || c.Path != steam {
			t.Fatalf("%s: %+v", in, c)
		}
	}
	// a game library is not the Steam client
	if c := checkSteamDir(lib); c.OK || !strings.Contains(c.Error, "SteamLibrary") {
		t.Fatalf("library: %+v", c)
	}
	if c := checkSteamDir(filepath.Join(root, "nope")); c.OK || c.Error == "" {
		t.Fatalf("missing: %+v", c)
	}
	if c := checkSteamDir(filepath.Join(steam, "config", "loginusers.vdf")); c.OK {
		t.Fatalf("a file: %+v", c)
	}
	if c := checkSteamDir("   "); c.OK || c.Error == "" || c.Accounts == nil {
		t.Fatalf("empty: %+v", c)
	}
	empty := filepath.Join(root, "Empty")
	os.MkdirAll(empty, 0o755)
	if c := checkSteamDir(empty); c.OK || !strings.Contains(c.Error, "steamapps") {
		t.Fatalf("empty folder: %+v", c)
	}
}

// realEnv is a non-dev environment over temp folders: the first-run screen applies to it.
func realEnv(root, steam string) *Env {
	return &Env{Steam: steam, Libraries: []string{steam}, Roaming: filepath.Join(root, "Roaming"), Local: filepath.Join(root, "Local"),
		LocalLow: filepath.Join(root, "LocalLow"), SavedGames: filepath.Join(root, "Saved Games"),
		Documents: []string{filepath.Join(root, "Documents")}, DataDir: filepath.Join(root, "data")}
}

func TestFirstRunSetup(t *testing.T) {
	root := t.TempDir()
	steam, _ := fakeSteam(t, root)
	env := realEnv(root, filepath.Join(root, "Steam-not-here")) // the registry pointed nowhere
	tr := NewTracker(env)
	if tr.setupCh == nil {
		t.Fatal("a new data folder must start with the setup screen")
	}
	stop := make(chan struct{})
	ran := make(chan struct{})
	go func() { tr.Run(stop); close(ran) }()
	time.Sleep(200 * time.Millisecond)
	st, _ := tr.State()
	if st == nil || !st.NeedSetup || st.Setup == nil || st.Setup.Detected != "" || st.Setup.Example != exampleSteamPath {
		t.Fatalf("setup state: %+v", st)
	}
	if st.Games == nil || st.Sessions == nil || st.Restore == nil {
		t.Fatal("the page reads these lists even on the setup screen")
	}
	tr.Rebuild() // a rebuild from a settings call keeps showing the setup screen
	if st, _ := tr.State(); !st.NeedSetup {
		t.Fatal("rebuild before setup left the setup screen")
	}

	// quitting before answering: the next start asks again
	tr.Shutdown()
	if tr2 := NewTracker(env); tr2.setupCh == nil {
		t.Fatal("setup skipped after quitting on the setup screen")
	}

	if err := tr.CompleteSetup(SetupAnswer{SteamPath: filepath.Join(root, "SteamLibrary")}); err == nil {
		t.Fatal("a library folder was accepted")
	}
	if err := tr.CompleteSetup(SetupAnswer{SteamPath: filepath.Dir(steam), MainAccount: "bravo", Lang: "en"}); err != nil {
		t.Fatal(err)
	}
	defer setLang("vi")
	st, _ = tr.State()
	if st.NeedSetup || st.SteamPath != steam || st.Config.MainAccount != "bravo" || st.Lang != "en" || st.MainAccountID != "22" {
		t.Fatalf("after setup: needSetup=%v steam=%s main=%q lang=%s mainId=%s", st.NeedSetup, st.SteamPath, st.Config.MainAccount, st.Lang, st.MainAccountID)
	}
	if err := tr.CompleteSetup(SetupAnswer{SteamPath: steam}); err == nil {
		t.Fatal("setup ran twice")
	}
	close(stop)
	select {
	case <-ran:
	case <-time.After(10 * time.Second):
		t.Fatal("the tracker loop did not stop")
	}
	// next start: straight to the dashboard, Steam folder remembered
	tr3 := NewTracker(realEnv(root, filepath.Join(root, "elsewhere")))
	if tr3.setupCh != nil || tr3.env.Steam != steam {
		t.Fatalf("second start: setup=%v steam=%s", tr3.setupCh != nil, tr3.env.Steam)
	}
}

func TestStopBeforeSetup(t *testing.T) {
	root := t.TempDir()
	tr := NewTracker(realEnv(root, filepath.Join(root, "x")))
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() { tr.Run(stop); close(done) }()
	time.Sleep(100 * time.Millisecond)
	close(stop)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run kept waiting for setup after quit")
	}
}

func TestOldDataSkipsSetup(t *testing.T) {
	root := t.TempDir()
	env := realEnv(root, filepath.Join(root, "x"))
	put(t, filepath.Join(env.DataDir, "gamelog.json"), `{"schemaVersion":4,"config":{"mainAccount":"PlayerOne"}}`)
	tr := NewTracker(env)
	if tr.setupCh != nil || !tr.db.SetupDone || tr.db.Config.MainAccount != "PlayerOne" {
		t.Fatalf("data from 1.4: setup=%v done=%v main=%q", tr.setupCh != nil, tr.db.SetupDone, tr.db.Config.MainAccount)
	}
}

func TestShareEdition(t *testing.T) {
	defer func(e, m string) { edition, presetMain = e, m }(edition, presetMain)
	edition, presetMain = "", "PlayerOne"
	if defaultPort() != 47811 || mainAccountDefault() != "PlayerOne" {
		t.Fatal("personal build defaults")
	}
	edition = "share"
	if defaultPort() == 47811 || mainAccountDefault() != "" {
		t.Fatal("the shared build must not reuse the personal port or account")
	}
	root := t.TempDir()
	exe := filepath.Join(root, "Friend", "GameLog.exe")
	put(t, exe, "MZ")
	dd := portableDataDir(exe)
	if dd != filepath.Join(root, "Friend", portableFolder) {
		t.Fatalf("portable data folder: %s", dd)
	}
	env := realEnv(root, filepath.Join(root, "x"))
	env.DataDir = dd
	tr := NewTracker(env)
	if tr.db.Config.MainAccount != "" {
		t.Fatalf("no account is built into the shared build: %q", tr.db.Config.MainAccount)
	}
	if tr.backupRoot != filepath.Join(dd, "SaveBackups") {
		t.Fatalf("backups go inside the data folder: %s", tr.backupRoot)
	}
	if !sameDataDir(dd, dd+string(filepath.Separator)) || sameDataDir("", dd) || sameDataDir(dd, filepath.Join(root, "other")) {
		t.Fatal("sameDataDir")
	}
	if !inTempDir(filepath.Join(os.TempDir(), "x", "GameLog.exe")) || inTempDir(filepath.Join(string(filepath.Separator)+"opt", "GameLog.exe")) {
		t.Fatal("inTempDir")
	}
}
