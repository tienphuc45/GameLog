package main

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Save backups work like a local Steam Cloud: every time a game played on a shared (non-main) account
// closes, its saves are zipped into <GameLog folder>\SaveBackups\<Game name> (<appid>)\. After an
// uninstall/reinstall, the "Khôi phục game" tab puts them back, optionally into another account's folder.

// backupRootFor picks where backups live: next to GameLog.exe (Documents\GameLog\SaveBackups) when that
// folder is writable, otherwise in the data folder. The shared build keeps them inside GameLog-data.
func backupRootFor(env *Env) string {
	if env.Dev {
		return filepath.Join(env.DataDir, "backups")
	}
	if shareEdition() { // one folder to carry around: GameLog-data\SaveBackups
		return filepath.Join(env.DataDir, "SaveBackups")
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Join(filepath.Dir(exe), "SaveBackups")
		if err := os.MkdirAll(dir, 0o755); err == nil {
			probe := filepath.Join(dir, ".write-test")
			if os.WriteFile(probe, nil, 0o644) == nil {
				os.Remove(probe)
				return dir
			}
		}
	}
	return filepath.Join(env.DataDir, "backups")
}

var reDirApp = regexp.MustCompile(`^(?:.*\()?([0-9]+)\)?$`)

// appOfDir reads the app id from a backup folder name: "1245620" or "ELDEN RING (1245620)".
func appOfDir(name string) string {
	if m := reDirApp.FindStringSubmatch(name); m != nil {
		return m[1]
	}
	return ""
}

