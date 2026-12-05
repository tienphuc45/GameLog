# Changelog

## 1.3.0 — first public release
- **English is now the default language.** Vietnamese and German are still available from the language menu (top right) or Settings; your choice is saved.
- English README, build script and GitHub Actions workflow that builds `GameLog.exe` for every release.

## 1.2.3
- Automatic backups appear on the page right away (top bar and backup table) and are saved immediately.
- While AFK, the game still shows as "playing" in the game list and the day panel (marked AFK); the top timer pauses and only counts real play time.
- "Your" Steam stats are only added to the account that is playing or just played.
- Importing settings keeps language, AFK and backup limits; importing all data keeps names of uninstalled games and save folders.
- If port 47811 is taken by another program, GameLog uses the next free port and remembers it.
- Shutting down Windows while GameLog runs stops the tracking loop cleanly. All per-game APIs require an app id.
- `--demo` hides the button to switch to real data.

## 1.2.1 (bug fixes)
- Exporting data can no longer crash the app during a background scan.
- AFK no longer removes a game from "Playing" or triggers a backup mid-session.
- No disk writes while no game is running; sleep is only subtracted while playing; re-importing a backup file no longer doubles subtracted gaps.
- Switching between several offline accounts: achievements and Steam stats are compared per account, never credited to the wrong one.
- Old Steam logs (`.previous`) no longer cause phantom "playing" states; a game only counts as running when its process or Steam's Running flag confirms it.
- Backups: one worker, save files read once, no incomplete zip when a file is locked, app id checked in every API.
- Registry and Documents / Saved Games folders read via the Win32 API (OneDrive-aware) instead of `reg.exe`.
- Quitting the app or shutting down Windows while playing saves the session normally instead of marking it "stopped abruptly".
- Single instance via a named mutex; tray icon comes back when Explorer restarts; no mix-ups when Windows reuses a PID.
- Fixed a few missing translations, the risk score when only boss parries were entered, and how events are assigned to sessions within a day.

## 1.2
- Achievements: only your own are shown. Achievements someone else unlocked count as yours once you do them again (Steam counters, in-session snapshot, or the "I did this" button).
- Interface in Vietnamese, English and German.
- By game: sort by play time, last played, name A–Z / Z–A, number of sessions, hours this month, achievement %, genre.
- Player profile: search by game name, genre or play style.
- Top bar: running session timer, save slot, latest backup, sample/real data switch.
- PC sleep time is subtracted; optional AFK subtraction (keyboard, mouse, Xbox controller).
- Backups: skipped if the save is unchanged (SHA-256), limits per game and in total, `pre_restore` backup before restoring, restore blocked while the game runs.
- Single running instance, rotating log 5 MB × 3, log viewer in the app, export/import of all data, `schema_version`.
