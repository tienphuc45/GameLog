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
	data := flag.String("data", "", "data folder (default %LOCALAPPDATA%\\GameLog; shared build: GameLog-data next to the exe)")
	port := flag.Int("port", defaultPort(), "local port for the dashboard")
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
		if shareEdition() {
			exe, _ := os.Executable()
			env.DataDir = portableDataDir(exe)
		}
		if *data != "" {
			env.DataDir = *data
		}
		otherInstall = detectOtherInstall(env.DataDir)
	}
	if *demo {
		env.DataDir = filepath.Join(env.DataDir, "demo")
		if *port == defaultPort() {
			*port = defaultPort() + 1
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
			if r, dd := runningInfo(*port); r.Version != "" && r.older(thisRelease()) && sameDataDir(dd, env.DataDir) {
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
		r, _ := runningInfo(other)
		for i := 0; i < 8 && r.Version == ""; i++ { // it may have just started and not be listening yet
			time.Sleep(250 * time.Millisecond)
			other = readPort(portFile, *port)
			r, _ = runningInfo(other)
		}
		if r.Version != "" && !r.older(thisRelease()) {
			if !*background {
				showWindow(urlOf(other), env.DataDir)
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
			showWindow(urlOf(readPort(portFile, *port)), env.DataDir)
		}
		return
	}
	_ = os.WriteFile(portFile, []byte(strconv.Itoa(usePort)), 0o644)
	url := urlOf(usePort)
	log.SetOutput(newRotatingLog(filepath.Join(env.DataDir, "gamelog.log"), 5<<20, 3))
	log.Printf("%s %s", versionMarker, buildMarker)
	if tookOver {
		log.Printf("replaced an older GameLog that was still running")
	}
	if *root == "" && !*demo {
		replaceOldExes() // keep one GameLog.exe: older copies next to this one are deleted
	}

	t := NewTracker(env)
	t.port = usePort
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
		startTray(env.DataDir, func() { showWindow(url, env.DataDir) }, nil, quit) // a way to quit after the tab is closed
	} else {
		// a new data folder starts with the first-run screen (the personal build only when Steam is not found); autostart and the desktop shortcut come after it
		if t.newInstall {
			if err := SetAutostart(true); err != nil {
				log.Printf("autostart: %v", err)
			}
		}
		go t.Run(stop)
		startTray(env.DataDir, func() { showWindow(url, env.DataDir) }, func() {
			_ = os.MkdirAll(t.backupRoot, 0o755)
			openFolder(t.backupRoot)
		}, quit)
	}
	handler := t.Handler(quit)
	srv := &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = srv.Serve(ln) }()
	if !*demo {
		go t.RunRemote(usePort, handler, stop) // phone access over Wi-Fi / Tailscale, when switched on
	}
	log.Printf("GameLog %s on %s, steam=%s data=%s demo=%v", Version, url, env.Steam, env.DataDir, *demo)
	if !*background {
		go func() {
			time.Sleep(700 * time.Millisecond)
			if tookOver {
				closeWindow()
			}
			showWindow(url, env.DataDir)
		}()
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
