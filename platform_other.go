//go:build !windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
)

func defaultDataDir() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".gamelog")
}

func DefaultEnv() *Env {
	h, _ := os.UserHomeDir()
	return DevEnv(filepath.Join(h, "steam-data"), defaultDataDir())
}

func openURL(u string)    { _ = exec.Command("xdg-open", u).Start() }
func openFolder(p string) { _ = exec.Command("xdg-open", p).Start() }

func AutostartEnabled() bool     { return false }
func SetAutostart(on bool) error { return nil }

func acquireSingleInstance(name string) bool { return true }

func replaceOldExes()    {}
func killOlderGameLogs() {}
