package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

// Phone access: with "Xem trên điện thoại" on, the dashboard also listens on the PC's network addresses
// (Wi-Fi/LAN and Tailscale). Anything not coming from the PC itself must log in with a PIN first, and
// may only read and make harmless changes (notes, claims, backups) — never restore, import or quit.

type ctxKey int

const remoteKey ctxKey = 1

func isRemote(r *http.Request) bool { v, _ := r.Context().Value(remoteKey).(bool); return v }

func loopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// tailscale addresses are 100.64.0.0/10
func isTailscale(ip net.IP) bool {
	ip4 := ip.To4()
	return ip4 != nil && ip4[0] == 100 && ip4[1]&0xC0 == 64
}

// lanIPs are the PC's IPv4 addresses a phone could reach (no loopback, no link-local).
func lanIPs() []net.IP {
	var out []net.IP
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		n, ok := a.(*net.IPNet)
		if !ok {
			continue
		}
		ip := n.IP.To4()
		if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
			continue
		}
		out = append(out, ip)
	}
	sort.Slice(out, func(i, j int) bool { return isTailscale(out[i]) && !isTailscale(out[j]) })
	return out
}

type RemoteURL struct {
	URL   string `json:"url"`
	Label string `json:"label"`
}

func remoteURLs(port int) []RemoteURL {
	var out []RemoteURL
	for _, ip := range lanIPs() {
		label := "Wi-Fi / LAN"
		if isTailscale(ip) {
			label = "Tailscale"
		}
		out = append(out, RemoteURL{fmt.Sprintf("http://%s:%d", ip, port), label})
	}
	if h, err := os.Hostname(); err == nil && h != "" {
		out = append(out, RemoteURL{fmt.Sprintf("http://%s:%d", strings.ToLower(h), port), "Tailscale MagicDNS"})
	}
	return out
}

func newPIN() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(1000000))
	return fmt.Sprintf("%06d", n.Int64())
}

func newToken() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// ---------- listeners ----------

// remoteListeners binds the dashboard to each network address of the PC while phone access is on
// (one listener per address, so it never clashes with the 127.0.0.1 one).
type remoteListeners struct {
	mu      sync.Mutex
	port    int
	handler http.Handler
	servers map[string]*http.Server
}

func (rl *remoteListeners) sync(on bool) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	want := map[string]bool{}
	if on {
		for _, ip := range lanIPs() {
			want[ip.String()] = true
		}
	}
	for ip, srv := range rl.servers {
		if !want[ip] {
			_ = srv.Close()
			delete(rl.servers, ip)
			log.Printf("phone access: stopped listening on %s", ip)
		}
	}
	for ip := range want {
		if rl.servers[ip] != nil {
			continue
		}
		ln, err := net.Listen("tcp", net.JoinHostPort(ip, fmt.Sprint(rl.port)))
		if err != nil {
			log.Printf("phone access: %s: %v", ip, err)
			continue
		}
		srv := &http.Server{Handler: rl.handler, ReadHeaderTimeout: 10 * time.Second}
		rl.servers[ip] = srv
		go func() { _ = srv.Serve(ln) }()
		log.Printf("phone access: listening on %s:%d", ip, rl.port)
	}
}

// RunRemote keeps the phone listeners in line with the setting and the PC's addresses (Tailscale may connect later).
func (t *Tracker) RunRemote(port int, handler http.Handler, stop <-chan struct{}) {
	rl := &remoteListeners{port: port, handler: handler, servers: map[string]*http.Server{}}
	tick := time.NewTicker(30 * time.Second)
	defer tick.Stop()
	for {
		t.dbmu.Lock()
		on := t.db.Config.RemoteEnabled && t.db.Config.RemotePIN != ""
		t.dbmu.Unlock()
		rl.sync(on)
		select {
		case <-stop:
			rl.sync(false)
			return
		case <-tick.C:
		case <-t.remoteKick:
		}
	}
}

// ---------- login ----------

type loginGuard struct {
	mu    sync.Mutex
	fails map[string][]time.Time
}

