package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// versionMarker is kept in the binary so another copy of GameLog can tell which version a file is.
const versionMarker = "GAMELOG_VERSION=" + Version + ";"

var reMarker = regexp.MustCompile(`GAMELOG_VERSION=([0-9][0-9.]*);`)

// buildMarker tells two builds of the same version apart, so a corrected 2.0 replaces an earlier 2.0. Set when
// building: -X "main.buildMarker=GAMELOG_BUILD=20261221093000;" (UTC). Never shown in the app.
var buildMarker = "GAMELOG_BUILD=0;"

var reBuild = regexp.MustCompile(`GAMELOG_BUILD=([0-9]{1,18});`)

func buildOf(b []byte) (n int64) {
	for _, m := range reBuild.FindAllSubmatch(b, -1) { // the default can stay in the file next to the real one
		if v, err := strconv.ParseInt(string(m[1]), 10, 64); err == nil && v > n {
			n = v
		}
	}
	return n
}

func build() int64 { return buildOf([]byte(buildMarker)) }

// release is one build of GameLog.
type release struct {
	Version string
	Build   int64
}

func thisRelease() release { return release{Version, build()} }

// older tells whether a should give way to b: a lower version, or an earlier build of the same version.
func (a release) older(b release) bool {
	if versionLess(a.Version, b.Version) {
		return true
	}
	return !versionLess(b.Version, a.Version) && a.Build < b.Build
}

// exeRelease reads version and build from a GameLog executable; no version for builds before 1.2.1 (all older).
func exeRelease(path string) release {
	b, err := os.ReadFile(path)
	if err != nil {
		return release{}
	}
	if m := reMarker.FindSubmatch(b); m != nil {
		return release{string(m[1]), buildOf(b)}
	}
	return release{}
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
	r, _ := runningInfo(port)
	return r.Version
}

// runningInfo is the release and data folder of the GameLog on the port ("" when it does not answer).
func runningInfo(port int) (rel release, dataDir string) {
	c := http.Client{Timeout: 3 * time.Second}
	r, err := c.Get(fmt.Sprintf("http://127.0.0.1:%d/api/state", port))
	if err != nil {
		return release{}, ""
	}
	defer r.Body.Close()
	var st struct {
		Version string `json:"version"`
		Build   int64  `json:"build"`
		DataDir string `json:"dataDir"`
	}
	if json.NewDecoder(r.Body).Decode(&st) != nil {
		return release{}, ""
	}
	return release{st.Version, st.Build}, st.DataDir
}

// sameDataDir: an older GameLog on our port is only replaced when it keeps its data where we do
// (the personal and the shared build are two apps, even on one PC).
func sameDataDir(a, b string) bool {
	return a != "" && strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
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
