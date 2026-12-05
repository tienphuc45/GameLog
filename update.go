package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// versionMarker is kept in the binary so another copy of GameLog can tell which version a file is.
const versionMarker = "GAMELOG_VERSION=" + Version + ";"

var reMarker = regexp.MustCompile(`GAMELOG_VERSION=([0-9][0-9.]*);`)

// exeVersion reads the version marker from a GameLog executable; "" for builds before 1.2.1 (all older).
func exeVersion(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	if m := reMarker.FindSubmatch(b); m != nil {
		return string(m[1])
	}
	return ""
}

// versionLess compares dotted versions numerically ("1.2.1" < "1.10").
func versionLess(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		if x != y {
			return x < y
		}
	}
	return false
}

// reGameLogExe matches the names GameLog was shipped under: GameLog.exe, GameLog-1.2.exe, GameLog-1.2.1.exe …
var reGameLogExe = regexp.MustCompile(`(?i)^gamelog(-[0-9][0-9.]*)?\.exe$`)

// runningVersion asks the GameLog already on the port for its version ("" when it does not answer).
func runningVersion(port int) string {
	c := http.Client{Timeout: 3 * time.Second}
	r, err := c.Get(fmt.Sprintf("http://127.0.0.1:%d/api/state", port))
	if err != nil {
		return ""
	}
	defer r.Body.Close()
	var st struct {
		Version string `json:"version"`
	}
	if json.NewDecoder(r.Body).Decode(&st) != nil {
		return ""
	}
	return st.Version
}

// stopOlderInstance asks the older GameLog to quit cleanly, then ends it if it is still there.
func stopOlderInstance(port int) {
	c := http.Client{Timeout: 3 * time.Second}
	if r, err := c.Post(fmt.Sprintf("http://127.0.0.1:%d/api/quit", port), "application/json", bytes.NewReader(nil)); err == nil {
		r.Body.Close()
	}
	for i := 0; i < 20; i++ { // up to 5 s for a clean exit
		time.Sleep(250 * time.Millisecond)
		if runningVersion(port) == "" {
			return
		}
	}
	killOlderGameLogs()
}