func (g *loginGuard) blocked(ip string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	var recent []time.Time
	for _, t := range g.fails[ip] {
		if time.Since(t) < 5*time.Minute {
			recent = append(recent, t)
		}
	}
	g.fails[ip] = recent
	return len(recent) >= 5
}

func (g *loginGuard) fail(ip string) {
	g.mu.Lock()
	g.fails[ip] = append(g.fails[ip], time.Now())
	g.mu.Unlock()
}

const sessionCookie = "gamelog_session"

func (t *Tracker) validSession(r *http.Request) bool {
	c, err := r.Cookie(sessionCookie)
	if err != nil || c.Value == "" {
		return false
	}
	t.dbmu.Lock()
	defer t.dbmu.Unlock()
	_, ok := t.db.RemoteTokens[c.Value]
	return ok
}

// remoteAllowed are the only changes a phone may make.
var remoteAllowed = map[string]bool{"/api/claim": true, "/api/manual": true, "/api/manual/delete": true, "/api/backup-now": true, "/api/refresh": true, "/api/login": true, "/api/finished": true, "/api/pin": true}

// proxied: a request that a local proxy (Tailscale Serve) forwards to 127.0.0.1 comes from another
// device, whatever its address says. A browser on the PC sends none of these headers.
func proxied(r *http.Request) bool {
	for _, h := range []string{"X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Proto", "Tailscale-User-Login", "Tailscale-Funnel-Request"} {
		if r.Header.Get(h) != "" {
			return true
		}
	}
	return false
}

// forwardedIP is the first address in X-Forwarded-For (the device behind the proxy), or "".
func forwardedIP(r *http.Request) string {
	f := strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-For"), ",")[0])
	if ip := net.ParseIP(f); ip != nil {
		return ip.String()
	}
	return ""
}

// guard wraps the dashboard: the PC itself passes (and must use a local Host name, against DNS rebinding);
// everyone else needs phone access on and a PIN login.
// Tailscale Serve (https://<pc>.<tailnet>.ts.net → 127.0.0.1) counts as a phone on the tailnet; Funnel
// (the open internet) is refused. Over the tailnet the widget summary needs no PIN.
func (t *Tracker) guard(next http.Handler) http.Handler {
	lg := &loginGuard{fails: map[string][]time.Time{}}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		host = strings.ToLower(strings.TrimSuffix(host, "."))
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		tailnet := isTailscale(net.ParseIP(ip))
		if loopback(r.RemoteAddr) {
			if !proxied(r) {
				if host != "127.0.0.1" && host != "localhost" {
					http.Error(w, "forbidden", 403)
					return
				}
				next.ServeHTTP(w, r)
				return
			}
			if !strings.HasSuffix(host, ".ts.net") || r.Header.Get("Tailscale-Funnel-Request") != "" {
				http.Error(w, "forbidden", 403)
				return
			}
			tailnet = true
			if f := forwardedIP(r); f != "" {
				ip = f
			}
		}
		t.dbmu.Lock()
		on := t.db.Config.RemoteEnabled && t.db.Config.RemotePIN != ""
		pin := t.db.Config.RemotePIN
		t.dbmu.Unlock()
		if !on {
			http.Error(w, "phone access is off", 403)
			return
		}
		if (r.URL.Path == "/api/widget" || r.URL.Path == "/api/art") && tailnet && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), remoteKey, true)))
			return
		}
		if strings.HasPrefix(r.URL.Path, "/fonts/") || strings.HasPrefix(r.URL.Path, "/pics/") {
			next.ServeHTTP(w, r)
			return
		}
		switch r.URL.Path {
		case "/icon.png", "/icon-192.png", "/icon-512.png", "/favicon.ico", "/manifest.webmanifest", "/sw.js":
			next.ServeHTTP(w, r)
			return
		case "/api/login":
			if r.Method != http.MethodPost {
				http.Error(w, "POST only", 405)
				return
			}
			if lg.blocked(ip) {
				writeJSON(w, r, map[string]any{"ok": false, "error": T("Sai PIN quá nhiều lần, thử lại sau 5 phút")})
				return
			}
			var body struct {
				PIN string `json:"pin"`
			}
			_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&body)
			if subtle.ConstantTimeCompare([]byte(strings.TrimSpace(body.PIN)), []byte(pin)) != 1 {
				lg.fail(ip)
				writeJSON(w, r, map[string]any{"ok": false, "error": T("Sai PIN")})
				return
			}
			tok := newToken()
			t.dbmu.Lock()
			if t.db.RemoteTokens == nil {
				t.db.RemoteTokens = map[string]int64{}
			}
			t.db.RemoteTokens[tok] = time.Now().Unix()
			t.save()
			t.dbmu.Unlock()
			http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: tok, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 400 * 24 * 3600})
			log.Printf("phone access: %s logged in", ip)
			writeJSON(w, r, map[string]any{"ok": true})
			return
		}
		if !t.validSession(r) {
			if r.URL.Path == "/" {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Header().Set("Cache-Control", "no-store")
				_, _ = w.Write([]byte(loginPage()))
				return
			}
			http.Error(w, "login required", 401)
			return
		}
		if r.Method == http.MethodPost && !remoteAllowed[r.URL.Path] {
			writeJSON(w, r, map[string]any{"ok": false, "error": T("Chỉ làm được trên PC")})
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), remoteKey, true)))
	})
}

