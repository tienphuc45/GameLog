# Changelog

## 2.0: covers, a page for every year, League of Legends, chess and themes
**New pages**
- **The year** (tab *2026*, then *2027* …): total, every day as a heat map, months, top games, records and a log of first plays, finished games and hour marks. The page always shows the running year and starts empty on 1 January; earlier years stay there.
- **League of Legends**: every match of one Riot ID through Riot's official API with your own key, kept on the PC. Win rate, champions, KDA, damage, casts, skillshots, grey-screen time, pings, objectives, surrenders, sides, roles, Arena places, people you play with, hard and easy opponents, rank history from now on, titles, and each match. *ARAM: Mayhem*, which Riot's API leaves out, is read from the League client while it is open. Gold, minions, objectives, roles, ranks and augments carry the client's own icons.
- **Chess**: every game of one Chess.com member from the public data API (no key). Rating charts, openings, time use, mindset, and with **Stockfish** (downloaded only when you press the button, runs at idle priority, pauses while you play) accuracy, brilliant moves, blunders, an analysis board and exercises from your own mistakes. *Tricky* moves are counted too. Click an opening to watch it on a board, with its variations and what you usually play.
- Move quality can be shown for each time control, and a click on a number lists every game with such a move; the game opens at that move. Openings open at their basic position. Charts glide from one range or mode to the next.
- **Live.** While the League tab is open GameLog looks for matches every 20 seconds and for the rank every minute, and every 20 seconds for ten minutes after a match. While the League client is open it also reads the client itself (only reads): rank, level and a finished match show up seconds after the client has them, the card says what the client is doing, and a running match is shown with both teams, score, gold and items from Riot's *Live Client Data API*. Chess looks every minute; both every ten minutes when nobody looks.
- Point at someone in *Often plays with you* to see the champions they played. With one champion chosen its picture stays 16 to 9, its figures stand beside it, and the list keeps the other champions.
- **Player profile**: Steam picture, frame, level and background of the main account (the shared edition: the account signed in), covers of the most played games that open wide with more figures when you point at them, an icon for every genre.

**Covers**
- Steam's cover art in the calendar, the day view, game pages and the restore tab, in double size from Steam's image server.
- Day view: three styles to switch between (slanted, big cards, timeline). Column chart of hours by day, week or month under the calendar.
- *Game* has two pages, the shelf and the list. The shelf shows *Now playing* (last 14 days, figures on the cover, more on hover, with a *Finished* button) and *Finished*, open to any game you ever played. The date is that of the last save; playing on does not change it, and further finishes are kept beside the first. A game's page starts with two boxes that fold: **achievements** and the play log.
- **Achievements of every game**, also of those no longer installed, with Steam's pictures and the share of players who have each one. Steam's own files on this PC come first; what they lack comes from Steam's public list, asked per game and kept a month. Filter by yours, open or kind.
- Names of bosses, endings and story steps you have not reached stay covered until the game is finished (Settings).

**Themes**
- Dark (navy and ice blue), light (white and gold), follow Windows, Christmas, Tết, *Red Dead Redemption 2*, *FINAL FANTASY VII REBIRTH*, *Assassin's Creed Odyssey*, *Clair Obscur: Expedition 33*, *Stellar Blade*, or any game of yours: backdrop, colours, lettering and icons after the game's own menus (the first, painted icon set can still be chosen). Game pictures come from Steam and are not part of GameLog.
- Dark and light show the game you played last as the background, with its logo.
- **Several background pictures per theme** (five to twenty, official art and a few moving ones), a new one every ten minutes or with the button beside *Theme*. In the Theme window: show one, take one out, choose the point that always stays in view, add your own pictures and videos, or keep one picture for good. The character stays in view: GameLog knows where the face is in each picture and places it in the open part of the page's head, or beside the content on a wide screen; close-ups step back until the whole face fits, small figures come closer, and a picture that does not reach the window's edge melts into its own colours there. Videos and slow movement stop while another window is in front.
- Backgrounds come in up to 3840 by 2160 where the makers publish them, among them the wide library banners (3840 by 1240). A picture that is too small for the window is **enlarged once by your graphics card** (Real-ESRGAN over WebGPU) and kept on the PC; the original stays, and the picture only joins the round when it is sharp. *Stellar Blade*'s two moving pictures are Full HD and off at first; take them in in the Theme window. A picture with white or black stripes at its sides, or one that is mostly black, is left out by itself.
- Christmas and Tết are rendered 3D scenes now, no drawings.
- Every game theme has its own lettering; all of it has every Vietnamese letter.
- **Profile frames** for the player profile, League and chess, chosen with *Change frame* on the card: crystal, armour, wings, scrollwork (3D renders in the colours of each theme), fine lines, neon, machine display, or none. League can also wear its own rank border: Riot's picture, enlarged and sharpened on your PC with a small neural network (Anime4K). The wings around the summoner icon and the rank emblem are the game's own too, fetched like the champion pictures; click the icon to change the wings for the border of your summoner level. The champion stands on the right side of the card with the head in view, for every champion.
- **Movement**: tabs slide in, bars grow, rows and panels move to their new place when you filter or sort, figures count, charts glide. All of it is off when Windows is set to show no animations.

**Backups**
- **Save points while you play**, whenever the save changed (at most every 10 minutes, kept 7 days), a backup after the PC went off in the middle of a session, and an optional **second copy** on another drive.
- Restore tab: click a game to see its save points on a timeline together with what happened in the session. Pin and name the ones to keep.

**Setup**
- The first-run screen of the shared edition has an optional step for your own League and Chess.com accounts. Name, Riot ID or a profile link (op.gg, u.gg, chess.com/member/…) all work, there and in the two tabs.
- The personal build opens straight to the dashboard when Steam is found by itself.
- Builds carry a hidden stamp, so a corrected build of the same version replaces the one before it. The window that was open closes and comes back with the new page.

**Phone**
- Opened over HTTPS (Tailscale Serve) and added to the Home Screen, the journal can be read while the PC is off.
- New widget script `docs/GameLog-Widget.js` for [Scriptable](https://scriptable.app): covers, week chart, Lock Screen sizes, follows the PC's theme. Three versions each for the small and the extra large size (4×6, iOS 27): figures and picture, rings, charts. `/api/widget` gained month, year, streak, top games, League and chess.

**Corrections**
- Programs you added to Steam yourself get their name from Steam's shortcut list instead of a long number, and the helper Steam starts with EA games is no longer counted as a game.
- The longest session of a year ignores sessions cut at 10 hours (a game left open), like the player profile. No more "2h60".
- Restore tab: sizes are the space the backups take on the drive.

**Internet**
- New setting *Internet*. The personal build uses it for the above; the **shared edition keeps it off until you allow it**. The font files are now part of the program: earlier versions loaded them from Google.

## 1.6.0: iPhone Home Screen widget
- New `GET /api/widget`: today's total, each session (game, colour, start–end, live / AFK) and the last 7 days, cut at midnight like the calendar's day view.
- Phone access through **Tailscale Serve** (`https://<pc>.<tailnet>.ts.net`): such requests count as a phone on the tailnet, so the PIN rules apply; before, they were refused. Tailscale Funnel is refused.
- Over the tailnet the widget summary needs no PIN (a widget can't log in); on home Wi-Fi it does.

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
