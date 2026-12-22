package main

import (
	"os"
	"path/filepath"
	"strings"
)

// Two builds come from this code:
//   - the personal one (build.bat): data in %LOCALAPPDATA%\GameLog, backups next to the exe;
//   - the one to give away (build.bat share, or -ldflags "-X main.edition=share"): everything in a GameLog-data
//     folder next to the exe, no account built in, and a first-run screen that asks for the Steam folder.
//
// Both can run on the same PC without touching each other: different data folder, port, autostart entry
// and single-instance mutex.

var edition = "" // set to "share" at build time

// accounts a private build can come with, set with -ldflags "-X main.presetMain=SteamName -X 'main.presetLol=Name#TAG' -X main.presetChess=name"
var presetMain, presetLol, presetLolRegion, presetChess = "", "", "euw1", ""

func shareEdition() bool { return edition == "share" }

// portableFolder is the data folder's name next to GameLog.exe in the shared build.
const portableFolder = "GameLog-data"

// defaultPort is where the dashboard listens: the shared build keeps clear of the personal one.
func defaultPort() int {
	if shareEdition() {
		return 47821
	}
	return 47811
}

// mainAccountDefault is the account that is not auto-backed up when nobody chose one (none in the shared build).
func mainAccountDefault() string {
	if shareEdition() {
		return ""
	}
	return presetMain
}

// portableDataDir is GameLog-data next to the exe, or a folder in %LOCALAPPDATA% when that place is read-only.
func portableDataDir(exe string) string {
	if exe != "" {
		dir := filepath.Join(filepath.Dir(exe), portableFolder)
		if writableDir(dir) {
			return dir
		}
	}
	return filepath.Join(filepath.Dir(defaultDataDir()), "GameLog-share")
}

func writableDir(dir string) bool {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false
	}
	probe := filepath.Join(dir, ".write-test")
	if err := os.WriteFile(probe, nil, 0o644); err != nil {
		return false
	}
	_ = os.Remove(probe)
	return true
}

// otherInstall is set when the shared build runs on a PC that also has the personal GameLog (the owner trying it):
// then it leaves the desktop shortcut and the "GameLog" autostart entry alone.
var otherInstall bool

func detectOtherInstall(dataDir string) bool {
	if !shareEdition() {
		return false
	}
	personal := defaultDataDir()
	if strings.EqualFold(filepath.Clean(personal), filepath.Clean(dataDir)) {
		return false
	}
	_, err := os.Stat(filepath.Join(personal, "gamelog.json"))
	return err == nil
}

// windowTitle is the page title, which Edge uses for the app window that GameLog looks for when it is opened
// again. Next to the personal GameLog the shared copy needs its own, or it would bring up the other one.
func windowTitle() string {
	if otherInstall {
		return "GameLog (shared copy)"
	}
	return "GameLog"
}

// runValueName is the autostart entry's name under HKCU\...\Run.
func runValueName() string {
	if otherInstall {
		return "GameLog-share"
	}
	return "GameLog"
}

// inTempDir tells whether the exe was started from a temporary folder (opened straight from a zip, say):
// its GameLog-data would be lost, so the first-run screen says so.
func inTempDir(exe string) bool {
	tmp := os.TempDir()
	if exe == "" || tmp == "" {
		return false
	}
	rel, err := filepath.Rel(strings.ToLower(filepath.Clean(tmp)), strings.ToLower(filepath.Clean(exe)))
	return err == nil && !strings.HasPrefix(rel, "..")
}
