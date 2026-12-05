//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"strconv"
)

type procInfo struct {
	PID  uint32
	Path string
}

// listProcesses on Linux reads /proc (used for local testing only).
func listProcesses() []procInfo {
	ds, _ := os.ReadDir("/proc")
	var out []procInfo
	for _, d := range ds {
		pid, err := strconv.Atoi(d.Name())
		if err != nil {
			continue
		}
		// prefer the script path for interpreters so tests can fake a game exe
		if b, err := os.ReadFile(filepath.Join("/proc", d.Name(), "cmdline")); err == nil {
			for _, arg := range splitNull(b) {
				if filepath.IsAbs(arg) {
					out = append(out, procInfo{uint32(pid), arg})
				}
			}
		}
	}
	return out
}

func splitNull(b []byte) []string {
	var out []string
	start := 0
	for i, c := range b {
		if c == 0 {
			if i > start {
				out = append(out, string(b[start:i]))
			}
			start = i + 1
		}
	}
	return out
}

func activeSteamAccount() string { return os.Getenv("GAMELOG_ACCOUNT") }

func steamAppRunning(app string) (known, running bool) { return false, false }
