//go:build windows

package main

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const createNoWindow = 0x08000000

func hiddenCmd(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	return c
}

func defaultDataDir() string {
	if d := os.Getenv("LOCALAPPDATA"); d != "" {
		return filepath.Join(d, "GameLog")
	}
	return filepath.Join(os.Getenv("USERPROFILE"), "AppData", "Local", "GameLog")
}

func firstDir(cands ...string) string {
	for _, c := range cands {
		if c == "" {
			continue
		}
		if fi, err := os.Stat(c); err == nil && fi.IsDir() {
			return c
		}
	}
	for _, c := range cands {
		if c != "" {
			return c
		}
	}
	return ""
}

func DefaultEnv() *Env {
	steam := regString(`Software\Valve\Steam`, "SteamPath")
	if steam == "" {
		steam = `C:\Program Files (x86)\Steam`
	}
	steam = filepath.Clean(strings.ReplaceAll(steam, "/", `\`))
	home := os.Getenv("USERPROFILE")
	// Known folders follow OneDrive redirection and folders moved to another drive.
	var docs []string
	add := func(p string) {
		if p == "" {
			return
		}
		for _, d := range docs {
			if strings.EqualFold(d, p) {
				return
			}
		}
		docs = append(docs, p)
	}
	add(knownFolder(folderDocuments))
	if od := os.Getenv("OneDrive"); od != "" {
		for _, n := range []string{"Documents", "Dokumente", "Tài liệu"} {
			if fi, err := os.Stat(filepath.Join(od, n)); err == nil && fi.IsDir() {
				add(filepath.Join(od, n))
			}
		}
	}
	if fi, err := os.Stat(filepath.Join(home, "Documents")); err == nil && fi.IsDir() {
		add(filepath.Join(home, "Documents"))
	}
	if len(docs) == 0 {
		docs = []string{filepath.Join(home, "Documents")}
	}
	e := &Env{
		Steam:      steam,
		Roaming:    firstDir(knownFolder(folderRoamingAppDat), os.Getenv("APPDATA")),
		Local:      firstDir(knownFolder(folderLocalAppData), os.Getenv("LOCALAPPDATA")),
		LocalLow:   firstDir(knownFolder(folderLocalAppLow), filepath.Join(home, "AppData", "LocalLow")),
		SavedGames: firstDir(knownFolder(folderSavedGames), filepath.Join(home, "Saved Games")),
		Documents:  docs,
		DataDir:    defaultDataDir(),
	}
	e.RefreshLibraries()
	return e
}

func openURL(u string) {
	_ = hiddenCmd("rundll32", "url.dll,FileProtocolHandler", u).Start()
}

func openFolder(p string) {
	_ = exec.Command("explorer.exe", p).Start()
}

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

func AutostartEnabled() bool {
	return regString(runKey, "GameLog") != ""
}

func SetAutostart(on bool) error {
	if !on {
		return regDelete(runKey, "GameLog")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if selfPath != "" {
		exe = selfPath
	}
	return regSetString(runKey, "GameLog", `"`+exe+`" --background`)
}

// selfPath is where this exe lives after replaceOldExes renamed it (os.Executable may still report the old name).
var selfPath string

// replaceOldExes deletes older GameLog executables next to this one and takes the name GameLog.exe,
// so the folder keeps a single app and "start with Windows" points at the new version.
func replaceOldExes() {
	self, err := os.Executable()
	if err != nil {
		return
	}
	dir := filepath.Dir(self)
	ms, _ := filepath.Glob(filepath.Join(dir, "*.exe"))
	for _, m := range ms {
		if strings.EqualFold(m, self) || !reGameLogExe.MatchString(filepath.Base(m)) {
			continue
		}
		if v := exeVersion(m); v != "" && versionLess(Version, v) {
			continue // a newer copy: keep it
		}
		var rerr error
		for i := 0; i < 20; i++ { // the old process may still be exiting
			if rerr = os.Remove(m); rerr == nil || os.IsNotExist(rerr) {
				break
			}
			time.Sleep(250 * time.Millisecond)
		}
		if rerr != nil && !os.IsNotExist(rerr) {
			log.Printf("could not delete old %s: %v", filepath.Base(m), rerr)
		} else {
			log.Printf("deleted old %s", filepath.Base(m))
		}
	}
	// the update script of earlier versions is no longer needed
	if err := os.Remove(filepath.Join(dir, "CapNhat.bat")); err == nil {
		log.Printf("deleted old CapNhat.bat")
	}
	target := filepath.Join(dir, "GameLog.exe")
	if !strings.EqualFold(self, target) {
		if _, err := os.Stat(target); os.IsNotExist(err) {
			// Windows lets a running exe be renamed (not deleted)
			if err := os.Rename(self, target); err == nil {
				log.Printf("renamed %s to GameLog.exe", filepath.Base(self))
				self = target
			} else {
				log.Printf("rename to GameLog.exe: %v", err)
			}
		}
	}
	selfPath = self
	if AutostartEnabled() {
		_ = SetAutostart(true) // point "start with Windows" at this file
	}
}

// killOlderGameLogs ends GameLog processes of an older version that did not quit when asked.
func killOlderGameLogs() {
	me := uint32(os.Getpid())
	for _, p := range listProcesses() {
		if p.PID == me || !reGameLogExe.MatchString(filepath.Base(p.Path)) {
			continue
		}
		if v := exeVersion(p.Path); v != "" && !versionLess(v, Version) {
			continue
		}
		h, err := syscall.OpenProcess(0x0001, false, p.PID) // PROCESS_TERMINATE
		if err != nil {
			continue
		}
		_ = syscall.TerminateProcess(h, 0)
		syscall.CloseHandle(h)
		log.Printf("ended old GameLog process %d (%s)", p.PID, filepath.Base(p.Path))
	}
}

var singleInstanceHandle uintptr

// acquireSingleInstance holds a named mutex for this data folder; false when another GameLog already has it.
func acquireSingleInstance(name string) bool {
	p, _ := syscall.UTF16PtrFromString(`Local\GameLog-` + name)
	h, _, err := syscall.NewLazyDLL("kernel32.dll").NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(p)))
	if h == 0 {
		return true // cannot tell: fall back to the port check
	}
	if errno, ok := err.(syscall.Errno); ok && errno == 183 { // ERROR_ALREADY_EXISTS
		syscall.CloseHandle(syscall.Handle(h))
		return false
	}
	singleInstanceHandle = h
	return true
}
