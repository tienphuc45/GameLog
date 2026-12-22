package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Everything GameLog fetches from the internet goes through fetchURL, and only from these hosts.
// Nothing about your Steam games is sent: the requests name an app id, a Riot ID or a Chess.com user you typed in.
// Settings → Internet turns all of it off.
var netHosts = map[string]bool{
	"shared.fastly.steamstatic.com":         true, // Steam's own cover art, double size
	"store.steampowered.com":                true, // names of games that are no longer installed
	"ddragon.leagueoflegends.com":           true, // Riot's champion pictures and names
	"raw.communitydragon.org":               true, // the League client's own icons (gold, minions, ranks)
	"steamcommunity.com":                    true, // the public Steam profile of your main account: picture and background
	"api.steampowered.com":                  true, // which profile backgrounds a game has in the points shop; its list of achievements
	"gmedia.playstation.com":                true, // the makers' own pictures of the game themes (walls.go)
	"image.api.playstation.com":             true, // the same, PlayStation Store
	"blog.playstation.com":                  true, // the same, PlayStation Blog
	"live.staticflickr.com":                 true, // where the PlayStation Blog keeps its pictures
	"fyre.cdn.sewest.net":                   true, // the same, Square Enix
	"media-rockstargames-com.akamaized.net": true, // the same, Rockstar Games
	"api.chess.com":                         true, // Chess.com's public player data
	"images.chesscomfiles.com":              true, // Chess.com profile pictures
	"www.chess.com":                         true, // the picture Chess.com gives members without one
	"api.github.com":                        true,
	"github.com":                            true, // Stockfish (chess engine), only when you ask for it
	"objects.githubusercontent.com":         true,
	"release-assets.githubusercontent.com":  true,
}

func netHostAllowed(h string) bool {
	return netHosts[h] || strings.HasSuffix(h, ".api.riotgames.com") || strings.HasSuffix(h, ".steamstatic.com")
}

const userAgent = "GameLog/" + Version + " (+https://github.com/tienphuc45/GameLog)"

var errOffline = errors.New("offline")

var netClient = &http.Client{
	Timeout: 45 * time.Second,
	CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 5 || r.URL.Scheme != "https" || !netHostAllowed(r.URL.Hostname()) {
			return fmt.Errorf("redirect to %s refused", r.URL.Hostname())
		}
		return nil
	},
}

// online tells whether GameLog may use the internet at all.
func (t *Tracker) online() bool {
	t.dbmu.Lock()
	defer t.dbmu.Unlock()
	return !t.db.Config.Offline && !t.demo
}

type netAnswer struct {
	Code   int
	Header http.Header
	Body   []byte
}

func fetchURL(ctx context.Context, raw string, hdr map[string]string, max int64) (*netAnswer, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	if !testNet && (u.Scheme != "https" || !netHostAllowed(u.Hostname())) {
		return nil, fmt.Errorf("host %s is not allowed", u.Hostname())
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	r, err := netClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	b, err := io.ReadAll(io.LimitReader(r.Body, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > max {
		return nil, fmt.Errorf("answer larger than %d bytes", max)
	}
	return &netAnswer{Code: r.StatusCode, Header: r.Header, Body: b}, nil
}

var testNet = false // tests point the clients at a local server