// sameOrigin is the CSRF check for POSTs: a browser's Origin must be this very address.
func sameOrigin(r *http.Request) bool {
	o := r.Header.Get("Origin")
	if o == "" {
		return true
	}
	u, err := url.Parse(o)
	return err == nil && u.Host == r.Host
}

// SetRemote turns phone access on or off; a new PIN logs every phone out.
func (t *Tracker) SetRemote(on, newPin bool) {
	t.dbmu.Lock()
	c := &t.db.Config
	c.RemoteEnabled = on
	if c.RemotePIN == "" || newPin {
		c.RemotePIN = newPIN()
		t.db.RemoteTokens = map[string]int64{}
	}
	t.save()
	t.dbmu.Unlock()
	select {
	case t.remoteKick <- struct{}{}:
	default:
	}
}

const manifestJSON = `{"id":"/","name":"GameLog","short_name":"GameLog","description":"Gaming journal for your PC","start_url":"/","scope":"/","display":"standalone","background_color":"#0a101a","theme_color":"#0a101a","icons":[{"src":"/icon-192.png","sizes":"192x192","type":"image/png","purpose":"any"},{"src":"/icon-512.png","sizes":"512x512","type":"image/png","purpose":"any"}]}`

// serviceWorkerJS: on the PC (127.0.0.1) it does nothing but make GameLog installable. On a phone that opens
// GameLog over HTTPS it keeps the last answers, so the journal can still be read while the PC is off.
const serviceWorkerJS = `const V='gamelog-` + Version + `',IMG='gamelog-img';
const LOCAL=/^(127\.0\.0\.1|localhost)$/.test(self.location.hostname);
let down=0;
self.addEventListener('install',()=>self.skipWaiting());
self.addEventListener('activate',e=>e.waitUntil((async()=>{for(const k of await caches.keys())if(k!==V&&k!==IMG)await caches.delete(k);await self.clients.claim()})()));
const plain=u=>u.origin+u.pathname+(u.pathname==='/'?'':u.search);
// a copy knows when it was made
async function keep(name,key,r){const h=new Headers(r.headers);h.set('X-GameLog-At',String(Math.floor(Date.now()/1000)));h.delete('Content-Encoding');h.delete('Content-Length');
 const c=await caches.open(name);await c.put(key,new Response(await r.blob(),{status:200,headers:h}));
 if(name===IMG){const ks=await c.keys();for(const k of ks.slice(0,Math.max(0,ks.length-500)))await c.delete(k)}}
async function copyOf(name,key){const r=await (await caches.open(name)).match(key);if(!r)return null;const h=new Headers(r.headers);h.set('X-GameLog-Offline','1');return new Response(await r.blob(),{status:200,headers:h})}
async function fresh(e,key,limit){
 const ac=new AbortController(),t=setTimeout(()=>ac.abort(),Date.now()-down<30000?1500:limit);
 try{const r=await fetch(e.request,{signal:ac.signal});clearTimeout(t);
  if(r.status===502||r.status===503||r.status===504)throw 0; // Tailscale is up, GameLog is not
  down=0;if(r.ok&&(key!==self.location.origin+'/'||r.headers.get('X-GameLog')==='app'))e.waitUntil(keep(V,key,r.clone()));return r}
 catch(x){clearTimeout(t);down=Date.now();return await copyOf(V,key)||new Response('offline',{status:503})}}
async function picture(e,key){
 const have=await (await caches.open(IMG)).match(key),soft=have&&/max-age=20$/.test(have.headers.get('Cache-Control')||'');if(have&&(!soft||Date.now()-down<30000))return have; // soft: a sharper one was on its way
 try{const r=await fetch(e.request);if(r.ok)e.waitUntil(keep(IMG,key,r.clone()));return r.ok||!have?r:have}catch(x){return have||new Response('',{status:504})}}
self.addEventListener('fetch',function(e){
 const u=new URL(e.request.url);
 if(LOCAL||e.request.method!=='GET'||u.origin!==self.location.origin)return;
 const p=u.pathname;
 if(p==='/')return e.respondWith(fresh(e,plain(u),6000));
 if(p==='/api/me')return e.respondWith(fresh(e,plain(u),4000));
 if(/^\/api\/(state|walls|lol|chess|chess\/game|chess\/puzzles|chess\/moves|chess\/opening|steam\/me)$/.test(p)&&!u.searchParams.has('status')&&!u.searchParams.has('demo'))return e.respondWith(fresh(e,plain(u),9000));
 if(p==='/api/art'||p==='/api/lol/img'||p==='/api/steam/img'||p==='/api/chess/avatar'||p.startsWith('/fonts/')||p.startsWith('/pics/')||/^\/(icon|favicon|manifest)/.test(p))return e.respondWith(picture(e,plain(u)));
});
`

