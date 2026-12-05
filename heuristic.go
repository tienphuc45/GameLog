package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// ---------- save format detection ----------

func detectFormat(b []byte) string {
	if len(b) == 0 {
		return T("trống")
	}
	head := b
	if len(head) > 16 {
		head = head[:16]
	}
	switch {
	case bytes.HasPrefix(b, []byte("DSSS")):
		return T("RE Engine mã hóa (DSSS)")
	case bytes.HasPrefix(b, []byte("BND4")):
		return "FromSoftware BND4"
	case bytes.HasPrefix(b, []byte("GVAS")):
		return "Unreal GVAS"
	case bytes.HasPrefix(b, []byte("SGB1")):
		return "Supergiant SGB1"
	case bytes.HasPrefix(b, []byte("RMDB")):
		return "Remedy RMDB"
	case bytes.HasPrefix(b, []byte("SQLite format 3")):
		return "SQLite"
	case bytes.HasPrefix(b, []byte("PK\x03\x04")):
		return "ZIP"
	case bytes.HasPrefix(b, []byte{0x1f, 0x8b}):
		return "gzip"
	case bytes.HasPrefix(b, []byte("\x89PNG")):
		return T("ảnh PNG")
	}
	t := bytes.TrimLeft(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")), " \t\r\n")
	if len(t) > 0 && (t[0] == '{' || t[0] == '[') && json.Valid(t) {
		return "JSON"
	}
	if printableShare(b) > 0.95 {
		if len(t) > 0 && t[0] == '<' {
			return "XML"
		}
		return T("văn bản")
	}
	_ = head
	return T("nhị phân / mã hóa")
}

func printableShare(b []byte) float64 {
	if len(b) > 65536 {
		b = b[:65536]
	}
	if !utf8.Valid(b) {
		// tolerate a cut multi-byte char at the end
		for i := 0; i < 3 && len(b) > 0 && !utf8.Valid(b); i++ {
			b = b[:len(b)-1]
		}
		if !utf8.Valid(b) {
			return 0
		}
	}
	n, ok := 0, 0
	for _, r := range string(b) {
		n++
		if r == '\n' || r == '\r' || r == '\t' || r >= 0x20 {
			ok++
		}
	}
	if n == 0 {
		return 0
	}
	return float64(ok) / float64(n)
}

// ---------- heuristic scanner ----------

var heurKey = regexp.MustCompile(`(?i)(death|died|die_count|boss|quest|ending|parry|deflect|issen|completion|complete|percent|playtime|play_time|playedtime|difficulty|kill|chapter|mission|level|achiev)`)

type HeurHit struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	File  string `json:"file"`
}

type HeurResult struct {
	Formats map[string]string `json:"formats"` // file -> format
	Hits    []HeurHit         `json:"hits"`
}

func shortFile(p string) string {
	return filepath.Base(filepath.Dir(p)) + "/" + filepath.Base(p)
}

func heuristicScan(files []string) *HeurResult {
	r := &HeurResult{Formats: map[string]string{}}
	seen := map[string]bool{}
	add := func(k, v, f string) {
		v = strings.TrimSpace(v)
		if v == "" || len(r.Hits) >= 60 {
			return
		}
		id := k + "|" + f
		if seen[id] {
			return
		}
		seen[id] = true
		if len(v) > 48 {
			v = v[:48] + "…"
		}
		r.Hits = append(r.Hits, HeurHit{k, v, shortFile(f)})
	}
	n := 0
	for _, f := range files {
		if n >= 25 {
			break
		}
		fi, err := os.Stat(f)
		if err != nil {
			continue
		}
		if fi.Size() > 8<<20 { // too big to scan: identify the format from its header only
			if fh, err := os.Open(f); err == nil {
				head := make([]byte, 64)
				k, _ := fh.Read(head)
				fh.Close()
				fm := detectFormat(head[:k])
				if fm == "JSON" || fm == T("văn bản") || fm == "XML" {
					fm += T(" (lớn)")
				}
				r.Formats[shortFile(f)] = fm
			}
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		n++
		fm := detectFormat(b)
		r.Formats[shortFile(f)] = fm
		switch fm {
		case "JSON":
			var v any
			if json.Unmarshal(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")), &v) == nil {
				walkJSON(v, "", func(k string, val any) {
					if heurKey.MatchString(lastSeg(k)) {
						add(k, fmt.Sprint(val), f)
					}
				}, 0)
			}
		case "XML":
			for _, m := range regexp.MustCompile(`<([A-Za-z_][\w.\-]*)>([^<]{1,48})</`).FindAllSubmatch(b, 400) {
				if heurKey.Match(m[1]) {
					add(string(m[1]), string(m[2]), f)
				}
			}
			for _, m := range regexp.MustCompile(`([A-Za-z_][\w.\-]*)="([^"]{1,48})"`).FindAllSubmatch(b, 400) {
				if heurKey.Match(m[1]) {
					add(string(m[1]), string(m[2]), f)
				}
			}
		case T("văn bản"):
			for _, m := range regexp.MustCompile(`(?m)^\s*([A-Za-z_][\w.\-\[\]]*)\s*[=:]\s*([^\r\n]{1,48})`).FindAllSubmatch(b, 400) {
				if heurKey.Match(m[1]) {
					add(string(m[1]), string(m[2]), f)
				}
			}
		case "Unreal GVAS":
			for _, name := range gvasPropertyNames(b) {
				if heurKey.MatchString(name) {
					if v, _, ok := gvasScalar(b, name); ok {
						add(name, trimNum(v), f)
					}
				}
			}
		}
	}
	return r
}

func lastSeg(k string) string {
	if i := strings.LastIndexAny(k, "."); i >= 0 {
		return k[i+1:]
	}
	return k
}

func trimNum(v float64) string {
	if v == float64(int64(v)) {
		return fmt.Sprint(int64(v))
	}
	return fmt.Sprintf("%.3g", v)
}

func walkJSON(v any, path string, fn func(string, any), depth int) {
	if depth > 8 {
		return
	}
	switch x := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			p := k
			if path != "" {
				p = path + "." + k
			}
			switch c := x[k].(type) {
			case map[string]any, []any:
				walkJSON(c, p, fn, depth+1)
			default:
				fn(p, c)
			}
		}
	case []any:
		// summarise arrays of objects by length only, scalars by first few values
		if len(x) > 0 {
			if _, ok := x[0].(map[string]any); ok {
				fn(path+"[]", fmt.Sprintf(T("%d mục"), len(x)))
				return
			}
		}
		fn(path, fmt.Sprintf(T("%d mục"), len(x)))
	}
}

