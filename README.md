<div align="center">

# 🎮 GameLog

**A quiet gaming journal for Steam on Windows.**
GameLog runs in the system tray, records when and how long you play, reads your achievements and Steam stats, and backs up your save files automatically — all in a single `.exe`, with nothing to install and nothing sent to the internet.

[![Release](https://img.shields.io/github/v/release/tienphuc45/GameLog?label=download&style=for-the-badge)](https://github.com/tienphuc45/GameLog/releases/latest)
![Windows](https://img.shields.io/badge/Windows-10%20%7C%2011-0078D6?style=for-the-badge&logo=windows)
![Go](https://img.shields.io/badge/Go-1.24-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/license-MIT-green?style=for-the-badge)

English · Tiếng Việt · Deutsch (switch any time in the app)

![Calendar view](docs/screenshots/calendar.png)

</div>

---

## Contents

- [Features](#features)
- [Screenshots](#screenshots)
- [Quick start](#quick-start)
- [Using GameLog](#using-gamelog)
- [Save backups](#save-backups)
- [Command-line options](#command-line-options)
- [Where your data lives](#where-your-data-lives)
- [Privacy](#privacy)
- [FAQ & troubleshooting](#faq--troubleshooting)
- [Building from source](#building-from-source)
- [Adding support for a game](#adding-support-for-a-game)
- [Project layout](#project-layout)
- [Changelog](#changelog)
- [License](#license)

---

## Features

**Play-time tracking**
- Detects running Steam games every 4 seconds (process list + Steam's own logs) and records each session with start, end and length.
- Subtracts time the PC was asleep. Optionally subtracts AFK time (no keyboard, mouse or Xbox controller input for N minutes) so the clock only counts real play.
- Handles several Steam accounts on one PC, including offline accounts — every session is tied to the account that played it.
- Survives crashes, app restarts and Windows shutdowns without losing or doubling sessions.

**Dashboard (opens in your browser)**
- **Calendar** — month view with a coloured bar per game per day; click a day to see every session, add a session note, and see bosses/achievements that happened that day.
- **By game** — hours on this PC, hours this month, longest daily streak, last played, achievements (only *yours*), Steam stats, and what could be read from the save file. Sort by play time, last played, name, number of sessions, hours this month, achievement %, or genre.
- **Player profile** — a play-style profile on five axes (*Veteran / high skill*, *Risk addict*, *Safe tactician*, *100% hunter*, *Never give up*), scored **only from real numbers** — an axis without data stays empty instead of guessed. Per-game titles and comments, searchable by game, genre or style.
- **Settings & system** — Steam and Documents folders, save folders per game, backup limits, AFK, language, theme, log viewer, export / import of all data.
- Live top bar: timer for the session in progress, active save slot, latest backup.

**Reading save files**
- Built-in readers for *Slay the Spire 2*, *Elden Ring*, *Star Wars Jedi: Survivor* and *Hades II* (deaths, boss deaths, boss wins, runs …).
- A heuristic scanner for other games: recognises JSON, XML, INI and Unreal Engine GVAS saves and pulls out keys such as deaths or difficulty.
- Automatically finds save folders in `AppData\Local`, `LocalLow`, `Roaming`, `Saved Games` and `Documents` (OneDrive-redirected folders included). You can add or ignore folders by hand.
- Manual entries for things no file records: deaths on the road / to a boss, Issen, parries, heals, bosses defeated, endings, costumes, weapons, quests, hidden items, notes.

**Save backups** — see [below](#save-backups).

**Small and self-contained**
- One ~8 MB `.exe`, no installer, no runtime, no admin rights.
- Only one copy runs at a time; starting a newer version cleanly replaces an older one that is still running.
- Optional *Start with Windows* from the tray menu.

---

## Screenshots

> Taken with `GameLog.exe --demo` (made-up sample data).

| By game | Player profile |
|---|---|
| ![By game](docs/screenshots/games.png) | ![Player profile](docs/screenshots/profile.png) |

| Settings & system |
|---|
| ![Settings](docs/screenshots/settings.png) |

---

## Quick start

**Requirements:** Windows 10 or 11 (64-bit) and the Steam client installed.

1. Go to the [**Releases**](https://github.com/tienphuc45/GameLog/releases/latest) page and download **`GameLog.exe`**.
2. Put it anywhere you like, for example `C:\Tools\GameLog\GameLog.exe`.
3. Double-click it.
   - Windows SmartScreen may say *"Windows protected your PC"* because the file is not code-signed. Click **More info → Run anyway**. (If you prefer, [build it yourself](#building-from-source) from this source code.)
4. Your browser opens the dashboard at **http://127.0.0.1:47811** and a GameLog icon appears in the system tray (bottom right, possibly under the **^** arrow).
5. Play a game. When you come back, the session is in the calendar.

**Want to look around first?** Run `GameLog.exe --demo` — it shows sample data on port 47812 and does not touch Steam.

**Start automatically:** right-click the tray icon → **Start with Windows**. GameLog then starts silently in the background at login.

---

## Using GameLog

### Tray menu

| Item | What it does |
|---|---|
| **Open dashboard** | Opens the dashboard in your default browser (double-clicking the icon does the same). |
| **Open backup folder** | Opens the folder with all `.zip` save backups. |
| **Start with Windows** | Toggles auto-start at login (runs with `--background`). |
| **Quit GameLog** | Stops tracking. A session in progress is saved normally. |

### Language and theme

The interface starts in **English**. Change it in the drop-down at the top right or in **Settings & system** — English, Tiếng Việt and Deutsch are available. Achievement names follow the language when Steam provides a translation. Dark, light and automatic theme are in Settings.

### Achievements

GameLog shows **only your own achievements**. If you share a PC (or an offline account) with someone else, an achievement they unlocked is counted as yours only once *you* do it again — detected from Steam's counters, from a snapshot taken during your session, or by pressing **"I did this"**.

### Manual entries

Some games keep their interesting numbers encrypted or don't store them at all. In **By game**, use the manual entry box to log deaths, Issen, parries, bosses, endings, unlocks or plain notes. These feed the same statistics and play-style profile as numbers read from save files.

### Phone or another device

The dashboard only listens on `127.0.0.1` (this PC). That is deliberate: nothing on your network can reach it by default.

---

## Save backups

- A backup is made **automatically when you close a game**, and you can make one by hand at any time.
- Backups are `.zip` files with a manifest (game, account, time, reason, file list).
- **Skipped if nothing changed** (SHA-256 of the save files), so playing for 2 minutes without saving doesn't create clutter.
- Limits per game (number of backups) and in total (MB) — the oldest are removed first.
- **Restore** from the dashboard. Before restoring, GameLog first saves your current files as a `pre_restore` backup, and it refuses to restore while the game is running.
- Files that are locked by the game are never written into a half-empty zip; the backup is retried later.

> ⚠️ Backups protect against corrupted or overwritten saves, not against disk failure. For that, copy the backup folder to another drive or cloud storage from time to time.

---

## Command-line options

| Option | Description |
|---|---|
| *(none)* | Normal start: tray icon, background tracking, opens the dashboard. |
| `--background` | Start without opening the browser (used by *Start with Windows*). |
| `--demo` | Sample data on port 47812; Steam is not read and nothing real is changed. |
| `--port 47811` | Dashboard port. If it is taken, GameLog uses the next free port and remembers it. |
| `--data <folder>` | Use another data folder instead of `%LOCALAPPDATA%\GameLog`. |
| `--dump` | Print the current state as JSON and exit (for debugging / scripting). |
| `--root <folder>` | Developer mode: read a fake folder tree (`Steam/`, `Documents/`, …) instead of the real PC. |

---

## Where your data lives

Everything is in **`%LOCALAPPDATA%\GameLog`** (paste that into the Explorer address bar):

| File / folder | Contents |
|---|---|
| `gamelog.json` | Sessions, notes, manual entries, settings |
| `backups\` | Save backups (`.zip`), one folder per game |
| `gamelog.log` | Log, rotated at 5 MB × 3 files (also viewable in Settings) |
| `port.txt` | The port currently in use |
| `demo\` | Data for `--demo` mode, kept separate |

**Moving to a new PC:** Settings & system → **Export all data**, then **Import** on the new PC. Settings, game names (also of uninstalled games) and save folders are kept.

**Uninstalling:** quit GameLog from the tray, turn off *Start with Windows* first if you enabled it, delete `GameLog.exe`, and delete `%LOCALAPPDATA%\GameLog` if you don't want to keep your history and backups.

---

## Privacy

- GameLog makes **no internet connections**. It reads files Steam already keeps on your disk (`steamapps`, `appcache/stats`, `logs`, `loginusers.vdf` …) and your save folders.
- The dashboard listens on `127.0.0.1` only.
- No telemetry, no accounts, no analytics. Your data stays in `%LOCALAPPDATA%\GameLog`.

---

## FAQ & troubleshooting

**The dashboard doesn't open.**
Double-click the tray icon, or open `http://127.0.0.1:47811`. If another program uses that port, check `%LOCALAPPDATA%\GameLog\port.txt` for the port GameLog picked.

**A game isn't detected.**
Only games installed through Steam are tracked. Make sure Steam's install path is right in **Settings & system** (GameLog finds it via the registry; you can set it by hand). Non-Steam shortcuts are not tracked.

**"No data in the save file".**
The save could not be read (encrypted, compressed or unknown format). GameLog never invents numbers — use manual entries, or [add a reader](#adding-support-for-a-game) for that game.

**The save folder is wrong or missing.**
Open the game in **By game** → save folders → paste the correct path, or remove a folder that doesn't belong to the game.

**Anti-cheat games.**
GameLog only reads process names and files; it does not inject into or read the memory of any game.

**My play time looks too high.**
Turn on AFK subtraction in Settings and choose how many idle minutes count as AFK.

**I updated and the language changed to English.**
Since 1.3.0 English is the default. Pick your language once in the top-right drop-down; it is saved.

---

## Building from source

You need [Go 1.24+](https://go.dev/dl/). No other dependencies — only the Go standard library is used.

```bat
git clone https://github.com/tienphuc45/GameLog.git
cd GameLog
build.bat
```

or by hand:

```bat
go vet .
go test ./...
go build -trimpath -ldflags "-H windowsgui -s -w" -o GameLog.exe .
```

Cross-compiling from Linux/macOS works too:

```sh
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -s -w" -o GameLog.exe .
```

The code also builds and runs on Linux/macOS (without tray and Windows-specific parts), which is handy for `--demo` and tests.

**Releases** are built by GitHub Actions: publish a new release (for example tag `v1.3.0`) on GitHub and the workflow in `.github/workflows/release.yml` tests the code, builds `GameLog.exe` and attaches it to that release.

---

## Adding support for a game

1. Write a function `func(e *Env, sessions []Session) *Deep` in `adapters.go`.
2. Register it in the `adapters` map under the game's Steam AppID.
3. Fill `Deep.Metrics` with the keys `deaths`, `bossDeaths`, `eliteDeaths`, `normalDeaths`, `bossWins` so the statistics and play-style profile can use them.
4. **Don't make numbers up**: leave a field empty if it can't be read — the interface then says *"No data in the save file"*.

User-facing text is written in Vietnamese in the source and translated through the catalog in `i18n.go` (Go) and `I18N` in `web/index.html` (interface). Add English and German entries for any new string.

Pull requests are welcome.

---

## Project layout

| File | Purpose |
|---|---|
| `main.go` | Start-up, command-line flags, single instance |
| `tracker.go` | 4-second tracking loop: game processes, Steam logs, save files; builds the dashboard data |
| `sessions.go` | Reads `gameprocess_log`, `connection_log`; merges sessions |
| `steam.go` | Game library, accounts, achievements and stats from `appcache/stats` |
| `adapters.go` | Save-file readers per AppID (Slay the Spire 2, Elden Ring, Jedi: Survivor, Hades II) |
| `heuristic.go` | Save format detection, heuristic key scan (JSON, XML, INI, Unreal GVAS), save-folder discovery |
| `action.go` | Deaths / Issen / parry / unlock statistics and manual entries |
| `persona.go` | Five-axis play-style scoring, from real numbers only |
| `profile.go` | Titles and comments per game, overview |
| `backup.go` | `.zip` backups with manifest, restore |
| `vdf.go` | Parser for Steam's VDF/ACF files |
| `i18n.go` | Translations (Vietnamese source → English, German) |
| `web.go`, `web/index.html` | Local HTTP API and the dashboard |
| `proc_windows.go`, `tray_windows.go`, `platform_windows.go`, `registry_windows.go`, `afk_windows.go` | Processes, tray icon, Windows APIs, registry, input idle time |
| `telemetry.go` | Interface `LiveTelemetryHook` for future live-telemetry modules (none shipped) |
| `core_test.go` | Tests |

---

## Changelog

See [CHANGELOG.md](CHANGELOG.md).

## License

[MIT](LICENSE) — free to use, modify and share.

GameLog is not affiliated with or endorsed by Valve or Steam. Game names belong to their respective owners.
