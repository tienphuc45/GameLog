package main

import (
	"compress/gzip"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

//go:embed web/index.html web/*.css web/*.js web/sharp.bin web/fonts web/pics
var webFS embed.FS

// buildPage puts the style sheets and scripts into the one page: a single request, one shared script scope.
func buildPage() string {
	read := func(n string) string {
		b, err := webFS.ReadFile("web/" + n)
		if err != nil {
			panic(err) // a file missing from the build
		}
		return string(b)
	}
	join := func(names ...string) string {
		var sb strings.Builder
		for _, n := range names {
			sb.WriteString(read(n))
			sb.WriteByte('\n')
		}
		return sb.String()
	}
	page := read("index.html")
	for mark, part := range map[string]string{
		"/*@fonts*/": read("fonts.css"),
		"/*@css*/":   join("app.css", "stats.css", "themes.css"),
		"/*@js*/":    join("strings.js", "themes.js", "walls.js", "sharp.js", "icons.js", "frames.js", "motion.js", "ui.js", "ach.js", "year.js", "stats.js", "profile.js", "lol.js", "chess.js"),
	} {
		page = strings.Replace(page, mark, part, 1)
	}
	return strings.Replace(page, "<title>GameLog</title>", "<title>"+windowTitle()+"</title>", 1)
}

func writeJSON(w http.ResponseWriter, r *http.Request, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		w.Header().Set("Content-Encoding", "gzip")
		gz := gzip.NewWriter(w)
		defer gz.Close()
		_ = json.NewEncoder(gz).Encode(v)
		return
	}
	_ = json.NewEncoder(w).Encode(v)
}

