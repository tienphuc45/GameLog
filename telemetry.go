package main

// Tier 3: live telemetry (off by default, no modules shipped).
//
// A LiveTelemetryHook may read a single-player game's own log files or, read-only, its memory while it runs,
// and report counters such as deaths or parries. Rules for any module plugged in here:
//   - only offline, single-player games; never a game protected by anti-cheat
//   - read-only: no writes to the game's memory or files
//   - disabled until the user turns it on in Settings
type LiveTelemetryHook interface {
	AppID() string
	Name() string
	Start(pid uint32) error
	Poll() map[string]float64 // counters since Start, e.g. {"deaths": 3, "parry_boss": 12}
	Stop()
}

// telemetryHooks lists the modules compiled into this build. It is empty on purpose.
var telemetryHooks []LiveTelemetryHook

// onSessionEnd runs when Windows logs off or shuts down, before the process is killed.
var onSessionEnd func()