var badPathChars = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f™®©]+`)

func niceDirName(name, app string) string {
	n := strings.TrimSpace(badPathChars.ReplaceAllString(name, " "))
	n = strings.Join(strings.Fields(n), " ")
	if len(n) > 60 {
		n = strings.TrimSpace(n[:60])
	}
	if n == "" || n == app || strings.HasPrefix(n, "App ") {
		return app
	}
	return n + " (" + app + ")"
}

// gameNames is the name lookup used for backup folder names (kept apart from dbmu: backups run on their own).
type gameNames struct {
	mu sync.Mutex
	m  map[string]string
}

func (g *gameNames) set(m map[string]string) {
	c := make(map[string]string, len(m))
	for k, v := range m {
		c[k] = v
	}
	g.mu.Lock()
	g.m = c
	g.mu.Unlock()
}

func (g *gameNames) get(app string) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.m[app]
}

// backupDir is the folder of one game's backups: an existing folder for the app if there is one,
// else a new "<Game name> (<appid>)".
func (t *Tracker) backupDir(app string) string {
	if ents, err := os.ReadDir(t.backupRoot); err == nil {
		for _, e := range ents {
			if e.IsDir() && appOfDir(e.Name()) == app {
				return filepath.Join(t.backupRoot, e.Name())
			}
		}
	}
	return filepath.Join(t.backupRoot, niceDirName(t.names.get(app), app))
}

// backupApps lists every app that has a backup folder.
func (t *Tracker) backupApps() []string {
	ents, _ := os.ReadDir(t.backupRoot)
	var out []string
	for _, e := range ents {
		if a := appOfDir(e.Name()); e.IsDir() && a != "" {
			out = append(out, a)
		}
	}
	sort.Strings(out)
	return out
}

// tidyBackupDirs gives folders named only by app id the game's name once it is known.
func (t *Tracker) tidyBackupDirs() {
	ents, _ := os.ReadDir(t.backupRoot)
	for _, e := range ents {
		if !e.IsDir() || appOfDir(e.Name()) != e.Name() {
			continue
		}
		app := e.Name()
		nice := niceDirName(t.names.get(app), app)
		if nice == app {
			continue
		}
		if err := os.Rename(filepath.Join(t.backupRoot, app), filepath.Join(t.backupRoot, nice)); err == nil {
			t.manMu.Lock()
			t.manCache = map[string]BackupInfo{}
			t.manMu.Unlock()
		}
	}
}

// migrateBackups moves backups from the old place (%LOCALAPPDATA%\GameLog\backups) to the new root.
func migrateBackups(from, to string) {
	if from == to {
		return
	}
	ents, err := os.ReadDir(from)
	if err != nil {
		return
	}
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		src, dst := filepath.Join(from, e.Name()), filepath.Join(to, e.Name())
		if os.Rename(src, dst) == nil {
			continue
		}
		// another drive or the folder exists: copy file by file
		_ = os.MkdirAll(dst, 0o755)
		fs, _ := os.ReadDir(src)
		for _, f := range fs {
			if f.IsDir() {
				continue
			}
			if copyFile(filepath.Join(src, f.Name()), filepath.Join(dst, f.Name())) == nil {
				os.Remove(filepath.Join(src, f.Name()))
			}
		}
		os.Remove(src)
	}
	os.Remove(from)
	log.Printf("backups moved to %s", to)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if _, err := os.Stat(dst); err == nil {
		return nil // already there
	}
	out, err := os.Create(dst + ".tmp")
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(dst + ".tmp")
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	if fi, err := os.Stat(src); err == nil {
		_ = os.Chtimes(dst+".tmp", fi.ModTime(), fi.ModTime())
	}
	return os.Rename(dst+".tmp", dst)
}

// ---------- accounts in save paths ----------

func steam64(acct string) string {
	n, err := strconv.ParseUint(acct, 10, 64)
	if err != nil {
		return ""
	}
	return strconv.FormatUint(n+steamID64Base, 10)
}

func acctOf64(s string) string {
	n, err := strconv.ParseUint(s, 10, 64)
	if err != nil || n < steamID64Base || len(s) != 17 {
		return ""
	}
	return strconv.FormatUint(n-steamID64Base, 10)
}

func splitPath(p string) []string {
	return strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == '\\' })
}

// pathAccount finds the Steam account a save path belongs to: userdata\<id>\… or a SteamID64 folder.
func pathAccount(p string) string {
	segs := splitPath(p)
	for i, s := range segs {
		if strings.EqualFold(s, "userdata") && i+1 < len(segs) {
			if _, err := strconv.ParseUint(segs[i+1], 10, 64); err == nil {
				return segs[i+1]
			}
		}
		if a := acctOf64(s); a != "" {
			return a
		}
	}
	return ""
}

// filesOfAccount keeps the saves that belong to acct or to no account (other accounts' folders are left out).
func filesOfAccount(files []string, acct string) []string {
	if acct == "" {
		return files
	}
	var out []string
	for _, f := range files {
		if a := pathAccount(f); a == "" || a == acct {
			out = append(out, f)
		}
	}
	return out
}

// remapPath moves a save path from one account's folder to another's (userdata id and SteamID64 forms).
func remapPath(p, from, to string) string {
	if from == "" || to == "" || from == to {
		return p
	}
	f64, t64 := steam64(from), steam64(to)
	sep := string(filepath.Separator)
	if strings.Contains(p, `\`) {
		sep = `\`
	}
	lead := ""
	if strings.HasPrefix(p, sep+sep) {
		lead = sep + sep
	} else if strings.HasPrefix(p, sep) {
		lead = sep
	}
	segs := splitPath(p)
	for i, s := range segs {
		switch s {
		case from:
			if i > 0 && strings.EqualFold(segs[i-1], "userdata") {
				segs[i] = to
			}
		case f64:
			segs[i] = t64
		}
	}
	return lead + strings.Join(segs, sep)
}

// isMainAccount tells whether acct is the account set as main (by login, profile name or id).
func (t *Tracker) isMainAccount(acct string) bool {
	main := strings.TrimSpace(t.db.Config.MainAccount)
	if main == "" || acct == "" {
		return false
	}
	if strings.EqualFold(main, acct) {
		return true
	}
	if a, ok := t.accounts[acct]; ok {
		return strings.EqualFold(a.Login, main) || strings.EqualFold(a.Persona, main)
	}
	return false
}

// mainAccountID resolves the main account setting to an account id ("" when unknown).
func mainAccountID(main string, accounts map[string]Account) string {
	main = strings.TrimSpace(main)
	if main == "" {
		return ""
	}
	if _, ok := accounts[main]; ok {
		return main
	}
	for id, a := range accounts {
		if strings.EqualFold(a.Login, main) || strings.EqualFold(a.Persona, main) {
			return id
		}
	}
	return ""
}

// ---------- restore tab ----------

type BackupBrief struct {
	ID         string   `json:"id"`
	Created    int64    `json:"created"`
	Reason     string   `json:"reason"`
	Slots      []string `json:"slots,omitempty"`
	Account    string   `json:"account,omitempty"`
	NFiles     int      `json:"nFiles"`
	Bytes      int64    `json:"bytes"`
	Paths      []string `json:"paths"`
	Remappable bool     `json:"remappable"` // the saves sit in an account folder, so they can go to another account
	PreRestore bool     `json:"preRestore,omitempty"`
	Mid        bool     `json:"mid,omitempty"` // a save point taken while playing
	Pinned     bool     `json:"pinned,omitempty"`
	Label      string   `json:"label,omitempty"`
	Missing    int      `json:"missing"` // files of this backup that are not on disk right now
}

type RestoreGame struct {
	App       string        `json:"app"`
	Name      string        `json:"name"`
	Installed bool          `json:"installed"`
	Running   bool          `json:"running"`
	Count     int           `json:"count"`
	Bytes     int64         `json:"bytes"`
	Disk      int64         `json:"disk"` // size of its zips, the figure the page shows
	Backups   []BackupBrief `json:"backups"`
}

func briefOf(b BackupInfo) BackupBrief {
	br := BackupBrief{ID: b.ID, Created: b.Created, Reason: b.Reason, Slots: b.Slots, Account: b.Account, NFiles: len(b.Files), Bytes: b.Bytes,
		PreRestore: strings.HasPrefix(b.ID, "pre_restore_"), Mid: strings.HasPrefix(b.ID, "mid_")}
	for i, f := range b.Files {
		if i < 6 {
			br.Paths = append(br.Paths, f.Path)
		}
		a := pathAccount(f.Path)
		if a != "" {
			br.Remappable = true
			if br.Account == "" {
				br.Account = a
			}
		}
		if _, err := os.Stat(f.Path); err != nil {
			br.Missing++
		}
	}
	return br
}

// restoreList is every game that has backups, newest backup first, for the "Khôi phục game" tab.
func (t *Tracker) restoreList(installed map[string]bool, live map[string]bool) []RestoreGame {
	var out []RestoreGame
	for _, app := range t.backupApps() {
		bs := t.listBackups(app)
		if len(bs) == 0 {
			continue
		}
		rg := RestoreGame{App: app, Name: t.names.get(app), Installed: installed[app], Running: live[app], Count: len(bs)}
		if rg.Name == "" {
			rg.Name = bs[0].Game
		}
		for i, b := range bs {
			rg.Bytes += b.Bytes
			rg.Disk += b.disk
			if i < 90 {
				br := briefOf(b)
				br.Label, br.Pinned = t.db.Pins[app][b.ID]
				rg.Backups = append(rg.Backups, br)
			}
		}
		out = append(out, rg)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Backups[0].Created > out[j].Backups[0].Created })
	return out
}
