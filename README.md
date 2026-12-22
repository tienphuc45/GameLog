<div align="center">

# 🎮 GameLog

**A quiet gaming journal for Steam on Windows.**
GameLog runs in the system tray, records when and how long you play, reads your achievements and Steam stats, and backs up your save files every time you close a game. It is one portable `.exe`: nothing to install, no account, and your data stays on your PC.

[![Download](https://img.shields.io/github/v/release/tienphuc45/GameLog?label=download&style=for-the-badge)](https://github.com/tienphuc45/GameLog/releases/latest)
![Windows](https://img.shields.io/badge/Windows-10%20%7C%2011-0078D6?style=for-the-badge&logo=windows)
![Go](https://img.shields.io/badge/Go-1.24-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/license-MIT-green?style=for-the-badge)

English · Tiếng Việt · Deutsch (switch any time in the app)

![Calendar](docs/screenshots/calendar.jpg)

</div>

---

## Contents

- [Features](#features)
- [Screenshots](#screenshots)
- [Quick start](#quick-start)
- [First-run setup](#first-run-setup)
- [Using GameLog](#using-gamelog)
- [Save backups and the Restore games tab](#save-backups-and-the-restore-games-tab)
- [View on your phone](#view-on-your-phone)
- [Where your data lives](#where-your-data-lives)
- [Updating](#updating)
- [Privacy](#privacy)
- [FAQ & troubleshooting](#faq--troubleshooting)
- [Command-line options](#command-line-options)
- [Building from source](#building-from-source)
- [Adding support for a game](#adding-support-for-a-game)
- [Project layout](#project-layout)
- [License](#license)

---

## Features

**Play-time tracking**
- Detects running Steam games every 4 seconds (process list + Steam's own logs) and records every session.
- Subtracts time the PC was asleep. Optionally subtracts AFK time (no keyboard, mouse or Xbox controller input for N minutes), so only real play is counted.
- Works with several Steam accounts on one PC, offline accounts included.
- Survives crashes, restarts and Windows shutdowns without losing or doubling sessions.

**Dashboard**
- Opens in its own app window (Edge app mode, built into Windows 10/11): no address bar, its own taskbar icon. Closing the window keeps GameLog running in the tray.
- **Calendar**: month view with the covers of the games you played; click a day to see each session in one of three styles. Column chart by day, week or month.
- **Game**: a shelf with what you play now and what you finished (more than once, if you like, each with its own date), and the list of every game. Each game's page has its play log, streaks, achievements, Steam stats and what could be read from the save file. Only blocks that have real data are shown.
- **The year**: totals, every day as a heat map, top games, records and a log. A new page starts by itself every 1 January.
- **League of Legends** and **chess** (Chess.com), if you want them: see [below](#league-of-legends-and-chess).
- **Themes**: dark and light (behind them the game you played last, with its logo), Christmas, Tết, five game themes that follow the game's own menus and lettering, or a theme made from any of your games. Every theme has several background pictures that change every ten minutes or on a button, some of them moving; add your own pictures and videos in the Theme window. They fit every window shape, 21:9 included.
- **Player profile**: a play-style profile on five axes (*Veteran / high skill*, *Risk addict*, *Safe tactician*, *100% hunter*, *Never give up*), scored **only from real numbers**. Hours by time of day and weekday, genres (hover to see the games behind each), per-game titles with filters and sorting.
- **Restore games**: every game with a save backup, even uninstalled ones, restorable in one click.
- **Settings** (gear icon, top right): Steam folder, main account, backup limits, AFK, language, theme, phone access, logs, export / import.

**Reading save files**
- Built-in readers for *Slay the Spire 2*, *Elden Ring*, *Star Wars Jedi: Survivor* and *Hades II* (deaths, boss deaths, boss wins, runs …).
- A heuristic scanner for other games: recognises JSON, XML, INI and Unreal Engine GVAS saves.
- Finds save folders automatically in `AppData\Local`, `LocalLow`, `Roaming`, `Saved Games` and `Documents` (OneDrive-redirected folders included).
- GameLog never invents numbers. If something can't be read, it says so.

**Portable and self-contained**
- One ~17 MB `.exe`. No installer, no runtime, no admin rights.
- All data sits in a `GameLog-data` folder next to the exe. Copy both to move to another PC.
- Only one copy runs at a time. Starting a newer version replaces the older one cleanly.

---

## Screenshots

> Taken with `GameLog.exe --demo` (made-up sample data).

| First-run setup | Game |
|---|---|
| ![Setup](docs/screenshots/setup.jpg) | ![Game](docs/screenshots/games.jpg) |

| Player profile | The year |
|---|---|
| ![Player profile](docs/screenshots/profile.jpg) | ![The year](docs/screenshots/year.jpg) |

| Christmas theme | Tết theme |
|---|---|
| ![Christmas theme](docs/screenshots/theme-christmas.jpg) | ![Tết theme](docs/screenshots/theme-tet.jpg) |

| Settings | On a phone |
|---|---|
| ![Settings](docs/screenshots/settings.jpg) | <img src="docs/screenshots/phone.jpg" width="260" alt="Phone view"> |

---

## Quick start

**Requirements:** Windows 10 or 11 (64-bit), the Steam client installed and signed in at least once.

1. Open [**Releases**](https://github.com/tienphuc45/GameLog/releases/latest) and download **`GameLog.exe`**.
2. Create a permanent folder, for example `Documents\GameLog`, and put `GameLog.exe` in it.
   Don't run it straight from a zip file or the Downloads preview: GameLog stores its data next to the exe, and a temporary folder would lose it. (GameLog warns you if you try.)
3. Double-click `GameLog.exe`.
   - Windows SmartScreen may show *"Windows protected your PC"* because the file is not code-signed. Click **More info → Run anyway**. If you prefer, [build it yourself](#building-from-source) from this source code.
4. Complete the [first-run setup](#first-run-setup) and press **Start**.
5. Play a game. When you come back, the session is in the calendar.

GameLog creates a **desktop shortcut** once. It also lives in the **system tray** (bottom right, maybe under the **^** arrow).

**Just want to look around?** Run `GameLog.exe --demo` from a command prompt. It shows sample data and doesn't touch Steam.

---

## First-run setup

The first time GameLog opens, it shows a short setup screen:

1. **Steam folder**: the folder that contains `steam.exe`, usually `C:\Program Files (x86)\Steam`. GameLog fills it in when it can find it, and **Choose folder…** opens the Windows folder picker. The folder is checked right away: GameLog tells you how many accounts and games it found, or warns you if you picked a game library (`SteamLibrary`) or another folder by mistake.
   *Not sure where Steam is?* Right-click your Steam shortcut → **Open file location**. Copy the path from the address bar and paste it.
2. **Your main account**: games played on this account already have Steam Cloud, so GameLog does not back them up. Games played on another account (borrowed or shared) are backed up every time you close them. Pick **"None: back up every account"** to back up everything.
3. **Start with Windows**: recommended, so no play time is missed.
4. **League and chess** (optional): your own Riot ID and Chess.com name, or a link to your profile (`op.gg/…`, `chess.com/member/…`). Both need the internet, so a box here allows it; it stays off when you leave this step empty. You can add or change the accounts later in the two tabs.

Press **Start**. After that, GameLog opens straight to the dashboard. You can change everything later in Settings.

---

## Using GameLog

### Tray menu

| Item | What it does |
|---|---|
| **Open dashboard** | Opens the GameLog window. Clicking the icon does the same. |
| **Open backup folder** | Opens the folder with your save backups. |
| **Start with Windows** | Turns auto-start at login on or off. |
| **Quit GameLog** | Stops tracking. A session in progress is saved normally. |

Closing the dashboard window does **not** quit GameLog; it keeps recording in the tray.

### Language and theme

The interface starts in **English**. Switch to **Tiếng Việt** or **Deutsch** with the drop-down at the top right; your choice is saved. Achievement names follow the language when Steam has a translation. Dark, light and automatic themes are in Settings.

### Pin to the taskbar with its own icon

Open the dashboard in Microsoft Edge, then **⋯ → Apps → Install this site as an app**, and pin the installed app. `GameLog.exe` must be running for the app to show data.

---

## League of Legends and chess

Both tabs can be hidden in Settings. They need the internet (Settings → Internet; off by default in the shared edition).

**League of Legends** reads your matches from Riot's official API. Riot requires a free key: sign in at [developer.riotgames.com](https://developer.riotgames.com), copy the *Development API Key* and paste it in the League tab together with your Riot ID and server. That key lasts 24 hours, enough to load your whole history; for automatic updates register a *Personal API Key* there. The key stays in `gamelog.json`: it is never shown again, exported or sent to a phone. GameLog isn't endorsed by Riot Games.

*ARAM: Mayhem* is not part of Riot's API. While the League client is open on the PC, GameLog reads those matches from the client's own match history: read only, on `127.0.0.1`, and only when the signed-in Riot ID is yours. The same way it shows your rank and a finished match seconds after the client has them, and a running match with both teams (from Riot's Live Client Data API). Without the client, new matches appear about half a minute after Riot has filed them, while the tab is open.

**Chess** reads the public data of a Chess.com member; a name is enough. *Download Stockfish* fetches the engine (GPL, a separate program) from its [official releases](https://github.com/official-stockfish/Stockfish/releases) and analyses your games in the background. The move ratings are GameLog's own and close to, not the same as, Chess.com's. While the tab is open GameLog looks for new games every minute; when they appear depends on Chess.com. Click an opening to watch it on a board (lines from the public-domain [lichess chess-openings](https://github.com/lichess-org/chess-openings) list).

---

## Save backups and the Restore games tab

- When you **close a game**, GameLog zips its save files into `GameLog-data\SaveBackups\<Game name> (<AppID>)\`.
- **While you play**, a save point is taken whenever the save changed (at most every 10 minutes, deleted after 7 days). Pin the ones you want to keep. If the PC goes off in the middle of a session, the save is backed up at the next start.
- It only takes the saves of the account that played (plus shared saves), never another account's.
- Games on your **main account** are skipped because Steam Cloud already keeps them. With no main account set, every game is backed up.
- A game that already has saves but no backup gets a **first backup** automatically.
- **Skipped if nothing changed** (SHA-256), with limits per game and in total; the oldest backups go first.
- Backups **survive uninstalling** the game. Reinstall it, open **Restore games**, and press **Restore** (latest backup or any older one).
- If Steam is signed in to a different account than the backup's, you can restore into the signed-in account's folder.
- Before restoring, GameLog saves your current files as a `pre_restore` backup. It refuses to restore while the game is running.

> ⚠️ Backups protect against broken or overwritten saves, not against a dead disk. Choose a folder on another drive under Settings → **Second copy** and every backup is copied there too.

---

## View on your phone

GameLog can show your journal on a phone on the **same home Wi-Fi**, or anywhere through **[Tailscale](https://tailscale.com)**.

1. Settings → **Phone access** → **Turn on phone access**.
2. Open one of the addresses shown there on your phone (Safari or Chrome).
3. Enter the **6-digit PIN** shown in Settings.
4. On iPhone: **Share → Add to Home Screen** for an app-like icon.

What the phone can and can't do:
- It can view the calendar, games, profile and achievements, add notes, mark achievements, trigger a backup and refresh.
- It **cannot** restore saves, change settings, quit the app or download the full export.
- 5 wrong PINs from one address lock that address out for 5 minutes. **Change PIN** signs out every phone.
- GameLog only listens on your PC's own network addresses, and only while phone access is on. Turning it off blocks remote access immediately. The PIN is never sent to the phone or put in exports.
- Language and theme on the phone are saved per device.
- **While the PC is off** the phone shows its last copy, if you opened GameLog through its `https://….ts.net` address (Tailscale Serve, below) and added that page to the Home Screen. A plain `http://` address can't do this: browsers only allow it over HTTPS.

### Home Screen widget (iPhone, via Tailscale)

`GET /api/widget` answers today's play time in a few hundred bytes: the total, each session (game, colour, start, end, live or AFK) the totals of the last 7 days, this month day by day and the figures to compare with. A ready-made widget for [Scriptable](https://scriptable.app) is in [`docs/GameLog-Widget.js`](docs/GameLog-Widget.js): put your address in its first line. It reads GameLog over HTTPS with **Tailscale Serve**:

1. Phone access is on (above), and the iPhone is on your tailnet.
2. In the Tailscale admin console → **DNS**, turn on **MagicDNS** and **HTTPS Certificates** (once).
3. On the PC, in a terminal: `tailscale serve --bg 47821` (the port in the address under Phone access; the personal build uses 47811). It stays on after a restart; `tailscale serve --https=443 off` stops it.
4. The widget reads `https://<pc-name>.<tailnet>.ts.net/api/widget`.

The small size (2×2) and the extra large size (4×6, new in iOS 27, needs Scriptable 1.8; also the wide one on the iPad) come in three versions. Type the number into the widget's **Parameter** (long-press → *Edit Widget*), with a theme after it if you like (`2 ff7`):

| Parameter | Small | Extra large |
|---|---|---|
| `1` (or empty) | today's time on the game's picture | the picture, today's sessions, 7-day chart |
| `2` | a 24-hour ring with each session where it was played | the same ring with the games below, and three progress rings: today against a usual day, 7 days against the 7 before, this month against the last |
| `3` | 7-day chart with the average | the month as a calendar of covers, and its most played games |

Over the tailnet (a Tailscale address, or Tailscale Serve) this one summary and the cover pictures need no PIN; on home Wi-Fi it does. Everything else that comes through Tailscale Serve still needs the PIN, and **Tailscale Funnel** (the open internet) is refused.

---

## Where your data lives

Everything is in the **`GameLog-data`** folder next to `GameLog.exe`:

| File / folder | Contents |
|---|---|
| `gamelog.json` | Sessions, achievements you claimed, settings |
| `SaveBackups\` | Save backups (`.zip`), one folder per game |
| `gamelog.log` | Log, rotated at 5 MB × 3 files (also viewable in Settings) |
| `port.txt` | The port in use (default 47821) |
| `art\` | Cover pictures. Your own go in `art\<AppID>\custom_cover.jpg` (or `custom_hero`, `custom_logo`) |
| `lol\`, `chess\` | Matches, games, analyses, Stockfish |
| `window\` | The app window's browser profile |

If the exe's folder is read-only, GameLog uses `%LOCALAPPDATA%\GameLog-share` instead.

**Moving to a new PC:** copy `GameLog.exe` **and** `GameLog-data` together. Alternatively, use Settings → **Export all data**, then **Import** on the new PC.

**Uninstalling:** quit GameLog from the tray, turn off *Start with Windows* first if you enabled it, then delete `GameLog.exe`, the desktop shortcut and (if you don't want your history and backups) `GameLog-data`.

---

## Updating

Download the new `GameLog.exe` and put it in the **same folder**, replacing the old one, then start it. If an older GameLog is still running from that folder, the new one closes it and takes over; your data stays where it is. A pinned taskbar shortcut keeps working because the program is always called `GameLog.exe`.

---

## Privacy

- GameLog reads files that Steam already keeps on your disk (`steamapps`, `appcache/stats`, `logs`, `loginusers.vdf` …) and your save folders.
- The dashboard listens only on `127.0.0.1`, unless you turn on phone access.
- **Internet:** the shared edition makes no connection until you turn on Settings → Internet. Then it only *reads* from these places: Steam's image and store servers (covers, names and achievement lists of your games), steamcommunity.com (name, picture and background of your public profile), Riot (your matches, champion pictures), CommunityDragon (League icons), Chess.com (public games and your picture there), the makers' own picture pages for the five game themes (PlayStation, Rockstar, Square Enix's picture album) and GitHub (Stockfish, when you press the button). Requests name an app id, your Steam account number, your Riot ID or a Chess.com name, nothing else. The list is in `net.go`; everything else is refused.
- No telemetry, no accounts, no analytics. Your data stays in `GameLog-data`.

---

## FAQ & troubleshooting

**The dashboard doesn't open.**
Click the tray icon. Or open `http://127.0.0.1:47821`, or the port in `GameLog-data\port.txt` if another program took that one.

**"There is no folder … Steam" during setup.**
Steam is installed somewhere else. Use **Choose folder…** or the *Not sure where Steam is installed?* tip. Choosing the parent folder (e.g. `C:\Program Files (x86)`) also works: GameLog takes the `Steam` folder inside.

**"Right Steam folder, but no account signed in yet".**
Open Steam, sign in once, then press **Start**.

**A game isn't detected.**
Only games installed through Steam are tracked. Check the Steam folder in Settings; all your Steam libraries (e.g. `D:\SteamLibrary`) are listed there with their game counts.

**"No data in the save file".**
The save is encrypted, compressed or in an unknown format. GameLog doesn't guess. You can [add a reader](#adding-support-for-a-game) for that game.

**Games with anti-cheat.**
GameLog only looks at process names and files. It never injects into or reads the memory of a game.

**My play time looks too high.**
Turn on *Leave out AFK time* in Settings and choose how many idle minutes count as AFK.

**Can I keep an old version as a backup?**
Rename it (e.g. `GameLog-1.4.3-backup.exe`) or keep it in another folder. A newer GameLog removes older `GameLog*.exe` copies in its own folder.

---

## Command-line options

| Option | Description |
|---|---|
| *(none)* | Normal start: tray icon, background tracking, opens the dashboard. |
| `--background` | Start without opening the window (used by *Start with Windows*). |
| `--demo` | Sample data on a separate port; Steam is not read. |
| `--port <n>` | Dashboard port (default 47821). If it is taken, the next free port is used and remembered. |
| `--data <folder>` | Use another data folder. |
| `--dump` | Print the current state as JSON and exit. |
| `--root <folder>` | Developer mode: read a fake folder tree (`Steam/`, `Documents/`, …) instead of the real PC. |

---

## Building from source

You need [Go 1.24+](https://go.dev/dl/). Only the Go standard library is used, with no other dependencies.

```bat
git clone https://github.com/tienphuc45/GameLog.git
cd GameLog
build.bat share
```

The result is `GuiBanBe\GameLog.exe`, the same **shared edition** that is published in Releases. Or build it by hand:

```bat
go test ./...
go build -trimpath -ldflags "-H windowsgui -s -w -X main.edition=share" -o GameLog.exe .
```

`build.bat` also adds a hidden build stamp (`-X main.buildMarker=GAMELOG_BUILD=<yyyymmddhhmmss>;`). With it, a later build of the same version replaces an earlier one when you start it.

Cross-compiling from Linux/macOS works too: put `GOOS=windows GOARCH=amd64` in front of the `go build` command.

**Two editions come from the same code**

| | Shared edition (`-X main.edition=share`) | Personal edition (plain `build.bat`) |
|---|---|---|
| Data | `GameLog-data` next to the exe | `%LOCALAPPDATA%\GameLog` |
| Port | 47821 | 47811 |
| First start | asks for the Steam folder, main account and, if you like, your League and Chess.com accounts | opens the dashboard; asks only when Steam is not found |
| Main account | chosen in setup | none until you choose one in Settings; `-X main.presetMain=<Steam name>` builds one in |

Both editions can run side by side on one PC. When the shared edition finds the personal one, it uses its own data, port and autostart entry. It also skips the desktop shortcut and titles its window "GameLog (shared copy)".

**Releases** are built by GitHub Actions: publish a new release (e.g. tag `v2.0`) and `.github/workflows/release.yml` runs the tests, builds the shared edition and attaches `GameLog.exe` to the release.

---

## Adding support for a game

1. Write a function `func(e *Env, sessions []Session) *Deep` in `adapters.go`.
2. Register it in the `adapters` map under the game's Steam AppID.
3. Fill `Deep.Metrics` with the keys `deaths`, `bossDeaths`, `eliteDeaths`, `normalDeaths`, `bossWins` so the statistics and play-style profile can use them.
4. **Don't make numbers up.** Leave a field empty when it can't be read.

User-facing text is written in Vietnamese in the source and translated through the catalog in `i18n.go` (Go) and `I18N` in `web/index.html` and `web/strings.js` (interface). Add English and German entries for every new string.

Pull requests are welcome.

---

## Project layout

| File | Purpose |
|---|---|
| `main.go` | Start-up, command-line flags, single instance |
| `edition.go` | Shared vs. personal edition: data folder, port, autostart entry |
| `setup.go`, `picker_windows.go` | First-run setup, Steam folder check, Windows folder picker |
| `tracker.go` | 4-second tracking loop; builds the dashboard data |
| `sessions.go` | Reads `gameprocess_log`, `connection_log`; merges sessions |
| `steam.go` | Library, accounts, achievements and stats from `appcache/stats` |
| `adapters.go` | Save-file readers per AppID |
| `heuristic.go` | Save format detection, heuristic key scan, save-folder discovery |
| `savebackup.go`, `backup.go` | Save backups per account, Restore games tab, `.zip` with manifest |
| `action.go`, `persona.go`, `profile.go` | Statistics, five-axis play style, titles and comments |
| `remote.go` | Phone access: network listeners, PIN, read-only rules, Tailscale Serve, web-app manifest |
| `widget.go` | `/api/widget`: today's play time for the iPhone Home Screen widget |
| `web.go`, `web/` | Local HTTP API and the dashboard (one page, put together from the files in `web/`) |
| `savepoint.go` | Save points while playing, pins, second copy, finished games |
| `net.go`, `art.go`, `walls.go` | The only way to the internet and its list of hosts; cover art; background pictures of the themes |
| `achlist.go` | Steam's public list of achievements: names, pictures, shares |
| `web/sharp.js`, `web/sharp.bin` | Enlarges a background that is too small for the window on the graphics card (Real-ESRGAN over WebGPU, see [THIRD_PARTY.md](THIRD_PARTY.md)); `walls.go` keeps the result |
| `web/pics` | GameLog's own 3D renders: Christmas and Tết scenes, the chess board, profile frames |
| `lol.go`, `lcu.go`, `lollive.go`, `loluiart.go` | League of Legends: Riot's API, the client on this PC, what happens right now, the client's icons |
| `upscale.go` | Enlarges League's rank borders (Anime4K's network, see [THIRD_PARTY.md](THIRD_PARTY.md)) |
| `chess.go`, `board.go`, `engine.go` | Chess.com games, chess rules, analysis with Stockfish |
| `window_windows.go`, `icon.go` | App window (Edge app mode), icons, desktop shortcut |
| `proc_windows.go`, `tray_windows.go`, `platform_windows.go`, `registry_windows.go`, `afk_windows.go` | Processes, tray, Windows APIs, registry, idle time |
| `update.go` | Replacing an older running copy |
| `i18n.go` | Translations (Vietnamese source → English, German) |
| `*_test.go` | Tests |

---

## Changelog

See [CHANGELOG.md](CHANGELOG.md).

## License

[MIT](LICENSE): free to use, modify and share. Third-party work inside GameLog: [THIRD_PARTY.md](THIRD_PARTY.md).

GameLog is not affiliated with or endorsed by Valve, Riot Games, Chess.com or the makers of the games it shows. Game names, pictures and logos belong to their respective owners; GameLog fetches pictures from their public pages when it needs them, and none of them is part of this repository or of the exe.
