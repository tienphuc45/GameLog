package main

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/draw"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Icons of the League client itself (gold, minions, objectives, positions, ranks, augments) from CommunityDragon,
// the community's mirror of the client's files. Each is fetched once and kept on this PC; none is part of GameLog.

var cdBase = "https://raw.communitydragon.org/latest/"

const (
	cdHist = "plugins/rcp-fe-lol-match-history/global/default/"
	cdStat = "plugins/rcp-fe-lol-static-assets/global/default/"
	cdData = "plugins/rcp-be-lol-game-data/global/"
	cdLoad = "game/assets/ux/loadingscreen/loadingscreen_frames_atlas"
)

// uiIcon: a file and the part of it to use, as shares of its width and height (left, top, right, bottom). Several
// icons share one file in the client, and the rank emblems have a wide empty frame.
type uiIcon struct {
	path string
	part [4]float64
	w    int  // widest it is kept, 256 when 0
	up   bool // too small for a big screen: kept enlarged (upscale.go)
}

func seventh(n float64) [4]float64 { return [4]float64{0, n / 7, 1, (n + 1) / 7} }

var lolUI = map[string]uiIcon{
	"gold": {path: cdHist + "icon_gold.png", part: [4]float64{0, 0, 1, .5}}, "minions": {path: cdHist + "icon_minions.png", part: [4]float64{0, 0, 1, .5}},
	"tower": {path: cdHist + "right_icons_grub.png", part: seventh(0)}, "inhibitor": {path: cdHist + "right_icons_grub.png", part: seventh(1)},
	"baron": {path: cdHist + "right_icons_grub.png", part: seventh(2)}, "dragon": {path: cdHist + "right_icons_grub.png", part: seventh(3)},
	"riftHerald": {path: cdHist + "right_icons_grub.png", part: seventh(4)}, "horde": {path: cdHist + "right_icons_grub.png", part: seventh(6)},
	"TOP": {path: cdStat + "svg/position-top.svg"}, "JUNGLE": {path: cdStat + "svg/position-jungle.svg"}, "MIDDLE": {path: cdStat + "svg/position-middle.svg"},
	"BOTTOM": {path: cdStat + "svg/position-bottom.svg"}, "UTILITY": {path: cdStat + "svg/position-utility.svg"},
}

// The pictures of the in-game pings (by the name Riot's match data uses) and of the challenge tokens that match the
// skillshot tiles. Danger and retreat share the red warning sign, command and basic the
// blue one. The ids have no dash, /api/lol/img refuses one.
var lolPingArt = map[string]string{"enemyMissing": "mia_new", "onMyWay": "on_my_way_new", "danger": "retreat", "getBack": "caution", "assistMe": "assist",
	"allIn": "all_in", "push": "push", "hold": "hold", "enemyVision": "area_is_warded_small_red_new", "needVision": "need_ward", "visionCleared": "cleared",
	"command": "ping", "basic": "ping", "bait": "bait", "retreat": "retreat"}

var lolTokenArt = map[string]int{"chskillshot": 101201, "chdodge": 101202, "chcc": 402502, "chsolo": 203301, "chsnowball": 101203, "choutnumbered": 203302}

