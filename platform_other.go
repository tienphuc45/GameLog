//go:build !windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
)

func engineCmd(name string) *exec.Cmd { return exec.Command(name) }

func defaultDataDir() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".gamelog")
}

// DefaultEnv on Linux/macOS (development only): ~/steam-data laid out like a Windows PC, treated like a real
// install (Steam libraries read, first-run screen shown).
func DefaultEnv() *Env {
	h, _ := os.UserHomeDir()
	e := DevEnv(filepath.Join(h, "steam-data"), defaultDataDir())
	e.Dev = false
	e.RefreshLibraries()
	return e
}

func openURL(u string)    { _ = exec.Command("xdg-open", u).Start() }
func openFolder(p string) { _ = exec.Command("xdg-open", p).Start() }

func AutostartEnabled() bool     { return false }
func SetAutostart(on bool) error { return nil }

func acquireSingleInstance(name string) bool { return true }

func replaceOldExes()    {}
func killOlderGameLogs() {}
