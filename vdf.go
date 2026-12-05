package main

import (
	"encoding/binary"
	"errors"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

// KV is a parsed Valve KeyValues node (text or binary).
type KV map[string]any

func (k KV) Get(path ...string) any {
	var cur any = k
	for _, p := range path {
		m, ok := cur.(KV)
		if !ok {
			return nil
		}
		v, ok := m[p]
		if !ok {
			// case-insensitive fallback
			found := false
			for kk, vv := range m {
				if strings.EqualFold(kk, p) {
					v, found = vv, true
					break
				}
			}
			if !found {
				return nil
			}
		}
		cur = v
	}
	return cur
}

func (k KV) Map(path ...string) KV {
	if m, ok := k.Get(path...).(KV); ok {
		return m
	}
	return KV{}
}

func (k KV) Str(path ...string) string {
	switch v := k.Get(path...).(type) {
	case string:
		return v
	case int64:
		return strconv.FormatInt(v, 10)
	case uint64:
		return strconv.FormatUint(v, 10)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	return ""
}

func (k KV) Int(path ...string) int64 {
	switch v := k.Get(path...).(type) {
	case int64:
		return v
	case uint64:
		return int64(v)
	case float64:
		return int64(v)
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		return n
	}
	return 0
}

// SortedKeys returns keys ordered numerically when possible.
func (k KV) SortedKeys() []string {
	keys := make([]string, 0, len(k))
	for kk := range k {
		keys = append(keys, kk)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, ea := strconv.Atoi(keys[i])
		b, eb := strconv.Atoi(keys[j])
		if ea == nil && eb == nil {
			return a < b
		}
		return keys[i] < keys[j]
	})
	return keys
}

// ---------- text VDF ----------

func ParseTextVDFFile(path string) (KV, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseTextVDF(string(b)), nil
}

func ParseTextVDF(s string) KV {
	toks := tokenizeVDF(s)
	pos := 0
	return parseVDFBlock(toks, &pos)
}

func tokenizeVDF(s string) []string {
	var toks []string
	i := 0
	for i < len(s) {
		c := s[i]
		switch {
		case c == '"':
			j := i + 1
			var sb strings.Builder
			for j < len(s) && s[j] != '"' {
				if s[j] == '\\' && j+1 < len(s) {
					n := s[j+1]
					switch n {
					case 'n':
						sb.WriteByte('\n')
					case 't':
						sb.WriteByte('\t')
					case '\\', '"':
						sb.WriteByte(n)
					default:
						sb.WriteByte('\\')
						sb.WriteByte(n)
					}
					j += 2
					continue
				}
				sb.WriteByte(s[j])
				j++
			}
			toks = append(toks, "\x01"+sb.String())
			i = j + 1
		case c == '{' || c == '}':
			toks = append(toks, string(c))
			i++
		case c == '/' && i+1 < len(s) && s[i+1] == '/':
			for i < len(s) && s[i] != '\n' {
				i++
			}
		case c == ' ' || c == '\t' || c == '\r' || c == '\n':
			i++
		default:
			j := i
			for j < len(s) && !strings.ContainsRune(" \t\r\n{}\"", rune(s[j])) {
				j++
			}
			toks = append(toks, "\x01"+s[i:j])
			i = j
		}
	}
	return toks
}

func parseVDFBlock(toks []string, pos *int) KV {
	out := KV{}
	for *pos < len(toks) {
		t := toks[*pos]
		if t == "}" {
			*pos++
			return out
		}
		if t == "{" { // stray
			*pos++
			continue
		}
		key := strings.TrimPrefix(t, "\x01")
		*pos++
		if *pos >= len(toks) {
			break
		}
		nt := toks[*pos]
		if nt == "{" {
			*pos++
			out[key] = parseVDFBlock(toks, pos)
		} else if nt == "}" {
			out[key] = ""
		} else {
			out[key] = strings.TrimPrefix(nt, "\x01")
			*pos++
		}
	}
	return out
}

// ---------- binary KV (appcache/stats) ----------

func ParseBinaryKVFile(path string) (KV, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	pos := 0
	return parseBinKV(b, &pos)
}

func readCStr(b []byte, pos *int) (string, error) {
	start := *pos
	for *pos < len(b) && b[*pos] != 0 {
		*pos++
	}
	if *pos >= len(b) {
		return "", errors.New("unterminated string")
	}
	s := string(b[start:*pos])
	*pos++
	return s, nil
}

func parseBinKV(b []byte, pos *int) (KV, error) {
	out := KV{}
	for *pos < len(b) {
		t := b[*pos]
		*pos++
		if t == 0x08 || t == 0x0B {
			return out, nil
		}
		key, err := readCStr(b, pos)
		if err != nil {
			return out, err
		}
		need := func(n int) error {
			if *pos+n > len(b) {
				return errors.New("truncated")
			}
			return nil
		}
		switch t {
		case 0x00:
			m, err := parseBinKV(b, pos)
			out[key] = m
			if err != nil {
				return out, err
			}
		case 0x01:
			s, err := readCStr(b, pos)
			if err != nil {
				return out, err
			}
			out[key] = s
		case 0x02, 0x04, 0x06:
			if err := need(4); err != nil {
				return out, err
			}
			out[key] = int64(int32(binary.LittleEndian.Uint32(b[*pos:])))
			*pos += 4
		case 0x03:
			if err := need(4); err != nil {
				return out, err
			}
			out[key] = float64(math.Float32frombits(binary.LittleEndian.Uint32(b[*pos:])))
			*pos += 4
		case 0x07:
			if err := need(8); err != nil {
				return out, err
			}
			out[key] = binary.LittleEndian.Uint64(b[*pos:])
			*pos += 8
		case 0x0A:
			if err := need(8); err != nil {
				return out, err
			}
			out[key] = int64(binary.LittleEndian.Uint64(b[*pos:]))
			*pos += 8
		default:
			return out, errors.New("unknown kv type")
		}
	}
	return out, nil
}
