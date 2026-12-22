package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Save points: while a game runs, its saves are copied whenever they changed, at most once every few minutes.
// They are ordinary backups named mid_<time>.zip that go away after some days unless you pin them.

const midKeep = 60 // per game, on top of the ordinary backups

// savePoint runs about every 30 seconds for each running game. Must be called with dbmu held.
func (t *Tracker) savePoint(app string, ps *procSess, files []string, cur map[string]sig, now int64) {
	c := t.db.Config
	if c.MidOff || len(files) == 0 || now-ps.midAt < int64(c.midMinutes())*60 || t.isMainAccount(ps.account) {
		return
	}
	changed, newest := false, int64(0)
	for f, s := range cur {
		if old, ok := ps.midSig[f]; !ok || old != s {
			changed = true
		}
		if s.mtime > newest {
			newest = s.mtime
		}
	}
	// the game may still be writing: wait until the files have been left alone for a while
	if !changed || time.Now().UnixNano()-asNano(newest) < int64(8*time.Second) {
		return
	}
	ps.midAt, ps.midSig = now, cur
	name := app
	if a := t.apps[app]; a != nil {
		name = a.Name
	}
	mine := filesOfAccount(files, ps.account)
	acct := ps.account
	go func() {
		id, err := t.makeBackupAcct(app, name, "mid", acct, mine, nil, false, "mid_")
		if err != nil {
			log.Printf("save point %s: %v", app, err)
			return
		}
		if id != "" {
			log.Printf("save point %s %s", app, id)
			t.Rebuild()
		}
	}()
}

// asNano: file times are kept in seconds or nanoseconds depending on where they came from.
func asNano(v int64) int64 {
	if v < 1e12 {
		return v * 1e9
	}
	return v
}

func (t *Tracker) midDays() int {
	t.dbmu.Lock()
	defer t.dbmu.Unlock()
	return t.db.Config.midDays()
}

func (t *Tracker) pinsOf(app string) map[string]string {
	t.dbmu.Lock()
	defer t.dbmu.Unlock()
	return copyMap(t.db.Pins[app])
}

