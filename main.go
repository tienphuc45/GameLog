package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"hash/fnv"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

func main() {
	root := flag.String("root", "", "dev: folder holding Steam/, SteamLibrary/, Roaming/, Local/, Saved Games/, Documents/")
	data := flag.String("data", "", "data folder (default %LOCALAPPDATA%\\GameLog)")
	port := flag.Int("port", 47811, "local port for the dashboard")
	background := flag.Bool("background", false, "start without opening the browser")
	dump := flag.Bool("dump", false, "print the state as JSON and exit")
	demo := flag.Bool("demo", false, "show made-up sample data instead of reading Steam")
	flag.Parse()

	var env *Env
	if *root != "" {
		d := *data
		if d == "" {
			d = filepath.Join(*root, "_gamelog")
		}
		env = DevEnv(*root, d)
	} else {
		env = DefaultEnv()
		if *data != "" {
			env.DataDir = *data
		}
	}
	if *demo {
		env.DataDir = filepath.Join(env.DataDir, "demo")
		if *port == 47811 {
			*port = 47812
		}
	}
	_ = os.MkdirAll(env.DataDir, 0o755)

	if *dump {
		t := NewTracker(env)
		t.refreshAppDirs()
		t.Rebuild()
		st, _ := t.State()
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", " ")
		_ = enc.Encode(st)
		return
	}

	h := fnv.New32a()
	h.Write([]byte(strings.ToLower(env.DataDir)))
	mutexName := fmt.Sprintf("%08x", h.Sum32())
	portFile := filepath.Join(env.DataDir, "port.txt")
	urlOf := func(p int) string { return fmt.Sprintf("http://127.0.0.1:%d/", p) }
	listen := func(p int) net.Listener {
		l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p))
		if err != nil {
			return nil
		}
		return l
	}
	// listenFree takes our port, or the next free one when another program holds it
	listenFree := func() (net.Listener, int) {
		for p := *port; p <= *port+20; p++ {
			if l := listen(p); l != nil {
				return l, p
			}
		}
		return nil, 0
	}
	gotMutex := acquireSingleInstance(mutexName)
	var ln net.Listener
	usePort := *port
	tookOver := false
	if gotMutex {
		if ln = listen(*port); ln == nil {
			// the port is taken: a GameLog from before 1.2.1 (no mutex) or some other program
			if v := runningVersion(*port); v != "" && versionLess(v, Version) {
				stopOlderInstance(*port)
				tookOver = true
				for i := 0; i < 40 && ln == nil; i++ {
					if ln = listen(*port); ln == nil {
						time.Sleep(250 * time.Millisecond)
					}
				}
			}
			if ln == nil {
				ln, usePort = listenFree()
			}
		}
	} else {
		// another GameLog holds the mutex: an older one gives way to this update, a same or newer one stays
		other := readPort(portFile, *port)
		if v := runningVersion(other); v != "" && !versionLess(v, Version) {
			if !*background {
				openURL(urlOf(other))
			}
			return
		}
		stopOlderInstance(other)
		tookOver = true
		for i := 0; i < 40 && !gotMutex; i++ {
			if gotMutex = acquireSingleInstance(mutexName); !gotMutex {
				time.Sleep(250 * time.Millisecond)
			}
		}
		if gotMutex {
			ln, usePort = listenFree()
		}
	}
	if !gotMutex || ln == nil {
		if !*background {
			openURL(urlOf(readPort(portFile, *port)))
		}
		return
	}
	_ = os.WriteFile(portFile, []byte(strconv.Itoa(usePort)), 0o644)
	url := urlOf(usePort)
	log.SetOutput(newRotatingLog(filepath.Join(env.DataDir, "gamelog.log"), 5<<20, 3))
	log.Printf("%s", versionMarker)
	if tookOver {
		log.Printf("replaced an older GameLog that was still running")
	}
	if *root == "" && !*demo {
		replaceOldExes() // keep one GameLog.exe: older copies next to this one are deleted
	}

	t := NewTracker(env)
	stop := make(chan struct{})
	var once sync.Once
	quit := func() {
		once.Do(func() {
			t.Shutdown() // games still running: close their sessions now instead of as "ended abruptly" next start
			stopTray()
			time.Sleep(200 * time.Millisecond)
			close(stop)
		})
	}
	onSessionEnd = quit // Windows log-off or shutdown: close sessions and stop the loop

	if *demo {
		t.demo = true
		t.publish(DemoState(env.DataDir))
	} else {
		if _, err := os.Stat(filepath.Join(env.DataDir, "gamelog.json")); os.IsNotExist(err) {
			_ = SetAutostart(true)
		}
		go t.Run(stop)
		startTray(env.DataDir, func() { openURL(url) }, func() {
			_ = os.MkdirAll(filepath.Join(env.DataDir, "backups"), 0o755)
			openFolder(filepath.Join(env.DataDir, "backups"))
		}, quit)
	}
	srv := &http.Server{Handler: t.Handler(quit), ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = srv.Serve(ln) }()
	log.Printf("GameLog %s on %s, steam=%s data=%s demo=%v", Version, url, env.Steam, env.DataDir, *demo)
	if !*background {
		go func() { time.Sleep(700 * time.Millisecond); openURL(url) }()
	}
	<-stop
	_ = srv.Close()
}

// readPort is the port the running GameLog wrote down ("" or unreadable: the default).
func readPort(path string, def int) int {
	b, err := os.ReadFile(path)
	if err != nil {
		return def
	}
	if p, err := strconv.Atoi(strings.TrimSpace(string(b))); err == nil && p > 0 && p < 65536 {
		return p
	}
	return def
}
