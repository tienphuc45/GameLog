package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	_ "image/jpeg"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The pictures behind a theme. Each game theme has nine to twenty, all published by the game's makers (their Steam store page,
// Steam points shop, PlayStation page or own site). GameLog fetches a picture on this PC when it is first shown and
// keeps it in the art folder; none is part of GameLog. Any other game shows its library banner and the profile
// backgrounds its makers sell in the points shop.
//
// Your own pictures and videos (added in the Theme window, kept as art\<app id>\custom_back*.*) come first.

type wall struct {
	src  string // host letter, then the path (wallURL)
	x, y int    // what matters in the picture (a face, mostly), in percent: it stays in view on any screen shape
	f    int    // how tall that is, in percent of the picture; 0 when nobody measured it
	low  bool   // smaller than its kind usually is (smallWall)
	off  bool   // not in the round until you take it in, in the Theme window
}

func wallURL(s string) string {
	p := s[1:]
	switch s[0] {
	case 'P': // in its own size: asked for a wider one, the picture server fills up with white left and right
		return "https://gmedia.playstation.com/is/image/SIEPDC/" + p + "?scl=1"
	case 'Q': // the same for pictures of 3840 points, too large for scl=1
		return "https://gmedia.playstation.com/is/image/SIEPDC/" + p + "?wid=3840"
	case 'T': // PlayStation Store, as the makers sent it in: 3840 by 2160
		return "https://image.api.playstation.com/vulcan/" + p
	case 'B':
		if !strings.Contains(p, ".") {
			p += ".jpg"
		}
		return "https://blog.playstation.com/uploads/" + p
	case 'K': // the letters at the end say the size: _4k, _3k, _h (1600 points)
		return "https://live.staticflickr.com/65535/" + p + ".jpg"
	case 'H': // Steam's library banner in double size, 3840 by 1240: made for a wide window
		return "https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/" + p + "/library_hero_2x.jpg"
	case 'S': // app/hash or app/hash/ss_hash
		if a, h, ok := strings.Cut(p, "/"); ok && !strings.Contains(h, "/") {
			p = a + "/ss_" + h
		}
		return "https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/" + p + ".1920x1080.jpg"
	case 'I', 'V': // a still or moving profile background
		return "https://shared.fastly.steamstatic.com/community_assets/images/items/" + p
	case 'F':
		return "https://fyre.cdn.sewest.net/ffvii-hub/" + p
	case 'R':
		return "https://media-rockstargames-com.akamaized.net/mfe-r19/prod/__common/img/" + p + ".jpg?im=Resize,width=2880"
	}
	return ""
}

// smallWall tells whether a source is known to be too small for a wide window; the page enlarges such a picture before
// it takes part in the round.
func smallWall(w wall) bool {
	if w.src == "" || movieName(w.src) {
		return false
	}
	return w.low || strings.ContainsRune("SPIF", rune(w.src[0])) || w.src[0] == 'K' && strings.HasSuffix(w.src, "_h")
}

func shotOf(app, h string) string { return "S" + app + "/" + h + "/ss_" + h }