func loginPage() string {
	return `<!DOCTYPE html><html lang="` + lang() + `"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<meta name="apple-mobile-web-app-capable" content="yes"><meta name="apple-mobile-web-app-title" content="GameLog">
<meta name="apple-mobile-web-app-status-bar-style" content="black-translucent"><meta name="theme-color" content="#0a101a">
<link rel="apple-touch-icon" href="/icon.png"><link rel="manifest" href="/manifest.webmanifest"><title>GameLog</title>
<style>body{margin:0;min-height:100vh;display:grid;place-items:center;background:#0a101a;color:#e8eef7;font:16px system-ui,-apple-system,sans-serif}
form{width:min(320px,86vw);display:grid;gap:14px;text-align:center}img{width:72px;height:72px;margin:0 auto;border-radius:16px}
h1{margin:0;font-size:26px}p{margin:0;color:#93a3b8;font-size:14px}input{font:600 28px system-ui;letter-spacing:8px;text-align:center;padding:12px;border-radius:12px;border:1px solid #223046;background:#111b2b;color:inherit}
button{font:600 17px system-ui;padding:13px;border:0;border-radius:12px;background:#6db3ff;color:#06182b}#e{color:#ffb27a;min-height:1.2em}</style></head>
<body><form id="f"><img src="/icon.png" alt=""><h1>GameLog</h1><p>` + T("Nhập mã PIN hiện trong GameLog trên PC (Cài đặt › Xem trên điện thoại).") + `</p>
<input id="pin" inputmode="numeric" autocomplete="one-time-code" maxlength="6" autofocus><button>` + T("Vào") + `</button><p id="e"></p></form>
<script>document.getElementById('f').onsubmit=async e=>{e.preventDefault();const r=await fetch('/api/login',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({pin:document.getElementById('pin').value})});const j=await r.json();if(j.ok)location.replace('/');else document.getElementById('e').textContent=j.error}</script></body></html>`
}