func init() {
	for k, f := range lolPingArt {
		lolUI["ping"+k] = uiIcon{path: "game/assets/ux/minimap/pings/" + f + ".png"}
	}
	for k, n := range lolTokenArt {
		lolUI[k] = uiIcon{path: cdData + "default/assets/challenges/config/" + strconv.Itoa(n) + "/tokens/gold.png"}
	}
	for i := 1; i <= 21; i++ { // the borders that come with the summoner level
		n := strconv.Itoa(i)
		lolUI["ring"+n] = uiIcon{path: cdStat + "images/uikit/themed-borders/theme-" + n + "-border.png", part: [4]float64{0, 0, 1, 1}, w: 512}
	}
	// The ranked frames of the loading screen, two on each sheet of 1024 by 1024: sheet, then left, top, right, bottom
	// (web/frames.js has the measures of the pieces).
	for r, f := range map[string][5]float64{
		"iron": {7, 22, 32, 434, 770}, "bronze": {7, 472, 29, 880, 769}, "silver": {8, 24, 28, 432, 769}, "gold": {8, 483, 28, 891, 770},
		"platinum": {12, 38, 35, 460, 779}, "emerald": {12, 498, 35, 920, 780}, "diamond": {9, 484, 24, 910, 769},
		"master": {10, 9, 26, 447, 769}, "grandmaster": {10, 481, 23, 919, 769}, "challenger": {11, 18, 23, 464, 782},
	} {
		lolUI["frame"+r] = uiIcon{path: cdLoad + strconv.Itoa(int(f[0])) + ".png", part: [4]float64{f[1] / 1024, f[2] / 1024, f[3] / 1024, f[4] / 1024}, w: 1024, up: true}
	}
	for _, r := range []string{"iron", "bronze", "silver", "gold", "platinum", "emerald", "diamond", "master", "grandmaster", "challenger"} {
		lolUI["rank"+r] = uiIcon{path: cdStat + "images/ranked-emblem/emblem-" + r + ".png", part: [4]float64{.36, .28, .64, .68}, w: 440}
		lolUI["wing"+r] = uiIcon{path: cdStat + "images/ranked-emblem/wings/wings_" + r + ".png", part: [4]float64{0, 0, 1, 1}, w: 760}
	}
}

