package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// First run: a new data folder opens on a setup screen (Steam folder, main account, start with Windows).
// Nothing is scanned or backed up until it is answered; afterwards the app opens straight to the dashboard.

const exampleSteamPath = `C:\Program Files (x86)\Steam`

type SetupAccount struct {
	ID      string `json:"id"`
	Login   string `json:"login"`
	Persona string `json:"persona"`
	Recent  bool   `json:"recent,omitempty"` // the account Steam signed in with last
}

// SteamCheck is what the setup screen shows under the Steam folder box.
type SteamCheck struct {
	OK        bool           `json:"ok"`
	Path      string         `json:"path"` // the folder as it will be saved (cleaned up)
	Error     string         `json:"error,omitempty"`
	Accounts  []SetupAccount `json:"accounts"`
	Recent    string         `json:"recent,omitempty"`
	Games     int            `json:"games"`
	Libraries int            `json:"libraries"`
}

type SetupInfo struct {
	Detected     string `json:"detected"` // Steam folder found on this PC ("" when none passes the check)
	Example      string `json:"example"`
	DataDir      string `json:"dataDir"`
	Exe          string `json:"exe"`
	TempRun      bool   `json:"tempRun"`      // started from a temporary folder (inside a zip): data would be lost
	OtherInstall bool   `json:"otherInstall"` // the personal GameLog is on this PC too
	Autostart    bool   `json:"autostart"`    // suggested setting
	Share        bool   `json:"share"`
	MainAccount  string `json:"mainAccount"`
	Picker       bool   `json:"picker"` // a native "choose folder" dialog is available
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

func isFile(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir()
}

// normalizeSteamPath accepts what people paste: quotes, forward slashes, the path of steam.exe,
// or the steamapps folder inside.
func normalizeSteamPath(p string) string {
	p = strings.TrimSpace(p)
	p = strings.Trim(p, `"'`)
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	if runtime.GOOS == "windows" {
		p = strings.ReplaceAll(p, "/", `\`)
		if len(p) == 2 && p[1] == ':' {
			p += `\`
		}
	}
	p = filepath.Clean(p)
	if strings.EqualFold(filepath.Base(p), "steam.exe") {
		p = filepath.Dir(p)
	}
	if strings.EqualFold(filepath.Base(p), "steamapps") {
		p = filepath.Dir(p)
	}
	return p
}

// steamInstall: a Steam client folder has steamapps plus steam.exe, config\loginusers.vdf or userdata.
func steamInstall(p string) bool {
	return isDir(filepath.Join(p, "steamapps")) &&
		(isFile(filepath.Join(p, "steam.exe")) || isFile(filepath.Join(p, "config", "loginusers.vdf")) || isDir(filepath.Join(p, "userdata")))
}

// checkSteamDir tells whether p is the Steam folder and what GameLog will find there.
func checkSteamDir(p string) SteamCheck {
	p = normalizeSteamPath(p)
	c := SteamCheck{Path: p, Accounts: []SetupAccount{}}
	if p == "" {
		c.Error = T("Hãy nhập thư mục Steam")
		return c
	}
	fi, err := os.Stat(p)
	if err != nil {
		c.Error = fmt.Sprintf(T("Không có thư mục %s trên máy này"), p)
		return c
	}
	if !fi.IsDir() {
		c.Error = fmt.Sprintf(T("%s là một file, không phải thư mục"), p)
		return c
	}
	if !steamInstall(p) {
		// a folder one level up (C:\Program Files (x86), D:\Games): Steam is right inside
		if sub := filepath.Join(p, "Steam"); steamInstall(sub) {
			p, c.Path = sub, sub
		} else if isDir(filepath.Join(p, "steamapps")) {
			c.Error = T("Đây là thư viện game (SteamLibrary), không phải nơi cài Steam. Hãy chọn thư mục có file steam.exe.")
			return c
		} else {
			c.Error = T("Thư mục này không có steamapps nên chưa phải thư mục Steam. Hãy chọn thư mục có file steam.exe.")
			return c
		}
	}
	c.OK = true
	e := &Env{Steam: p, Libraries: steamLibraries(p)}
	c.Libraries = len(e.Libraries)
	c.Games = len(LoadApps(e))
	c.Recent = mostRecentAccount(e)
	for id, a := range LoadAccounts(e) {
		c.Accounts = append(c.Accounts, SetupAccount{ID: id, Login: a.Login, Persona: a.Persona, Recent: id == c.Recent})
	}
	sort.Slice(c.Accounts, func(i, j int) bool {
		a, b := c.Accounts[i], c.Accounts[j]
		if a.Recent != b.Recent {
			return a.Recent
		}
		return strings.ToLower(a.Persona+a.Login) < strings.ToLower(b.Persona+b.Login)
	})
	return c
}

// setupStateLocked is the whole state while the first-run screen is open (dbmu held).
func (t *Tracker) setupStateLocked() *State {
	exe := exePath()
	info := &SetupInfo{
		Example:      exampleSteamPath,
		DataDir:      t.env.DataDir,
		Exe:          exe,
		TempRun:      inTempDir(exe),
		OtherInstall: otherInstall,
		Autostart:    !otherInstall,
		Share:        shareEdition(),
		MainAccount:  t.db.Config.MainAccount,
		Picker:       runtime.GOOS == "windows",
	}
	if c := checkSteamDir(t.baseSteam); c.OK {
		info.Detected = c.Path
	}
	return &State{
		Generated: time.Now().Unix(), Version: Version, Build: build(), Games: []GameView{}, Sessions: []Session{}, Events: []DayEvent{},
		Live: []LiveInfo{}, Accounts: map[string]Account{}, DataDir: t.env.DataDir, SteamPath: t.env.Steam,
		Documents: t.env.Documents, Config: t.db.Config, Lang: lang(), ManualKinds: []NameVal2{}, AntiCheat: []string{},
		Restore: []RestoreGame{}, BackupRoot: t.backupRoot, TrackingSince: t.db.TrackingSince,
		NeedSetup: true, Setup: info,
	}
}

type SetupAnswer struct {
	SteamPath   string `json:"steamPath"`
	MainAccount string `json:"mainAccount"`
	Autostart   bool   `json:"autostart"`
	Lang        string `json:"lang"`
	// optional: accounts of the person setting this copy up, and whether GameLog may use the internet
	Lol       string `json:"lol"` // Riot ID or a profile link
	LolRegion string `json:"lolRegion"`
	Chess     string `json:"chess"` // Chess.com name or profile link
	Online    bool   `json:"online"`
}

// skipSetup: the personal build opens straight to the dashboard. The first-run screen is for the copy given
// to friends; here it only comes up when Steam is not found by itself.
func (t *Tracker) skipSetup() {
	if t.db.SetupDone || shareEdition() || !checkSteamDir(t.env.Steam).OK {
		return
	}
	t.db.SetupDone, t.newInstall = true, true
}

// CompleteSetup saves the first-run answers and lets the tracker start.
func (t *Tracker) CompleteSetup(a SetupAnswer) error {
	c := checkSteamDir(a.SteamPath)
	if !c.OK {
		return errors.New(c.Error)
	}
	lolID, lolRegion, err := parseRiotID(a.Lol, a.LolRegion)
	if err != nil {
		return err
	}
	chess, err := parseChessUser(a.Chess)
	if err != nil {
		return err
	}
	t.dbmu.Lock()
	if t.db.SetupDone {
		t.dbmu.Unlock()
		return errors.New(T("GameLog đã được thiết lập rồi"))
	}
	cfg := &t.db.Config
	cfg.SteamPath = c.Path
	cfg.MainAccount = strings.TrimSpace(a.MainAccount)
	if a.Lang == "vi" || a.Lang == "en" || a.Lang == "de" {
		cfg.Lang = a.Lang
	}
	setLang(cfg.Lang)
	if lolID != "" {
		cfg.LolID, cfg.LolRegion = lolID, lolRegion
	}
	if chess != "" {
		cfg.ChessUser = chess
	}
	if shareEdition() {
		cfg.Offline = !a.Online
	}
	t.db.SetupDone = true
	t.db.TrackingSince = time.Now().Unix()
	t.applyConfig()
	t.save()
	main := cfg.MainAccount
	ch := t.setupCh
	t.setupCh = nil
	t.dbmu.Unlock()
	if err := SetAutostart(a.Autostart); err != nil {
		log.Printf("autostart: %v", err)
	}
	log.Printf("first-run setup: steam=%s main=%q autostart=%v", c.Path, main, a.Autostart)
	if ch != nil {
		close(ch)
	}
	t.Rebuild()
	return nil
}

// waitSetup holds the tracker loop until the first-run screen is answered; false when the app quits first.
func (t *Tracker) waitSetup(stop <-chan struct{}) bool {
	t.dbmu.Lock()
	ch := t.setupCh
	t.dbmu.Unlock()
	if ch == nil {
		return true
	}
	t.Rebuild() // publishes the setup state
	select {
	case <-stop:
		return false
	case <-ch:
		return true
	}
}