// gvasPropertyNames lists names of scalar properties in an Unreal save.
func gvasPropertyNames(b []byte) []string {
	var out []string
	seen := map[string]bool{}
	for _, typ := range []string{"IntProperty", "FloatProperty", "BoolProperty"} {
		needle := append([]byte(typ), 0)
		start := 0
		for {
			i := bytes.Index(b[start:], needle)
			if i < 0 {
				break
			}
			i += start
			start = i + 1
			// layout: [len][name\0][len][type\0]
			tl := i - 4
			if tl < 4 || int(binary.LittleEndian.Uint32(b[tl:])) != len(typ)+1 {
				continue
			}
			// walk back to the name
			end := tl - 1 // index of name's \0
			if end < 1 || b[end] != 0 {
				continue
			}
			j := end - 1
			for j >= 0 && b[j] >= 0x20 && b[j] < 0x7f && end-j < 80 {
				j--
			}
			nameStart := j + 1
			if nameStart < 4 || nameStart >= end {
				continue
			}
			if int(binary.LittleEndian.Uint32(b[nameStart-4:])) != end-nameStart+1 {
				continue
			}
			name := string(b[nameStart:end])
			if !seen[name] {
				seen[name] = true
				out = append(out, name)
			}
		}
	}
	return out
}

// ---------- save folder discovery ----------

func normName(s string) string {
	var sb strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

func nameMatches(folder string, names []string) bool {
	f := normName(folder)
	if len(f) < 5 {
		return false
	}
	for _, n := range names {
		if len(n) < 5 {
			continue
		}
		if f == n || strings.HasPrefix(f, n) || (len(f) >= 6 && strings.HasPrefix(n, f)) {
			return true
		}
	}
	return false
}

var skipDirs = map[string]bool{"microsoft": true, "google": true, "packages": true, "temp": true, "nvidia": true, "nvidia corporation": true, "steam": true, "discord": true, "mozilla": true, "programs": true}

// DetectSaveDirs looks for folders named after each installed game in the usual save roots.
func DetectSaveDirs(e *Env, apps map[string]*App) map[string][]string {
	roots := []string{e.Roaming, e.Local, e.LocalLow, e.SavedGames}
	for _, d := range e.Documents {
		roots = append(roots, d, filepath.Join(d, "My Games"))
	}
	type cand struct {
		path  string
		depth int
	}
	var cands []cand
	for _, r := range roots {
		if r == "" {
			continue
		}
		l1, _ := os.ReadDir(r)
		for _, d1 := range l1 {
			if !d1.IsDir() || skipDirs[strings.ToLower(d1.Name())] {
				continue
			}
			p1 := filepath.Join(r, d1.Name())
			cands = append(cands, cand{p1, 1})
			l2, _ := os.ReadDir(p1)
			if len(l2) > 200 {
				continue
			}
			for _, d2 := range l2 {
				if d2.IsDir() {
					cands = append(cands, cand{filepath.Join(p1, d2.Name()), 2})
				}
			}
		}
	}
	out := map[string][]string{}
	for id, a := range apps {
		names := []string{normName(a.Name), normName(a.InstallDir)}
		for _, c := range cands {
			if nameMatches(filepath.Base(c.path), names) {
				out[id] = append(out[id], c.path)
			}
		}
		sort.Strings(out[id])
	}
	return out
}

// filesIn lists save-like files under dir (depth ≤ 4, at most 60 files).
func filesIn(dir string) []string {
	var out []string
	var walk func(string, int)
	walk = func(d string, depth int) {
		if depth > 4 || len(out) >= 60 {
			return
		}
		ents, err := os.ReadDir(d)
		if err != nil {
			return
		}
		for _, en := range ents {
			p := filepath.Join(d, en.Name())
			if en.IsDir() {
				low := strings.ToLower(en.Name())
				if low == "logs" || low == "shadercache" || low == "cache" || low == "crashes" || strings.Contains(low, "pipelinecache") {
					continue
				}
				walk(p, depth+1)
				continue
			}
			low := strings.ToLower(en.Name())
			if strings.HasSuffix(low, ".log") || strings.HasSuffix(low, ".png") || strings.HasSuffix(low, ".jpg") || strings.HasSuffix(low, ".dmp") || strings.HasSuffix(low, ".upipelinecache") || strings.HasSuffix(low, ".vdf") {
				continue
			}
			if fi, err := en.Info(); err == nil && fi.Size() < 64<<20 {
				out = append(out, p)
			}
			if len(out) >= 60 {
				return
			}
		}
	}
	walk(dir, 0)
	return out
}
