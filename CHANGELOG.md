# Changelog

## 1.5.1 (first public release)
- **English is now the default language.** Tiếng Việt and Deutsch are still in the language menu (top right, and on the setup screen); your choice is saved.
- Window title of the shared copy next to a personal install is now "GameLog (shared copy)"; the web-app description is in English.
- English README, changelog and build script; GitHub Actions builds the shared edition for every release.

## 1.5.0: shared edition and first-run setup
- New `share` build: anyone can use it with their own Steam account. All data lives in `GameLog-data` next to the exe; no account is built in.
- Every new data folder opens with a setup screen (Steam folder, main account, start with Windows). Data from an earlier version skips this step.
- Settings → Steam folder: **Choose…** button and the same folder check as the setup screen (blocks picking a `SteamLibrary` by mistake).
- Fixed: on a new PC with no sessions yet the page said "Could not read data" (an empty list was sent as null).
- When the port is taken by an older GameLog, it is only replaced if it uses the same data folder; only older GameLog processes in the same exe folder are ended.
- Restore games: with no main account set, the page says that every game is backed up.

## 1.4.3: tidier interface, tab icons
- Header no longer shows "Latest backup"; the footer only shows the version.
- Calendar: no "recorded live" label and no account filter (game filter stays). Sessions show "start–end" in the same font size.
- Player profile: hover (or tap on a phone) a genre to see each game and its hours. *Each game* shows the first 8 games with a "show all" button, a filter by play style (Currently hooked, Die-hard fan, Relaxed player …) and the same sorting as *By game*.
- Icons for the four tabs and the profile sections.
- Restore games: no list of save names after "Latest". On a phone, Restore and Open folder are hidden.
- Settings: removed the "data support per game" table.

## 1.4.2: taskbar pin, own icon, phone
- Pinning to the taskbar no longer gets stuck on an old version. The program is always called `GameLog.exe`: a newer version renames the running older one to `GameLog.old-….exe` (deleted once it stops) and takes the name.
- Own taskbar icon: web-app manifest (192 and 512 px icons) and a no-cache service worker, so Edge and Chrome can install GameLog as an app.
- Phone: language switch and real/sample data switch are back. Language on a phone is saved per device.
- Header figures sit closer together with faint dividers; long game names wrap instead of being cut off.

## 1.4.1: cleaner interface
- By game: only blocks with data from a save file or Steam are shown. Save slot, backup, manual entry and notes are hidden (old manual data is kept in the file). *Deep stats* only shows numbers sourced from a save file or achievements.
- Steam stats come from the file of the account that last played the game; no numbers from another account.
- Issen only counts for *Onimusha: Way of the Sword*.
- Calendar: the day header shows the total play time, large. Session count, account, save and notes removed.
- Profile: hover or tap an hour bar to see the time slot and hours.
- Settings moved to a gear button at the top right; press it again to go back.
- Three header figures: hours this month (with average per day played), most recently played game (with its hours), hours this year (with number of games played this year).

## 1.4.0: view on iPhone via Tailscale or home Wi-Fi
- Settings → *Phone access*: a phone on the same Wi-Fi or on Tailscale can open GameLog in Safari. Turning it off blocks remote connections immediately.
- Sign-in with a 6-digit PIN shown in Settings. 5 wrong PINs from one address lock it out for 5 minutes. *Change PIN* signs out every phone.
- The phone can view the calendar, games, profile and achievements; add notes, mark achievements, back up and refresh. It cannot restore saves, change settings, quit the app or download the full export. The PIN and sessions are never sent to a phone or written into exports.
- iPhone: Safari → Share → Add to Home Screen; icon and name are provided.
- GameLog only listens on the PC's own IPv4 addresses (Wi-Fi/LAN and Tailscale), and only while the feature is on.

## 1.3.1
- GameLog opens in its own app window (Edge app mode, built into Windows 10/11): no address bar, no tabs, its own taskbar icon. Clicking the shortcut again brings that window to the front. Without Edge/Chrome the default browser is used.
- Desktop shortcut created once by the app (multi-size icon 16–256 px). Delete it and it is not recreated.
- Closing the window keeps GameLog running in the tray; quit from the tray menu.

## 1.3.0: Steam-Cloud-style save backups and the Restore games tab
- Closing a game played on an account other than the main one zips its saves into `SaveBackups\<Game> (<appid>)\`. Only that account's saves (and shared saves) are taken.
- Games with saves but no backup yet get a first backup automatically.
- *Restore games* tab: every game with backups, uninstalled ones included. Restore the latest or any backup; restore into the signed-in account's folder if it differs from the backup's account.
- Older backups are moved to the new folder automatically; moving `GameLog.exe` doesn't separate it from its backups.

## 1.2.6
- An inverted AFK gap (changing AFK minutes while AFK, Windows clock going back) no longer doubles play time.
- `--demo`: the tray menu only has *Open dashboard* and *Quit*.
- Starting a newer version removes older `GameLog.exe` / `GameLog-<version>.exe` in the same folder. Keep a backup copy elsewhere or rename it.

## 1.2.5
- The clock stops and shows AFK as soon as you go AFK; an AFK gap never starts before the game was opened.
- Removing or changing extra Documents folders, or clearing the Steam folder, takes effect immediately.
- Importing settings keeps the AFK switch; opening the app twice quickly no longer hangs.
- `--demo` also has a tray icon to quit.

## 1.2.4
- Settings → Folders lists every Steam library (e.g. `D:\SteamLibrary`) with its installed game count.

## 1.2.3
- Automatic backups show up right away and are saved immediately.
- While AFK the game still shows as playing (marked AFK); the header timer pauses.
- "Your" Steam stats only count for the account that is playing or just played.
- Imports keep language, AFK, backup limits, names of uninstalled games and save folders.
- If the port is taken, GameLog uses the next free one and remembers it.

## 1.2.1 (bug fixes)
- Export can no longer crash the app during a background scan; AFK no longer triggers mid-session backups.
- No disk writes while no game is running; sleep only subtracted while playing.
- Several offline accounts: achievements and stats compared per account.
- No phantom "playing" states from old Steam logs.
- Backups: one worker, saves read once, no incomplete zips when a file is locked.
- Registry and Documents / Saved Games read via the Win32 API (OneDrive-aware).
- Quitting or shutting down while playing saves the session normally. Single instance via a named mutex; tray icon returns after Explorer restarts.

## 1.2
- Only your own achievements are shown; someone else's count once you do them again.
- Interface in Vietnamese, English and German.
- Sorting in *By game*, search in *Player profile*, session timer in the header.
- Sleep subtracted; optional AFK subtraction (keyboard, mouse, Xbox controller).
- Backups skipped when unchanged, limits per game and in total, `pre_restore` backup, restore blocked while the game runs.
- Single instance, rotating log, log viewer, export/import of all data.