func copyMap[V any](m map[string]V) map[string]V {
	out := make(map[string]V, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func (t *Tracker) pinned(zip string) bool {
	_, ok := t.pinsOf(appOfDir(filepath.Base(filepath.Dir(zip))))[strings.TrimSuffix(filepath.Base(zip), ".zip")]
	return ok
}

// Pin keeps a backup for good (label may be empty); unpinning puts it back under the usual limits.
func (t *Tracker) Pin(app, id, label string, on bool) error {
	if id != filepath.Base(id) || !fileExists(filepath.Join(t.backupDir(app), id+".zip")) {
		return errors.New(T("Không tìm thấy bản backup này"))
	}
	if r := []rune(strings.TrimSpace(label)); len(r) > 60 {
		label = string(r[:60])
	}
	t.dbmu.Lock()
	defer t.dbmu.Unlock()
	if t.db.Pins == nil {
		t.db.Pins = map[string]map[string]string{}
	}
	if on {
		if t.db.Pins[app] == nil {
			t.db.Pins[app] = map[string]string{}
		}
		t.db.Pins[app][id] = strings.TrimSpace(label)
	} else {
		delete(t.db.Pins[app], id)
	}
	t.save()
	return nil
}

// SetFinished marks a game as finished (at 0: now), takes the mark away, or stops the question about it.
func (t *Tracker) SetFinished(app string, on, skip bool, at int64) {
	t.dbmu.Lock()
	defer t.dbmu.Unlock()
	if t.db.Finished == nil {
		t.db.Finished = map[string]int64{}
	}
	if t.db.FinishSkip == nil {
		t.db.FinishSkip = map[string]int64{}
	}
	now := time.Now().Unix()
	switch {
	case skip:
		t.db.FinishSkip[app] = now
	case on:
		if at <= 0 || at > now {
			at = now
		}
		if t.db.Finished[app] != 0 { // marked already: the date stays, other dates go through EditFinish
			return
		}
		t.db.Finished[app] = at
	default:
		delete(t.db.Finished, app)
		delete(t.db.Finishes, app)
		t.db.FinishSkip[app] = now // you said it is not finished: do not ask again because of an old achievement
	}
	t.save()
}

// finishesOf lists every time a game was finished, oldest first. Must be called with dbmu held.
func (t *Tracker) finishesOf(app string) []int64 {
	out := append([]int64{}, t.db.Finishes[app]...)
	if at := t.db.Finished[app]; at != 0 && !slices.Contains(out, at) {
		out = append(out, at)
	}
	slices.Sort(out)
	return out
}

func (t *Tracker) setFinishes(app string, ts []int64) {
	slices.Sort(ts)
	ts = slices.Compact(ts)
	if t.db.Finishes == nil {
		t.db.Finishes = map[string][]int64{}
	}
	if t.db.Finished == nil {
		t.db.Finished = map[string]int64{}
	}
	if len(ts) == 0 {
		delete(t.db.Finishes, app)
		delete(t.db.Finished, app)
		return
	}
	t.db.Finished[app] = ts[0]
	t.db.Finishes[app] = ts
}

// finishList is for the page. Must be called with dbmu held.
func (t *Tracker) finishList() map[string][]int64 {
	out := map[string][]int64{}
	for app := range t.db.Finished {
		out[app] = t.finishesOf(app)
	}
	return out
}

// FinishAgain adds another finish; the earlier ones stay (at 0: the time finishTime finds).
func (t *Tracker) FinishAgain(app string, at int64) {
	if now := time.Now().Unix(); at <= 0 || at > now {
		at, _ = t.finishTime(app)
	}
	t.dbmu.Lock()
	defer t.dbmu.Unlock()
	ts := t.finishesOf(app)
	for slices.Contains(ts, at) { // the save did not change since the last finish
		at++
	}
	t.setFinishes(app, append(ts, at))
	t.save()
}

// EditFinish moves one finish to another day, or removes it (to 0).
func (t *Tracker) EditFinish(app string, from, to int64) {
	t.dbmu.Lock()
	defer t.dbmu.Unlock()
	var ts []int64
	for _, x := range t.finishesOf(app) {
		if x != from {
			ts = append(ts, x)
		}
	}
	if to > 0 {
		ts = append(ts, min(to, time.Now().Unix()))
	}
	if len(ts) == 0 && t.db.FinishSkip != nil {
		t.db.FinishSkip[app] = time.Now().Unix()
	}
	t.setFinishes(app, ts)
	t.save()
}

// finishTime is the moment to offer when you say a game is finished: when its save was last written, else the
// end of its last session.
func (t *Tracker) finishTime(app string) (at int64, from string) {
	now := time.Now().Unix()
	t.dbmu.Lock()
	files := t.saveFilesFor(app)
	t.dbmu.Unlock()
	for _, sg := range sigsOf(files) {
		if s := sg.mtime / 1e9; s > at && s <= now {
			at, from = s, "save"
		}
	}
	st, _ := t.State()
	last := int64(0)
	if st != nil {
		for _, s := range st.Sessions {
			if s.App == app {
				if s.Live {
					last = now
				} else {
					last = max(last, s.End)
				}
			}
		}
	}
	// a save written long after the last session came from somewhere else (a sync, a restore, another program)
	if last > 0 && (at == 0 || at > last+6*3600) {
		return last, "play"
	}
	if at == 0 {
		return now, "now"
	}
	return at, from
}

// ---------- second copy on another drive ----------

type MirrorInfo struct {
	Dir   string `json:"dir"`
	At    int64  `json:"at"` // last time a copy succeeded or everything was found in place
	Files int    `json:"files"`
	Error string `json:"error,omitempty"`
}

func checkMirror(dir, root string) error {
	if dir == "" {
		return nil
	}
	if !filepath.IsAbs(dir) {
		return errors.New(T("Hãy nhập đường dẫn đầy đủ, ví dụ E:\\GameLog-backup"))
	}
	if rel, err := filepath.Rel(root, dir); err == nil && !strings.HasPrefix(rel, "..") {
		return errors.New(T("Thư mục này nằm trong chỗ backup chính. Hãy chọn một ổ hoặc thư mục khác."))
	}
	if !writableDir(dir) {
		return fmt.Errorf(T("Không ghi được vào %s"), dir)
	}
	return nil
}

func (t *Tracker) mirrorDir() string {
	t.dbmu.Lock()
	defer t.dbmu.Unlock()
	return t.db.Config.MirrorDir
}

func (t *Tracker) mirrorInfo() *MirrorInfo {
	t.mirrorMu.Lock()
	defer t.mirrorMu.Unlock()
	if t.mirror.Dir == "" {
		return nil
	}
	m := t.mirror
	return &m
}

func (t *Tracker) noteMirror(dir string, n int, err error) {
	t.mirrorMu.Lock()
	defer t.mirrorMu.Unlock()
	t.mirror.Dir = dir
	if err != nil {
		t.mirror.Error = err.Error()
		log.Printf("second copy: %v", err)
		return
	}
	t.mirror.Error, t.mirror.At = "", time.Now().Unix()
	if n >= 0 {
		t.mirror.Files = n
	} else {
		t.mirror.Files++
	}
}

func (t *Tracker) mirrorOne(zip string) {
	dir := t.mirrorDir()
	if dir == "" {
		return
	}
	dst := filepath.Join(dir, filepath.Base(filepath.Dir(zip)), filepath.Base(zip))
	err := os.MkdirAll(filepath.Dir(dst), 0o755)
	if err == nil {
		err = copyFile(zip, dst)
	}
	t.noteMirror(dir, -1, err)
}

// mirrorAll copies every backup the second place does not have yet. It never deletes there on its own: an
// emptied main folder must not empty the copy.
func (t *Tracker) mirrorAll() {
	dir := t.mirrorDir()
	if dir == "" {
		t.mirrorMu.Lock()
		t.mirror = MirrorInfo{}
		t.mirrorMu.Unlock()
		return
	}
	ms, _ := filepath.Glob(filepath.Join(t.backupRoot, "*", "*.zip"))
	n := 0
	for _, m := range ms {
		dst := filepath.Join(dir, filepath.Base(filepath.Dir(m)), filepath.Base(m))
		a, err := os.Stat(m)
		if err != nil {
			continue
		}
		if b, err := os.Stat(dst); err == nil && b.Size() == a.Size() {
			n++
			continue
		}
		if err = os.MkdirAll(filepath.Dir(dst), 0o755); err == nil {
			_ = os.Remove(dst) // a copy of another size was cut short
			err = copyFile(m, dst)
		}
		if err != nil {
			t.noteMirror(dir, n, err)
			return
		}
		n++
	}
	t.noteMirror(dir, n, nil)
}

// dropBackup deletes a backup that is over the limits, and its second copy with it.
func (t *Tracker) dropBackup(zip string) bool {
	if os.Remove(zip) != nil {
		return false
	}
	if dir := t.mirrorDir(); dir != "" {
		_ = os.Remove(filepath.Join(dir, filepath.Base(filepath.Dir(zip)), filepath.Base(zip)))
	}
	return true
}