var walls = map[string][]wall{
	"3489700": { // Stellar Blade: Eve; the two moving ones are only 1920 by 1080
		{src: "Qstellar-blade-screenshot-06-en-06feb23", x: 62, y: 30, f: 22},
		{src: "Tap/rnd/202506/0212/b62195220ffa9789299495d0a0931408434ed2ce0deb439d.jpg", x: 51, y: 24, f: 34},
		{src: "K54519162261_b1ea44e89a_h", x: 39, y: 27, f: 21},
		{src: "Tap/rnd/202506/0208/fd2c3c2307eba42afce91142d9a8daf39b0b27d43a6452bb.jpg", x: 50, y: 13, f: 11},
		{src: "Qstellar-blade-overview-background-art-01-desktop-en-12jan24", x: 50, y: 34, f: 45},
		{src: "Tap/rnd/202506/0212/1d2aa891b5f6d93e631d3854aaeaa7e2616120ebbe07a4d2.jpg", x: 42, y: 37, f: 40},
		{src: "K54519342854_51ba1820ca_h", x: 52, y: 33, f: 10},
		{src: "Qstellar-blade-screenshot-01-en-06feb23", x: 52, y: 31, f: 48},
		{src: "Tap/rnd/202506/0213/539027080842e44c849ab16beead90ab08d30ea3cc6f0015.jpg", x: 50, y: 31, f: 11},
		{src: "Qstellar-blade-screenshot-08-en-06feb23", x: 19, y: 43, f: 24},
		{src: "Tap/rnd/202506/0208/f37e735af02ad4419e47711148bce19a423fbb8c830d6de5.jpg", x: 52, y: 16, f: 11},
		{src: "B2025/05/4e92c324bc7c98468ca167e44cfe36bda8c0d0af", x: 46, y: 42, f: 50, low: true},
		{src: "Qstellar-blade-screenshot-02-en-06feb23", x: 53, y: 18, f: 14},
		{src: "Tap/rnd/202506/0211/7182fd084e739cdb65f136e1d2ef8263c50a2279dc11bb4f.jpg", x: 50, y: 33, f: 36},
		{src: "B2024/12/9644d358d5dec0eca753cc8772d2dcccfeb8e764", x: 49, y: 52, f: 44},
		{src: "Tap/rnd/202506/0213/007414e2268ed251425b542ce3ff6bc190576159eacadb3c.jpg", x: 49, y: 10, f: 10},
		{src: "Tap/rnd/202506/0212/9d18b9410513aafa5b08adf5c35c528e351ea26cefd11678.jpg", x: 22, y: 31, f: 17},
		{src: "Pstellar-blade-hub-character-eve-desktop-en-12jan24", x: 60, y: 46, f: 50},
		{src: "Tap/rnd/202506/0211/5de171485e4547f303d40c5ba29a13d484557b736a6994b5.jpg", x: 35, y: 25, f: 10},
		{src: "B2024/12/78fdfc6771ad228d5b0d7641678ea4acbd40f411", x: 43, y: 52, f: 46},
		{src: "V3489700/024542959ab7b13b549e008ea16b398ec84eab37.mp4", x: 87, y: 62, f: 12, off: true},
		{src: "V3489700/d1170eb1551df3dee42fc3616c2641af612bb6e6.mp4", x: 14, y: 66, f: 9, off: true},
	},
	"2909400": { // FINAL FANTASY VII REBIRTH: the four of the Remake, wide views, no scenes of Rebirth's story
		{src: "H1462040", x: 54, y: 36, f: 28},
		{src: "Tap/rnd/202102/1911/FLggvNYmlEge6JpEkOsslQi0.jpg", x: 50, y: 40, f: 56},
		{src: "Pfinal-fantasy-vii-remake-may-2019-screen-04-ps4-en-28may19", x: 31, y: 37, f: 52},
		{src: "Qfinal-fantasy-vii-remake-hero-desktop-01-ps4-en-13oct20", x: 47, y: 28, f: 46},
		{src: "F67eebe86f51210ac43477c05/gallery-full-screen-02-61628428376016703.jpg", x: 72, y: 27, f: 40},
		{src: "H2909400/38c7084026055fdf0e23c789645a70855da77d58", x: 51, y: 47, f: 22},
		{src: "Timg/rnd/202010/0723/vDLeyNzrJdGwabFlEo44GkEZ.png", x: 66, y: 28, f: 17},
		{src: "Qfinal-fantasy-vii-rebirth-screenshot-sephiroth-22jun23", x: 50, y: 48, f: 48},
		{src: "Qfinal-fantasy-vii-rebirth-screenshot-heroes-landscape-22jun23", x: 40, y: 45, f: 24},
		{src: "Tap/rnd/202102/1911/mecTYDVjFFlcECsaeC4hLEsy.jpg", x: 46, y: 52, f: 52},
		{src: "F632d2d8fed449e8faea2a4bf/re_3-3_cloud_sephiroth_2-deta7veq-o11MGfyuv.jpeg", x: 42, y: 30, f: 36},
		{src: "Qfinal-fantasy-intergrade-background-block-desktop-01-en-08mar21", x: 30, y: 46, f: 20},
		{src: "Pfinal-fantasy-vii-remake-may-2019-screen-06-ps4-en-28may19", x: 48, y: 48, f: 50},
		{src: "Tap/rnd/202102/1911/sCAim71HHC8wu5SyZF75OphO.jpg", x: 56, y: 22, f: 16},
	},
	"1903340": { // Clair Obscur: Expedition 33: the team, wide views, faces
		{src: "H1903340", x: 60, y: 45, f: 30},
		{src: "Tap/rnd/202412/1111/f6ad4a9b7cfb58261f8b697421245bd4dfea7f319d42a2c3.jpg", x: 30, y: 28, f: 26},
		{src: "Tap/rnd/202501/1615/ffaf2cee4aa941be286020c6f828636b3c6945b588c00a93.jpg", x: 49, y: 40, f: 22},
		{src: "K54069806740_b3831b827f_4k", x: 53, y: 19, f: 24},
		{src: "K54069681304_777f3d0fa9_4k", x: 39, y: 26, f: 34},
		{src: "K53937089337_cf6dfa1287_4k", x: 63, y: 55, f: 22},
		{src: "Tap/rnd/202406/0917/579b7631b1c274b411a82acdd7610148530da6a3bef83c78.jpg", x: 47, y: 47, f: 26},
		{src: "K53865227888_bca729c982_4k", x: 63, y: 45, f: 22},
		{src: "Tap/rnd/202406/0917/7642cecbaccc8d0691044d0154c2fd83de3bfca3b46bd655.jpg", x: 58, y: 18, f: 16},
		{src: "K54069603818_bfaad24fa5_4k", x: 62, y: 40, f: 56},
		{src: "S1903340/0902af724ac45a9093dee022a7893dc50cbf555e", x: 33, y: 36, f: 32},
		{src: "K53864981131_374ee8d8c6_3k", x: 61, y: 30, f: 24},
		{src: "K53865227908_394eb9e57a_4k", x: 54, y: 40, f: 44},
		{src: "S3228520/86e438fc727c46cc5e57592f44a02dd64a1baec1", x: 50, y: 28, f: 30},
		{src: "K54069806755_458f0a5d8e_4k", x: 66, y: 40, f: 42},
	},
	"1174180": { // Red Dead Redemption 2: Arthur
		{src: "R46cdfa004890e3bb13096633ac864a32", x: 60, y: 16, f: 19},
		{src: "R5881c77ef271a26e97aac45c103eb0f8", x: 50, y: 43, f: 50},
		{src: "R437b5371efd520f2701eafd27048fac7", x: 38, y: 17, f: 15},
		{src: "R6f788c55c1f81b5bd71f4ec72c24477b", x: 53, y: 14, f: 18},
		{src: "R788ce7673010abcc5d749e105e6fe72d", x: 27, y: 22, f: 12},
		{src: "R867b6339302c15930f0c7106962e3588", x: 50, y: 14, f: 18},
		{src: "Ra5f10e6551f8214688a9600f50e5ad65", x: 51, y: 26, f: 18},
		{src: "Rad3fff184085403a6697ab9a20f6b860", x: 53, y: 38, f: 48},
		{src: "R7dc688860b2715599f048527dada1ddf", x: 38, y: 22, f: 30},
	},
	"812140": { // Assassin's Creed Odyssey
		{src: "Timg/rnd/202010/0220/cwEkE2LWQOaYiIGDIvI222OS.jpg", x: 53, y: 22, f: 20},
		{src: "Tap/rnd/202612/0823/56363dcb49ade7b07517991cafca0e813cd575bed625d25a.jpg", x: 48, y: 37, f: 20},
		{src: "Timg/rnd/202011/1002/tdR4aKhimGcOsoISTVA8Djz8.jpg", x: 71, y: 17, f: 18},
		{src: "Tap/rnd/202612/0823/0d4825b2288c8c1f69377f0d477274c9617685bae5c3b528.jpg", x: 82, y: 30, f: 17},
		{src: "Tap/rnd/202612/0823/fb3d54e335adb0fb3c7d5cea8ca4b564bb9aa1f59693e3cd.jpg", x: 75, y: 19, f: 22},
		{src: "Tap/rnd/202612/0823/fd1c89ea128e382f31fd4709ec43166772bd69beda5010a3.jpg", x: 21, y: 17, f: 14},
		{src: "Passassins-creed-odyssey-e3-screen-09-ps4-eu-25jun18", x: 34, y: 27, f: 33},
		{src: "Tap/rnd/202612/0823/5cb55ddb7ba50f22bee7713b84f943bccfa2fc8b2043924e.jpg", x: 21, y: 28, f: 36},
		{src: "Tap/rnd/202612/0823/555e2c3764a980b89509436b01cad79e4c177c71ba2404e2.jpg", x: 25, y: 23, f: 20},
		{src: "Passassins-creed-odyssey-e3-screen-07-ps4-eu-25jun18", x: 80, y: 50, f: 28},
	},
}

