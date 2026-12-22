package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type BackupFile struct {
	Path  string `json:"path"`
	Entry string `json:"entry"`
	Size  int64  `json:"size"`
	Mtime int64  `json:"mtime"`
}

type BackupInfo struct {
	ID      string       `json:"id"` // file name without .zip
	App     string       `json:"app"`
	Game    string       `json:"game"`
	Created int64        `json:"created"`
	Reason  string       `json:"reason"`
	Slots   []string     `json:"slots,omitempty"`
	Account string       `json:"account,omitempty"` // Steam account (id) that played before this backup
	Files   []BackupFile `json:"files"`
	Bytes   int64        `json:"bytes"`
	disk    int64        // size of the zip
}

// readRetry reads a save file, retrying while the game still holds it open.
func readRetry(path string) ([]byte, error) {
	var err error
	for i := 0; i < 3; i++ {
		var b []byte
		if b, err = os.ReadFile(path); err == nil {
			return b, nil
		}
		time.Sleep(time.Second)
	}
	return nil, err
}

// savedFile is one save file read fully into memory, so it is hashed and zipped from the same bytes.
type savedFile struct {
	path  string
	data  []byte
	mtime int64
}

// readSaves reads every existing save file once. A file that exists but cannot be read (the game still
// holds it) fails the whole backup, so a partial zip never replaces a good one.
func readSaves(files []string) ([]savedFile, error) {
	var out []savedFile
	for _, f := range files {
		fi, err := os.Stat(f)
		if err != nil {
			continue // deleted since the list was made
		}
		b, err := readRetry(f)
		if err != nil {
			return nil, fmt.Errorf(T("không đọc được %s: %v"), filepath.Base(f), err)
		}
		out = append(out, savedFile{f, b, fi.ModTime().Unix()})
	}
	return out, nil
}

