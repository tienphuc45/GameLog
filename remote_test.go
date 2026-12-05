package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestPhoneGuard(t *testing.T) {
	dir := t.TempDir()
	tr := NewTracker(DevEnv(filepath.Join(dir, "root"), filepath.Join(dir, "data")))
	h := tr.Handler(func() {})

	do := func(method, path, body, host, remote string, cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://"+host+path, strings.NewReader(body))
		r.RemoteAddr = remote
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	const phone = "100.100.1.2:5555"

	// phone access is off by default
	if w := do("GET", "/api/state", "", "100.100.9.9:47811", phone, nil); w.Code != http.StatusForbidden {
		t.Fatalf("phone must be refused while access is off, got %d", w.Code)
	}

	// loopback with a foreign Host name is refused (DNS rebinding)
	if w := do("GET", "/api/state", "", "evil.example:47811", "127.0.0.1:1000", nil); w.Code != http.StatusForbidden {
		t.Fatalf("loopback with a foreign Host must be refused, got %d", w.Code)
	}

	tr.SetRemote(true, true)
	pin := tr.db.Config.RemotePIN
	if len(pin) != 6 {
		t.Fatalf("PIN must be 6 digits, got %q", pin)
	}
	tr.mu.Lock()
	tr.st = &State{Config: tr.db.Config}
	tr.mu.Unlock()

	// no session: data is refused, the page shows the login form
	if w := do("GET", "/api/state", "", "100.100.9.9:47811", phone, nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("state without a session must be 401, got %d", w.Code)
	}
	if w := do("GET", "/", "", "100.100.9.9:47811", phone, nil); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "/api/login") {
		t.Fatalf("/ without a session must show the login page")
	}

	// wrong PIN: refused, no cookie
	var out map[string]any
	w := do("POST", "/api/login", `{"pin":"000000"}`, "100.100.9.9:47811", phone, nil)
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	if out["ok"] != false || len(w.Result().Cookies()) != 0 {
		t.Fatalf("wrong PIN must not log in: %v", out)
	}

	// right PIN: cookie, and the state no longer carries the PIN
	w = do("POST", "/api/login", `{"pin":"`+pin+`"}`, "100.100.9.9:47811", phone, nil)
	var cookie *http.Cookie
	for _, c := range w.Result().Cookies() {
		if c.Name == sessionCookie {
			cookie = c
		}
	}
	if cookie == nil || !cookie.HttpOnly {
		t.Fatalf("right PIN must set an HttpOnly session cookie")
	}
	w = do("GET", "/api/state", "", "100.100.9.9:47811", phone, cookie)
	if w.Code != http.StatusOK {
		t.Fatalf("state with a session must be 200, got %d", w.Code)
	}
	if strings.Contains(w.Body.String(), pin) {
		t.Fatal("the PIN must never be sent to a phone")
	}

	// a POST outside the phone whitelist is refused by name
	w = do("POST", "/api/savedir?op=add&app=1&path=/tmp", "", "100.100.9.9:47811", phone, cookie)
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	if out["ok"] != false {
		t.Fatalf("a PC-only POST must be refused from a phone: %v", out)
	}

	// the full export holds the phone tokens and the PIN, so a phone may not download it
	if w := do("GET", "/api/export?full=1", "", "100.100.9.9:47811", phone, cookie); w.Code != http.StatusForbidden {
		t.Fatalf("full export must be refused from a phone, got %d", w.Code)
	}
	b, err := tr.ExportFull()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), pin) || strings.Contains(string(b), `"remoteTokens"`) {
		t.Fatal("a full export must not contain the PIN or phone sessions")
	}
}