const maxWalls = 10

var shopMu sync.Mutex
var shopTried = map[string]time.Time{}
var shopBase = "https://api.steampowered.com/ILoyaltyRewardsService/QueryRewardItems/v1/?count=200&appids%5B0%5D="

// shopWalls: the profile backgrounds of a game in Steam's points shop, asked once a month.
func (t *Tracker) shopWalls(app string) []wall {
	shopMu.Lock()
	defer shopMu.Unlock()
	file := filepath.Join(t.env.DataDir, "art", app, "backs.json")
	var names []string
	if b, err := os.ReadFile(file); err == nil {
		_ = json.Unmarshal(b, &names)
	}
	if time.Since(modTime(file)) > 30*24*time.Hour && time.Since(shopTried[app]) > time.Hour && t.online() {
		shopTried[app] = time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		a, err := fetchURL(ctx, shopBase+app, nil, 8<<20)
		cancel()
		if err == nil && a.Code == 200 {
			names = parseShop(a.Body)
			if b, err := json.Marshal(names); err == nil && os.MkdirAll(filepath.Dir(file), 0o755) == nil {
				_ = writeFileAtomic(file, b)
			}
		}
	}
	var out []wall
	for _, n := range names {
		if len(out) < maxWalls-1 && !strings.Contains(n, "/") {
			k := "I"
			if strings.HasSuffix(n, ".mp4") {
				k = "V"
			}
			out = append(out, wall{src: k + app + "/" + n, x: 50, y: 40})
		}
	}
	return out
}