// hashSaves is the SHA-256 of the files' paths and contents, used to skip identical backups.
func hashSaves(fs []savedFile) string {
	h := sha256.New()
	for _, f := range fs {
		fmt.Fprintf(h, "%s|%d|", strings.ToLower(f.path), len(f.data))
		h.Write(f.data)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// makeBackup zips the given save files with a manifest. Returns "" when the content equals the last backup.
func (t *Tracker) makeBackup(app, game, reason string, files []string, slots []string, force bool, prefix string) (string, error) {
	return t.makeBackupAcct(app, game, reason, "", files, slots, force, prefix)
}

func (t *Tracker) makeBackupAcct(app, game, reason, acct string, files []string, slots []string, force bool, prefix string) (string, error) {
	if len(files) == 0 {
		return "", nil
	}
	saves, err := readSaves(files)
	if err != nil {
		return "", err
	}
	if len(saves) == 0 {
		return "", errors.New(T("không còn file save nào để backup"))
	}
	key := hashSaves(saves)
	t.dbmu.Lock()
	// a session's last save point holds the same files, but it is deleted after some days: the backup at the end is not
	same := t.db.BackupMark[app] == key && !(t.db.MidMark[app] && prefix != "mid_")
	keep, maxBytes := t.db.Config.backupKeep(), t.db.Config.backupMaxBytes()
	t.dbmu.Unlock()
	if same && !force {
		return "", nil
	}
	dir := t.backupDir(app)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	id := prefix + time.Now().Format("20060102_150405")
	zpath := filepath.Join(dir, id+".zip")
	for i := 1; ; i++ { // two backups in the same second
		if _, err := os.Stat(zpath); os.IsNotExist(err) {
			break
		}
		id = fmt.Sprintf("%s%s_%d", prefix, time.Now().Format("20060102_150405"), i)
		zpath = filepath.Join(dir, id+".zip")
	}
	tmp := zpath + ".tmp"
	zf, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	fail := func(err error) (string, error) {
		zf.Close()
		os.Remove(tmp)
		return "", err
	}
	zw := zip.NewWriter(zf)
	info := BackupInfo{ID: id, App: app, Game: game, Created: time.Now().Unix(), Reason: reason, Slots: slots, Account: acct}
	for i, f := range saves {
		entry := fmt.Sprintf("files/%02d_%s", i, filepath.Base(f.path))
		w, err := zw.Create(entry)
		if err != nil {
			return fail(err)
		}
		if _, err := w.Write(f.data); err != nil {
			return fail(err)
		}
		info.Files = append(info.Files, BackupFile{Path: f.path, Entry: entry, Size: int64(len(f.data)), Mtime: f.mtime})
		info.Bytes += int64(len(f.data))
	}
	mw, err := zw.Create("manifest.json")
	if err != nil {
		return fail(err)
	}
	if err := json.NewEncoder(mw).Encode(info); err != nil {
		return fail(err)
	}
	if err := zw.Close(); err != nil {
		return fail(err)
	}
	if err := zf.Close(); err != nil {
		os.Remove(tmp)
		return "", err
	}
	if err := os.Rename(tmp, zpath); err != nil {
		os.Remove(tmp)
		return "", err
	}
	t.dbmu.Lock()
	t.db.BackupMark[app] = key
	if t.db.MidMark == nil {
		t.db.MidMark = map[string]bool{}
	}
	t.db.MidMark[app] = prefix == "mid_"
	t.dbmu.Unlock()
	t.mirrorOne(zpath)
	t.pruneBackups(app, keep)
	t.pruneTotal(maxBytes)
	return id, nil
}

func zipTime(p string) time.Time {
	if fi, err := os.Stat(p); err == nil {
		return fi.ModTime()
	}
	return time.Time{}
}

// pruneBackups keeps the newest `keep` automatic backups of a game (safety copies made before a restore are kept apart, newest 5).
func (t *Tracker) pruneBackups(app string, keep int) {
	ms, _ := filepath.Glob(filepath.Join(t.backupDir(app), "*.zip"))
	var auto, pre []string
	pins, days := t.pinsOf(app), t.midDays()
	var mid []string
	for _, m := range ms {
		if _, ok := pins[strings.TrimSuffix(filepath.Base(m), ".zip")]; ok {
			continue
		}
		if strings.HasPrefix(filepath.Base(m), "mid_") {
			if time.Since(zipTime(m)) > time.Duration(days)*24*time.Hour {
				t.dropBackup(m)
			} else {
				mid = append(mid, m)
			}
		} else if strings.HasPrefix(filepath.Base(m), "pre_restore_") {
			pre = append(pre, m)
		} else {
			auto = append(auto, m)
		}
	}
	for _, list := range []struct {
		files []string
		keep  int
	}{{auto, keep}, {pre, 5}, {mid, midKeep}} {
		fs := list.files
		sort.Slice(fs, func(i, j int) bool { return zipTime(fs[i]).Before(zipTime(fs[j])) })
		for len(fs) > list.keep {
			t.dropBackup(fs[0])
			fs = fs[1:]
		}
	}
}

// pruneTotal deletes the oldest backups across all games until the total fits, always keeping each game's newest one.
func (t *Tracker) pruneTotal(max int64) {
	ms, _ := filepath.Glob(filepath.Join(t.backupRoot, "*", "*.zip"))
	type z struct {
		p    string
		size int64
		at   time.Time
	}
	var all []z
	var total int64
	newest := map[string]time.Time{}
	for _, m := range ms {
		fi, err := os.Stat(m)
		if err != nil {
			continue
		}
		all = append(all, z{m, fi.Size(), fi.ModTime()})
		total += fi.Size()
		app := filepath.Base(filepath.Dir(m))
		if fi.ModTime().After(newest[app]) {
			newest[app] = fi.ModTime()
		}
	}
	isMid := func(p string) bool { return strings.HasPrefix(filepath.Base(p), "mid_") }
	sort.Slice(all, func(i, j int) bool { // save points go first, then the oldest
		if a, b := isMid(all[i].p), isMid(all[j].p); a != b {
			return a
		}
		return all[i].at.Before(all[j].at)
	})
	for _, x := range all {
		if total <= max {
			break
		}
		if newest[filepath.Base(filepath.Dir(x.p))].Equal(x.at) {
			continue
		}
		if t.pinned(x.p) {
			continue
		}
		if t.dropBackup(x.p) {
			total -= x.size
		}
	}
}

func backupTotal(root string) (int64, int) {
	ms, _ := filepath.Glob(filepath.Join(root, "*", "*.zip"))
	var total int64
	for _, m := range ms {
		if fi, err := os.Stat(m); err == nil {
			total += fi.Size()
		}
	}
	return total, len(ms)
}

func readManifest(zpath string) (*BackupInfo, error) {
	zr, err := zip.OpenReader(zpath)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name == "manifest.json" {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()
			var bi BackupInfo
			if err := json.NewDecoder(rc).Decode(&bi); err != nil {
				return nil, err
			}
			return &bi, nil
		}
	}
	return nil, errors.New(T("thiếu manifest"))
}

func (t *Tracker) listBackups(app string) []BackupInfo {
	ms, _ := filepath.Glob(filepath.Join(t.backupDir(app), "*.zip"))
	sort.Slice(ms, func(i, j int) bool { return zipTime(ms[i]).After(zipTime(ms[j])) })
	var out []BackupInfo
	for _, m := range ms {
		t.manMu.Lock()
		bi, ok := t.manCache[m]
		t.manMu.Unlock()
		if !ok {
			b, err := readManifest(m)
			if err != nil {
				continue
			}
			bi = *b
			if fi, err := os.Stat(m); err == nil {
				bi.disk = fi.Size()
			}
			t.manMu.Lock()
			t.manCache[m] = bi
			t.manMu.Unlock()
		}
		bi.Reason = reasonText(bi.Reason)
		out = append(out, bi)
	}
	return out
}

// restoreBackup puts the files of one backup back where they came from.
// The current files are backed up first so a restore can itself be undone.
func (t *Tracker) restoreBackup(app, id string) (string, error) {
	return t.restoreBackupTo(app, id, "")
}

// restoreBackupTo restores a backup; with toAcct set, saves kept in an account folder (userdata\<id>,
// a SteamID64 folder) go into that account's folder instead, for a game reinstalled on another account.
func (t *Tracker) restoreBackupTo(app, id, toAcct string) (string, error) {
	if id == "" || strings.Trim(id, "0123456789_abcdefghijklmnopqrstuvwxyz") != "" {
		return "", errors.New(T("mã backup không hợp lệ"))
	}
	t.dbmu.Lock()
	running := t.procOpen[app] != nil
	t.dbmu.Unlock()
	if running {
		return "", errors.New(T("game đang chạy, hãy tắt game trước khi khôi phục"))
	}
	st, _ := t.State()
	if st != nil {
		for _, l := range st.Live {
			if l.App == app {
				return "", errors.New(T("game đang chạy, hãy tắt game trước khi khôi phục"))
			}
		}
	}
	zpath := filepath.Join(t.backupDir(app), id+".zip")
	bi, err := readManifest(zpath)
	if err != nil {
		return "", err
	}
	from := bi.Account
	if from == "" {
		for _, f := range bi.Files {
			if a := pathAccount(f.Path); a != "" {
				from = a
				break
			}
		}
	}
	target := func(p string) string {
		if toAcct == "" {
			return p
		}
		return remapPath(p, from, toAcct)
	}
	var cur []string
	for _, f := range bi.Files {
		if _, err := os.Stat(target(f.Path)); err == nil {
			cur = append(cur, target(f.Path))
		}
	}
	if _, err := t.makeBackupAcct(app, bi.Game, "pre:"+id, toAcct, cur, nil, true, "pre_restore_"); err != nil {
		return "", fmt.Errorf(T("không backup được bản hiện tại: %w"), err)
	}
	zr, err := zip.OpenReader(zpath)
	if err != nil {
		return "", err
	}
	defer zr.Close()
	byEntry := map[string]*zip.File{}
	for _, f := range zr.File {
		byEntry[f.Name] = f
	}
	n := 0
	for _, bf := range bi.Files {
		zf := byEntry[bf.Entry]
		if zf == nil {
			continue
		}
		dst := target(bf.Path)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return "", err
		}
		rc, err := zf.Open()
		if err != nil {
			return "", err
		}
		tmp := dst + ".gamelog-restore"
		out, err := os.Create(tmp)
		if err != nil {
			rc.Close()
			return "", err
		}
		_, cerr := io.Copy(out, rc)
		rc.Close()
		out.Close()
		if cerr != nil {
			os.Remove(tmp)
			return "", cerr
		}
		if err := os.Rename(tmp, dst); err != nil {
			os.Remove(tmp)
			return "", err
		}
		n++
	}
	return fmt.Sprintf(T("Đã khôi phục %d file từ bản %s."), n, id), nil
}

// reasonText shows why a backup exists, in the current language (older backups stored Vietnamese text).
func reasonText(r string) string {
	const pre = "Tự lưu trước khi khôi phục bản "
	switch {
	case r == "auto" || r == "Tự động khi đóng game":
		return T("Tự động khi đóng game")
	case r == "mid":
		return T("Tự lưu giữa phiên")
	case r == "abrupt":
		return T("Sau khi máy tắt đột ngột")
	case r == "manual" || r == "Bạn bấm backup":
		return T("Bạn bấm backup")
	case r == "initial":
		return T("Bản đầu tiên (save có sẵn)")
	case strings.HasPrefix(r, "pre:"):
		return T(pre) + r[4:]
	case strings.HasPrefix(r, pre):
		return T(pre) + strings.TrimPrefix(r, pre)
	}
	return r
}
