//go:build !windows

package main

func startTray(dataDir string, onOpen, onBackups, onQuit func()) {}
func stopTray()                                                  {}