func parseShop(b []byte) []string {
	var x struct {
		Response struct {
			Definitions []struct {
				Class int `json:"community_item_class"`
				Data  struct {
					Large string `json:"item_image_large"`
					Movie string `json:"item_movie_mp4"` // some move
				} `json:"community_item_data"`
			} `json:"definitions"`
		} `json:"response"`
	}
	out := []string{}
	if json.Unmarshal(b, &x) != nil {
		return out
	}
	seen := map[string]bool{}
	for _, d := range x.Response.Definitions {
		n := d.Data.Large
		if d.Data.Movie != "" {
			n = d.Data.Movie
		}
		if d.Class == 3 && (strings.HasSuffix(n, ".jpg") || strings.HasSuffix(n, ".mp4")) && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

type wallInfo struct {
	V string `json:"v"` // changes with the picture, for the browser's cache
	X int    `json:"x"`
	Y int    `json:"y"`
	F int    `json:"f,omitempty"`
	M bool   `json:"m,omitempty"` // it moves (a video)
	C string `json:"c,omitempty"` // your own: the file's name
	S bool   `json:"s,omitempty"` // there is an enlarged copy (web/sharp.js made it)
	N bool   `json:"n,omitempty"` // it is small
	O bool   `json:"o,omitempty"` // out of the round at first
}

func movieName(s string) bool {
	e := strings.ToLower(filepath.Ext(s))
	return e == ".mp4" || e == ".webm"
}

// sniffWall tells the kind of a picture or video from its first bytes.
func sniffWall(b []byte) string {
	if e := sniffImage(b); e != "" {
		return e
	}
	if len(b) > 12 && string(b[4:8]) == "ftyp" {
		return ".mp4"
	}
	if len(b) > 4 && b[0] == 0x1a && b[1] == 0x45 && b[2] == 0xdf && b[3] == 0xa3 {
		return ".webm"
	}
	return ""
}

func (t *Tracker) customWalls(app string) []string {
	ms, _ := filepath.Glob(filepath.Join(t.env.DataDir, "art", app, "custom_back*"))
	sort.Slice(ms, func(i, j int) bool { return len(ms[i]) < len(ms[j]) || len(ms[i]) == len(ms[j]) && ms[i] < ms[j] })
	return ms
}

// wallList is what the page may show for a game, in order. The empty source is the game's banner.
func (t *Tracker) wallList(app string) []wall {
	var out []wall
	for _, p := range t.customWalls(app) {
		out = append(out, wall{src: "C" + p, x: 50, y: 35})
	}
	if ws := walls[app]; ws != nil {
		return append(out, ws...)
	}
	if app == "1" || app == "2" { // Christmas and Tet: the page has their own scenes
		return out
	}
	out = append(out, wall{x: 50, y: 34})
	if !strings.HasPrefix(app, "90000") {
		out = append(out, t.shopWalls(app)...)
	}
	return out
}

func wallName(w wall) string {
	if w.src == "" {
		return "hero"
	}
	if w.src[0] == 'P' { // earlier builds kept these with white stripes at the sides, under the plain name
		return "wall_" + shortHash(w.src+"?scl=1")
	}
	return "wall_" + shortHash(w.src)
}

func shortHash(s string) string {
	h := uint64(14695981039346656037)
	for i := 0; i < len(s); i++ {
		h = (h ^ uint64(s[i])) * 1099511628211
	}
	return strconv.FormatUint(h, 36)
}

// wallVer names a picture for the page; one you put in another's place gets a new name.
func wallVer(w wall) string {
	v := wallName(w)
	if w.src != "" && w.src[0] == 'C' {
		v += strconv.FormatInt(modTime(w.src[1:]).Unix(), 36)
	}
	return v
}

// wallHave is the file of a picture that is on this PC already.
func (t *Tracker) wallHave(app string, x wall) string {
	if x.src != "" && x.src[0] == 'C' {
		return x.src[1:]
	}
	names := []string{wallName(x)}
	if x.src == "" { // the banner: your own first, as in artFile
		names = []string{"custom_hero", "hero"}
	}
	for _, n := range names {
		for _, ext := range []string{".jpg", ".png", ".webp", ".jpeg", ".mp4"} {
			if p := filepath.Join(t.env.DataDir, "art", app, n+ext); fileExists(p) {
				return p
			}
		}
	}
	if x.src == "" {
		p, _ := localArt(t.envCopy().Steam, app, "hero")
		return p
	}
	return ""
}

// sharpWall is the enlarged copy of a picture, if there is one and the picture has not changed since.
func (t *Tracker) sharpWall(app string, x wall) string {
	p := filepath.Join(t.env.DataDir, "art", app, "up_"+wallVer(x)+".jpg")
	if !fileExists(p) || modTime(t.wallHave(app, x)).After(modTime(p)) {
		return ""
	}
	return p
}

// wallSharp: POST /api/walls/sharp?app=<id>&v=<picture> with the enlarged copy as a JPEG, sent by the page on this PC.
func (t *Tracker) wallSharp(r *http.Request) (string, error) {
	app, v := r.URL.Query().Get("app"), r.URL.Query().Get("v")
	if !reApp.MatchString(app) || isRemote(r) {
		return "", errors.New(T("app không hợp lệ"))
	}
	for _, x := range t.wallList(app) {
		if wallVer(x) != v {
			continue
		}
		if t.wallHave(app, x) == "" { // the page was given the banner in its place
			return "", errors.New("no such picture yet")
		}
		const limit = 30 << 20
		b, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
		if err != nil {
			return "", err
		}
		c, k, err := image.DecodeConfig(bytes.NewReader(b))
		if err == nil && len(b) <= limit && k == "jpeg" && c.Width <= 4000 && c.Height <= 4000 {
			_, _, err = image.Decode(bytes.NewReader(b)) // the whole of it, not just its head
		} else {
			err = errors.New("size")
		}
		if err != nil {
			return "", errors.New("not a picture of that size")
		}
		p := filepath.Join(t.env.DataDir, "art", app, "up_"+v+".jpg")
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return "", err
		}
		return "", writeFileAtomic(p, b)
	}
	return "", errors.New("no such picture")
}

var wallsTidy sync.Map

// dropOldWalls removes, once per start, the files of pictures that a theme no longer has.
func (t *Tracker) dropOldWalls(app string) {
	if walls[app] == nil || !t.online() { // without the internet the old ones are better than none
		return
	}
	if _, done := wallsTidy.LoadOrStore(app, true); done {
		return
	}
	keep := map[string]bool{}
	for _, x := range t.wallList(app) {
		keep[wallName(x)], keep["up_"+wallVer(x)] = true, true
	}
	dir := filepath.Join(t.env.DataDir, "art", app)
	es, _ := os.ReadDir(dir)
	for _, e := range es {
		n := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		if s, ok := strings.CutPrefix(n, "small_wall_"); ok {
			n = "wall_" + s[:max(0, strings.LastIndex(s, "_"))]
		} else if !strings.HasPrefix(n, "wall_") && !strings.HasPrefix(n, "up_") {
			continue
		}
		if !keep[n] {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

// wallsHandler: GET /api/walls?app=<id>
func (t *Tracker) wallsHandler(w http.ResponseWriter, r *http.Request) {
	app := r.URL.Query().Get("app")
	if !reApp.MatchString(app) {
		http.Error(w, "bad request", 400)
		return
	}
	out := []wallInfo{}
	t.dropOldWalls(app)
	for _, x := range t.wallList(app) {
		wi := wallInfo{V: wallVer(x), X: x.x, Y: x.y, F: x.f, M: movieName(x.src), S: t.sharpWall(app, x) != "", N: smallWall(x), O: x.off}
		if x.src != "" && x.src[0] == 'C' {
			wi.C = filepath.Base(x.src[1:])
		}
		out = append(out, wi)
	}
	writeJSON(w, r, out)
}

// wallFile is a picture of a game on this PC, fetched if need be; the banner when that fails.
func (t *Tracker) wallFile(app string, x wall) (string, bool) {
	if x.src == "" {
		return t.artFile(app, "hero")
	}
	dir := filepath.Join(t.env.DataDir, "art", app)
	have := func() string { return t.wallHave(app, x) }
	if p := have(); p != "" {
		return p, true
	}
	if t.online() {
		key := app + "/" + wallName(x)
		artMu.Lock()
		done, busy := artBusy[key]
		if !busy {
			done = make(chan struct{})
			artBusy[key] = done
			go func() {
				artGate <- struct{}{}
				fetchWall(x, filepath.Join(dir, wallName(x)))
				<-artGate
				artMu.Lock()
				delete(artBusy, key)
				artMu.Unlock()
				close(done)
			}()
		}
		artMu.Unlock()
		select {
		case <-done:
			if p := have(); p != "" {
				return p, true
			}
		case <-time.After(25 * time.Second):
		}
	}
	p, _ := t.artFile(app, "hero")
	return p, false
}

func fetchWall(x wall, name string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	a, err := fetchURL(ctx, wallURL(x.src), nil, 32<<20)
	if err != nil || a.Code != 200 {
		return false
	}
	ext := sniffWall(a.Body)
	if ext == "" || movieName(x.src) != movieName(ext) {
		return false
	}
	return os.MkdirAll(filepath.Dir(name), 0o755) == nil && writeFileAtomic(name+ext, a.Body) == nil
}

// serveWall answers /api/art?app=…&kind=back&i=n&v=…: the picture named v, wherever it is in the list by now, else the
// one at place n. With s=1 the enlarged copy.
func (t *Tracker) serveWall(w http.ResponseWriter, r *http.Request, app string) {
	ws, q := t.wallList(app), r.URL.Query()
	var p string
	var final bool
	if len(ws) > 0 {
		n, _ := strconv.Atoi(q.Get("i"))
		n = ((n % len(ws)) + len(ws)) % len(ws)
		known := q.Get("v") == ""
		for k, x := range ws {
			if wallVer(x) == q.Get("v") {
				n, known = k, true
				break
			}
		}
		p, final = t.wallFile(app, ws[n])
		if q.Get("s") != "" {
			up := t.sharpWall(app, ws[n])
			if final = final && up != ""; up != "" {
				p = up
			}
		}
		final = final && known
	}
	if p == "" {
		w.Header().Set("Cache-Control", "max-age=60")
		http.NotFound(w, r)
		return
	}
	if want, _ := strconv.Atoi(r.URL.Query().Get("w")); want >= 40 && want <= 1600 && !movieName(p) {
		p = t.smallArt(p, app, strings.TrimSuffix(filepath.Base(p), filepath.Ext(p)), want)
	}
	age := "max-age=20"
	if final {
		age = "max-age=2592000"
	} else {
		w.Header().Set("X-Wall", "0")
	}
	w.Header().Set("Cache-Control", age)
	http.ServeFile(w, r, p)
}

// wallAdd: POST /api/walls/add?app=<id> with one picture or video as the body, sent by the Theme window on this PC.
func (t *Tracker) wallAdd(r *http.Request) (string, error) {
	app := r.URL.Query().Get("app")
	if !reApp.MatchString(app) || isRemote(r) {
		return "", errors.New(T("app không hợp lệ"))
	}
	const limit = 200 << 20
	b, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	ext := ""
	if err == nil && len(b) <= limit {
		ext = sniffWall(b)
	}
	if ext == "" {
		return "", errors.New(T("Chỉ nhận hình JPG, PNG, WebP và video MP4, WebM, tối đa 200 MB."))
	}
	dir := filepath.Join(t.env.DataDir, "art", app)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return "", writeFileAtomic(filepath.Join(dir, "custom_back"+strconv.FormatInt(time.Now().UnixMilli(), 10)+ext), b)
}

// wallRemove: POST /api/walls/remove?app=<id>&c=<file>, only for what was added by hand.
func (t *Tracker) wallRemove(r *http.Request) (string, error) {
	app := r.URL.Query().Get("app")
	if !reApp.MatchString(app) || isRemote(r) {
		return "", errors.New(T("app không hợp lệ"))
	}
	for _, p := range t.customWalls(app) {
		if filepath.Base(p) == r.URL.Query().Get("c") {
			return "", os.Remove(p)
		}
	}
	return "", nil
}