func (t *Tracker) Handler(quit func()) http.Handler {
	mux := http.NewServeMux()
	page := []byte(buildPage())
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-GameLog", "app") // tells the service worker this is the journal, not the PIN page
		w.Write(page)
	})
	icoBytes, pngBytes := makeIcon(), iconPNG(256)
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/x-icon")
		w.Write(icoBytes)
	})
	mux.HandleFunc("/icon.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Write(pngBytes)
	})
	icon192, icon512 := iconPNG(192), iconPNG(512)
	mux.HandleFunc("/icon-192.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Write(icon192)
	})
	mux.HandleFunc("/icon-512.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Write(icon512)
	})
	fonts, _ := fs.Sub(webFS, "web/fonts")
	mux.Handle("/fonts/", http.StripPrefix("/fonts/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "max-age=31536000, immutable")
		if strings.HasSuffix(r.URL.Path, ".woff2") {
			w.Header().Set("Content-Type", "font/woff2")
		}
		http.FileServerFS(fonts).ServeHTTP(w, r)
	})))
	pics, _ := fs.Sub(webFS, "web/pics") // GameLog's own renders: the festive scenes and the profile frames
	mux.Handle("/pics/", http.StripPrefix("/pics/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "max-age=604800")
		http.FileServerFS(pics).ServeHTTP(w, r)
	})))
	mux.HandleFunc("/sharp.bin", func(w http.ResponseWriter, r *http.Request) { // the numbers of web/sharp.js's network
		w.Header().Set("Cache-Control", "max-age=604800")
		http.ServeFileFS(w, r, webFS, "web/sharp.bin")
	})
	mux.HandleFunc("/sw.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write([]byte(serviceWorkerJS))
	})
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("demo") == "1" || t.demo {
			writeJSON(w, r, t.Demo())
			return
		}
		st, _ := t.State()
		if isRemote(r) && st != nil {
			// the PIN is for typing in on a phone, never for showing on one
			cp := *st
			cp.Config.RemotePIN = ""
			st = &cp
		}
		writeJSON(w, r, st)
	})
	mux.HandleFunc("/api/art", t.artHandler)
	mux.HandleFunc("/api/walls", t.wallsHandler)
	mux.HandleFunc("/api/ach", t.achHandler)
	mux.HandleFunc("/api/ach/img", t.achImage)
	mux.HandleFunc("/api/lol", func(w http.ResponseWriter, r *http.Request) {
		if t.isDemo(r) {
			writeJSON(w, r, demoLol())
			return
		}
		t.lol.mu.Lock()
		t.lol.seen = time.Now()
		t.lol.mu.Unlock()
		a := t.lolAnswer()
		if r.URL.Query().Get("status") == "1" {
			writeJSON(w, r, map[string]any{"status": a.Status, "n": len(a.Matches), "client": a.Client, "phase": a.Phase, "live": a.Live})
			return
		}
		writeJSON(w, r, t.withAugs(a))
	})
	mux.HandleFunc("/api/lol/img", t.lolImage)
	mux.HandleFunc("/api/chess", func(w http.ResponseWriter, r *http.Request) {
		if t.isDemo(r) {
			writeJSON(w, r, chessAnswer{Games: []ChessGame{}, Ratings: []chessRating{}})
			return
		}
		t.chess.mu.Lock()
		t.chess.seen = time.Now()
		t.chess.mu.Unlock()
		a := t.chessAnswer()
		if r.URL.Query().Get("status") == "1" {
			done := 0
			for i := range a.Games {
				if a.Games[i].A != nil {
					done++
				}
			}
			writeJSON(w, r, map[string]any{"status": a.Status, "n": len(a.Games), "done": done})
			return
		}
		writeJSON(w, r, a)
	})
	mux.HandleFunc("/api/chess/game", t.chessGame)
	mux.HandleFunc("/api/chess/puzzles", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, r, t.chessPuzzles(300)) })
	mux.HandleFunc("/api/chess/moves", func(w http.ResponseWriter, r *http.Request) { // ?cls=brilliant&side=me|opp
		for c, n := range clsName {
			if n == r.URL.Query().Get("cls") {
				writeJSON(w, r, t.chessMoves(byte(c), r.URL.Query().Get("side") != "opp"))
				return
			}
		}
		http.Error(w, "bad request", 400)
	})
	mux.HandleFunc("/api/chess/avatar", t.chessAvatar)
	mux.HandleFunc("/api/chess/opening", t.chessOpening)
	mux.HandleFunc("/api/steam/me", t.faceHandler)
	mux.HandleFunc("/api/steam/img", t.faceImage)
	mux.HandleFunc("/api/finish-time", func(w http.ResponseWriter, r *http.Request) {
		at, from := t.finishTime(r.URL.Query().Get("app"))
		writeJSON(w, r, map[string]any{"at": at, "from": from})
	})
	mux.HandleFunc("/api/widget", t.widgetHandler) // today's play time for the iPhone Home Screen widget
	mux.HandleFunc("/api/log", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write([]byte(tailLog(filepath.Join(t.env.DataDir, "gamelog.log"), 300)))
	})
	mux.HandleFunc("/api/events", func(w http.ResponseWriter, r *http.Request) {
		fl, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "no stream", 500)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-store")
		c := t.Subscribe()
		defer t.Unsubscribe(c)
		_, v := t.State()
		fmt.Fprintf(w, "data: %d\n\n", v)
		fl.Flush()
		ping := time.NewTicker(25 * time.Second)
		defer ping.Stop()
		for {
			select {
			case <-r.Context().Done():
				return
			case m := <-c:
				if m.Kind != "" {
					fmt.Fprintf(w, "event: %s\n", m.Kind)
				}
				fmt.Fprintf(w, "data: %d\n\n", m.V)
				fl.Flush()
			case <-ping.C:
				fmt.Fprint(w, ": ping\n\n")
				fl.Flush()
			}
		}
	})
	mux.HandleFunc("/api/export", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		full := r.URL.Query().Get("full") == "1"
		if full && isRemote(r) {
			http.Error(w, T("Chỉ làm được trên PC"), http.StatusForbidden)
			return
		}
		name := "gamelog-config-"
		if full {
			name = "gamelog-full-"
		}
		w.Header().Set("Content-Disposition", `attachment; filename="`+name+time.Now().Format("20060102")+`.json"`)
		var b []byte
		var err error
		if full {
			b, err = t.ExportFull()
		} else {
			b, err = t.Export()
		}
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		_, _ = w.Write(b)
	})

	needsApp := map[string]bool{"/api/savedir": true, "/api/claim": true, "/api/backup-now": true, "/api/restore": true, "/api/open-backups": true}
	// POST endpoints answer {"ok":true,"message":...} or {"ok":false,"error":...}
	post := func(path string, fn func(r *http.Request) (string, error)) {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				http.Error(w, "POST only", 405)
				return
			}
			// only the dashboard itself may call these
			if !sameOrigin(r) {
				http.Error(w, "forbidden", 403)
				return
			}
			if (t.demo || r.URL.Query().Get("demo") == "1") && path != "/api/quit" && path != "/api/refresh" && path != "/api/config" {
				writeJSON(w, r, map[string]any{"ok": false, "error": T("Chế độ demo không lưu thay đổi")})
				return
			}
			// every endpoint that names a game takes a Steam app id: digits only (no paths)
			app := r.URL.Query().Get("app")
			if (app == "" && needsApp[path]) || strings.Trim(app, "0123456789") != "" {
				writeJSON(w, r, map[string]any{"ok": false, "error": T("app không hợp lệ")})
				return
			}
			msg, err := fn(r)
			if err != nil {
				writeJSON(w, r, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, r, map[string]any{"ok": true, "message": msg})
		})
	}
	rebuild := func() { go t.Rebuild() }
	post("/api/walls/add", t.wallAdd)
	post("/api/walls/remove", t.wallRemove)
	post("/api/walls/sharp", t.wallSharp)
	post("/api/autostart", func(r *http.Request) (string, error) {
		err := SetAutostart(r.URL.Query().Get("on") == "1")
		rebuild()
		return "", err
	})
	post("/api/refresh", func(r *http.Request) (string, error) {
		t.dbmu.Lock()
		t.detectAt = time.Time{}
		t.dbmu.Unlock()
		rebuild()
		return T("Đang đọc lại dữ liệu"), nil
	})
	post("/api/open-data", func(r *http.Request) (string, error) { openFolder(t.env.DataDir); return "", nil })
	post("/api/open-backup-root", func(r *http.Request) (string, error) {
		_ = os.MkdirAll(t.backupRoot, 0o755)
		openFolder(t.backupRoot)
		return "", nil
	})
	post("/api/open-backups", func(r *http.Request) (string, error) {
		app := r.URL.Query().Get("app")
		if strings.Trim(app, "0123456789") != "" {
			return "", errors.New(T("app không hợp lệ"))
		}
		dir := t.backupDir(app)
		if _, err := os.Stat(dir); err != nil {
			dir = t.backupRoot
		}
		openFolder(dir)
		return "", nil
	})
	post("/api/quit", func(r *http.Request) (string, error) {
		go func() { time.Sleep(300 * time.Millisecond); quit() }()
		return "", nil
	})
	post("/api/manual", func(r *http.Request) (string, error) {
		var e ManualEntry
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&e); err != nil {
			return "", err
		}
		if err := t.AddManual(e); err != nil {
			return "", err
		}
		rebuild()
		return T("Đã lưu"), nil
	})
	post("/api/manual/delete", func(r *http.Request) (string, error) {
		t.DeleteManual(r.URL.Query().Get("id"))
		rebuild()
		return T("Đã xóa"), nil
	})
	post("/api/savedir", func(r *http.Request) (string, error) {
		q := r.URL.Query()
		if err := t.SetSaveDir(q.Get("app"), q.Get("path"), q.Get("op")); err != nil {
			return "", err
		}
		rebuild()
		return T("Đã cập nhật thư mục save"), nil
	})
	post("/api/config", func(r *http.Request) (string, error) {
		var c Config
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&c); err != nil {
			return "", err
		}
		if err := t.SetConfig(c); err != nil {
			return "", err
		}
		t.Rebuild() // synchronous: the page reloads right after and must see the new language
		return T("Đã lưu cài đặt"), nil
	})
	post("/api/import", func(r *http.Request) (string, error) {
		body, err := io.ReadAll(io.LimitReader(r.Body, 64<<20))
		if err != nil {
			return "", err
		}
		var head struct {
			App  string `json:"app"`
			Kind string `json:"kind"`
		}
		if err := json.Unmarshal(body, &head); err != nil {
			return "", fmt.Errorf(T("file không đúng định dạng: %v"), err)
		}
		if head.App != "GameLog" {
			return "", errors.New(T("đây không phải file cấu hình GameLog"))
		}
		if head.Kind == "full" {
			var x fullExport
			if err := json.Unmarshal(body, &x); err != nil {
				return "", fmt.Errorf(T("file không đúng định dạng: %v"), err)
			}
			n := t.ImportFull(x)
			rebuild()
			return fmt.Sprintf(T("Đã nhập %d phiên chơi"), n), nil
		}
		var x exportFile
		if err := json.Unmarshal(body, &x); err != nil {
			return "", fmt.Errorf(T("file không đúng định dạng: %v"), err)
		}
		t.Import(x)
		rebuild()
		return fmt.Sprintf(T("Đã nhập cấu hình và %d ghi chú"), len(x.Manual)), nil
	})
	post("/api/claim", func(r *http.Request) (string, error) {
		q := r.URL.Query()
		on := q.Get("on") == "1"
		t.Claim(q.Get("app"), q.Get("api"), on)
		rebuild()
		if on {
			return T("Đã đánh dấu"), nil
		}
		return T("Đã bỏ đánh dấu"), nil
	})
	post("/api/finished", func(r *http.Request) (string, error) {
		q := r.URL.Query()
		if q.Get("app") == "" {
			return "", errors.New(T("app không hợp lệ"))
		}
		num := func(k string) int64 { v, _ := strconv.ParseInt(q.Get(k), 10, 64); return v }
		switch {
		case q.Get("again") == "1":
			t.FinishAgain(q.Get("app"), num("at"))
		case num("from") > 0:
			t.EditFinish(q.Get("app"), num("from"), num("at"))
		default:
			t.SetFinished(q.Get("app"), q.Get("on") == "1", q.Get("skip") == "1", num("at"))
		}
		t.Rebuild()
		return "", nil
	})
	post("/api/pin", func(r *http.Request) (string, error) {
		q := r.URL.Query()
		on := q.Get("on") == "1"
		if err := t.Pin(q.Get("app"), q.Get("id"), q.Get("label"), on); err != nil {
			return "", err
		}
		t.Rebuild()
		if on {
			return T("Đã ghim, bản này sẽ không bị xóa"), nil
		}
		return T("Đã bỏ ghim"), nil
	})
	post("/api/lol/account", func(r *http.Request) (string, error) {
		var x struct{ ID, Region, Key string }
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<12)).Decode(&x); err != nil {
			return "", err
		}
		if err := t.SetLol(strings.TrimSpace(x.ID), x.Region, x.Key); err != nil {
			return "", err
		}
		rebuild()
		return T("Đã lưu"), nil
	})
	post("/api/lol/sync", func(r *http.Request) (string, error) { kick(t.lol.kick); return "", nil })
	post("/api/chess/account", func(r *http.Request) (string, error) {
		if err := t.SetChess(r.URL.Query().Get("user")); err != nil {
			return "", err
		}
		rebuild()
		return T("Đã lưu"), nil
	})
	post("/api/chess/sync", func(r *http.Request) (string, error) { kick(t.chess.kick); return "", nil })
	post("/api/chess/engine", func(r *http.Request) (string, error) { return "", t.GetEngine() })
	post("/api/chess/analysis", func(r *http.Request) (string, error) {
		return "", t.SetChessAnalysis(r.URL.Query().Get("on") == "1")
	})
	post("/api/pick-mirror", func(r *http.Request) (string, error) {
		return pickFolder(T("Chọn nơi lưu bản sao thứ hai"), r.URL.Query().Get("start"))
	})
	post("/api/backup-now", func(r *http.Request) (string, error) {
		id, err := t.BackupNow(r.URL.Query().Get("app"))
		if err != nil {
			return "", err
		}
		rebuild()
		if id == "" {
			return T("Save không đổi so với bản backup gần nhất"), nil
		}
		return T("Đã tạo bản backup ") + id, nil
	})
	post("/api/restore", func(r *http.Request) (string, error) {
		q := r.URL.Query()
		to := q.Get("to") // an account id: put account-folder saves into that account's folder
		if strings.Trim(to, "0123456789") != "" {
			return "", errors.New(T("account không hợp lệ"))
		}
		msg, err := t.restoreBackupTo(q.Get("app"), q.Get("id"), to)
		if err != nil {
			return "", err
		}
		rebuild()
		return msg, nil
	})
	// first run: check a Steam folder as it is typed, open Windows' folder picker, save the answers
	mux.HandleFunc("/api/setup/check", func(w http.ResponseWriter, r *http.Request) {
		if isRemote(r) {
			http.Error(w, T("Chỉ làm được trên PC"), http.StatusForbidden)
			return
		}
		writeJSON(w, r, checkSteamDir(r.URL.Query().Get("path")))
	})
	post("/api/pick-folder", func(r *http.Request) (string, error) {
		return pickFolder(T("Chọn thư mục Steam (thư mục có file steam.exe)"), normalizeSteamPath(r.URL.Query().Get("start")))
	})
	post("/api/setup", func(r *http.Request) (string, error) {
		var a SetupAnswer
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&a); err != nil {
			return "", err
		}
		if err := t.CompleteSetup(a); err != nil {
			return "", err
		}
		return T("Xong, GameLog bắt đầu ghi lại giờ chơi"), nil
	})
	mux.HandleFunc("/manifest.webmanifest", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/manifest+json")
		_, _ = w.Write([]byte(manifestJSON))
	})
	mux.HandleFunc("/api/me", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, r, map[string]any{"remote": isRemote(r)})
	})
	post("/api/remote", func(r *http.Request) (string, error) {
		q := r.URL.Query()
		t.SetRemote(q.Get("on") == "1", q.Get("newpin") == "1")
		t.Rebuild()
		if q.Get("on") == "1" {
			return T("Đã bật xem trên điện thoại"), nil
		}
		return T("Đã tắt xem trên điện thoại"), nil
	})
	return t.guard(mux)
}

func tailLog(path string, n int) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

func (t *Tracker) isDemo(r *http.Request) bool { return t.demo || r.URL.Query().Get("demo") == "1" }

func demoLol() lolAnswer {
	return lolAnswer{Ranks: []LolRank{}, Matches: []LolMatch{}, Champs: map[string]string{}}
}