// cutPicture keeps one part of a picture, scaled down to a width, or enlarged.
func cutPicture(b []byte, ic uiIcon) []byte {
	part, widest := ic.part, ic.w
	if widest == 0 {
		widest = 256
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	r := img.Bounds()
	w, h := float64(r.Dx()), float64(r.Dy())
	box := image.Rect(0, 0, int(w*(part[2]-part[0])+.5), int(h*(part[3]-part[1])+.5))
	out := image.NewNRGBA(box)
	draw.Draw(out, box, img, image.Pt(r.Min.X+int(w*part[0]+.5), r.Min.Y+int(h*part[1]+.5)), draw.Src)
	if box.Dx() > widest {
		out = shrink(out, widest)
	}
	if ic.up {
		out = sharpen(sharpen(twice(twice(out)), 7, .5), 2.4, 1.1)
	}
	var buf bytes.Buffer
	if png.Encode(&buf, out) != nil {
		return nil
	}
	return buf.Bytes()
}

type lolAug struct {
	Name string `json:"name"`
	Rare string `json:"rare,omitempty"` // silver, gold, prismatic
	Icon string `json:"icon,omitempty"` // path at CommunityDragon
}

var augMu sync.Mutex
var augList = map[string]map[string]lolAug{} // language -> number -> augment
var augTried = map[string]time.Time{}

// lolAugments are the names of the augments (Arena and ARAM: Mayhem share one list).
func (t *Tracker) lolAugments(lg string) map[string]lolAug {
	augMu.Lock()
	defer augMu.Unlock()
	file := filepath.Join(t.lol.dir, "augments_"+lg+".json")
	if augList[lg] == nil {
		if b, err := os.ReadFile(file); err == nil {
			var x map[string]lolAug
			if json.Unmarshal(b, &x) == nil {
				augList[lg] = mendAugs(x, nil)
			}
		}
	}
	if augList[lg] != nil && time.Since(modTime(file)) < 7*24*time.Hour || time.Since(augTried[lg]) < time.Hour || !t.online() {
		return augList[lg]
	}
	augTried[lg] = time.Now()
	loc := map[string]string{"vi": "vi_vn", "de": "de_de"}[lg]
	if loc == "" {
		loc = "default"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	a, err := fetchURL(ctx, cdBase+cdData+loc+"/v1/cherry-augments.json", nil, 12<<20)
	if (err != nil || a.Code != 200) && loc != "default" {
		a, err = fetchURL(ctx, cdBase+cdData+"default/v1/cherry-augments.json", nil, 12<<20)
	}
	if err != nil || a.Code != 200 {
		return augList[lg]
	}
	if x := parseAugments(a.Body); len(x) > 0 {
		for _, v := range x {
			if v.Name == "" && loc != "default" { // not translated: the English name, when there is one
				if en, err := fetchURL(ctx, cdBase+cdData+"default/v1/cherry-augments.json", nil, 12<<20); err == nil && en.Code == 200 {
					x = mendAugs(x, parseAugments(en.Body))
				}
				break
			}
		}
		x = mendAugs(x, nil)
		augList[lg] = x
		if b, err := json.Marshal(x); err == nil {
			_ = os.MkdirAll(t.lol.dir, 0o755)
			_ = writeFileAtomic(file, b)
		}
	}
	return augList[lg]
}

// mendAugs gives every augment a name (a few have none in the client: then English, then the picture's) and puts
// the paths of lists kept by earlier versions right.
func mendAugs(x, en map[string]lolAug) map[string]lolAug {
	for k, v := range x {
		if strings.HasPrefix(v.Icon, "rcp-") {
			v.Icon = "plugins/" + v.Icon
		}
		if v.Name = strings.TrimSpace(v.Name); v.Name == "" {
			v.Name = en[k].Name
		}
		if v.Name == "" && en == nil {
			n := strings.TrimSuffix(filepath.Base(v.Icon), ".png")
			for _, cut := range []string{"_small", "_large", ".cherry"} {
				n = strings.TrimSuffix(n, cut)
			}
			if n != "" && n != "." {
				n = strings.ReplaceAll(n, "_", " ")
				v.Name = strings.ToUpper(n[:1]) + n[1:]
			}
		}
		x[k] = v
	}
	return x
}

func parseAugments(b []byte) map[string]lolAug {
	var xs []struct {
		ID     int    `json:"id"`
		Name   string `json:"nameTRA"`
		Icon   string `json:"augmentSmallIconPath"`
		Rarity string `json:"rarity"`
	}
	if json.Unmarshal(b, &xs) != nil {
		return nil
	}
	out := map[string]lolAug{}
	for _, x := range xs {
		if x.ID <= 0 {
			continue
		}
		p := ""
		if rest, ok := strings.CutPrefix(strings.ToLower(x.Icon), "/lol-game-data/assets/"); ok && !strings.Contains(rest, "..") && strings.HasSuffix(rest, ".png") {
			p = cdData + "default/" + rest
		}
		out[strconv.Itoa(x.ID)] = lolAug{Name: strings.TrimSpace(x.Name), Rare: strings.ToLower(strings.TrimPrefix(x.Rarity, "k")), Icon: p}
	}
	return out
}

// lolUIImage: /api/lol/img?k=ui&id=gold and ?k=aug&id=1205
func (t *Tracker) lolUIImage(w http.ResponseWriter, r *http.Request, k, id string) {
	ic := lolUI[id]
	if k == "aug" {
		ic = uiIcon{path: t.lolAugments(lang())[id].Icon}
	}
	path := ic.path
	if path == "" {
		w.Header().Set("Cache-Control", "max-age=300")
		http.NotFound(w, r)
		return
	}
	kept := map[bool]string{true: "_2"}[ic.w > 0]
	if ic.up {
		kept = "_x4"
	}
	file := filepath.Join(t.lol.dir, "img", k+"_"+id+kept+filepath.Ext(path))
	if !fileExists(file) {
		if !t.online() {
			http.NotFound(w, r)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		artGate <- struct{}{}
		a, err := fetchURL(ctx, cdBase+path, nil, 8<<20)
		<-artGate
		if err == nil && a.Code == 200 && ic.part[2] > 0 {
			a.Body = cutPicture(a.Body, ic)
		}
		if err != nil || a.Code != 200 || len(a.Body) < 60 || !mediaFile(file, a.Body) {
			w.Header().Set("Cache-Control", "max-age=300")
			http.NotFound(w, r)
			return
		}
		_ = os.MkdirAll(filepath.Dir(file), 0o755)
		_ = writeFileAtomic(file, a.Body)
	}
	w.Header().Set("Cache-Control", "max-age=604800")
	if filepath.Ext(file) == ".svg" { // never run as a page
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	}
	http.ServeFile(w, r, file)
}
