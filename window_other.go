//go:build !windows

package main

import "os"

func showWindow(url, dataDir string) { openURL(url) }

func createDesktopShortcut(exe, icon string) error { return nil }

func exePath() string { p, _ := os.Executable(); return p }

func closeWindow() {}
