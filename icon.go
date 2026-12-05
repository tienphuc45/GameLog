package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
)

// drawIcon paints the GameLog mark (crossed swords on an oxblood tile) at n×n pixels.
func drawIcon(n int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	k := float64(n) / 32
	type seg struct{ x1, y1, x2, y2, w float64 }
	segs := []seg{{7, 7, 22, 22, 1.6}, {25, 7, 10, 22, 1.6}, {19, 25, 25, 19, 1.4}, {7, 19, 13, 25, 1.4}, {22, 22, 26, 26, 1.8}, {10, 22, 6, 26, 1.8}}
	dist := func(x, y float64, s seg) float64 {
		dx, dy := s.x2-s.x1, s.y2-s.y1
		t := ((x-s.x1)*dx + (y-s.y1)*dy) / (dx*dx + dy*dy)
		t = math.Max(0, math.Min(1, t))
		return math.Hypot(x-(s.x1+t*dx), y-(s.y1+t*dy))
	}
	const ss = 4 // supersampling for smooth edges at large sizes
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			var tile, blade float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					fx := (float64(x) + (float64(sx)+0.5)/ss) / k
					fy := (float64(y) + (float64(sy)+0.5)/ss) / k
					r := 6.0
					cx, cy := math.Max(r, math.Min(32-r, fx)), math.Max(r, math.Min(32-r, fy))
					if math.Hypot(fx-cx, fy-cy) > r {
						continue
					}
					tile++
					for _, s := range segs {
						if dist(fx, fy, s) <= s.w {
							blade++
							break
						}
					}
				}
			}
			if tile == 0 {
				continue
			}
			f := blade / tile
			mix := func(a, b float64) uint8 { return uint8(a + (b-a)*f) }
			img.SetNRGBA(x, y, color.NRGBA{mix(0x3a, 0xfc), mix(0x0e, 0xf0), mix(0x16, 0xf2), uint8(255 * tile / ss / ss)})
		}
	}
	return img
}

// iconPNG is the mark as a PNG (window and taskbar icon of the app window).
func iconPNG(n int) []byte {
	var b bytes.Buffer
	_ = png.Encode(&b, drawIcon(n))
	return b.Bytes()
}

// makeIcon builds a multi-size .ico (16–256 px) for the tray, the desktop shortcut and the app window.
func makeIcon() []byte {
	sizes := []int{16, 24, 32, 48, 64, 256}
	var images [][]byte
	for _, n := range sizes {
		if n >= 256 {
			images = append(images, iconPNG(n)) // Vista+ icons hold PNG for the big size
			continue
		}
		im := drawIcon(n)
		px := make([]byte, n*n*4)
		for y := 0; y < n; y++ {
			for x := 0; x < n; x++ {
				c := im.NRGBAAt(x, y)
				i := ((n-1-y)*n + x) * 4 // bottom-up BGRA
				px[i], px[i+1], px[i+2], px[i+3] = c.B, c.G, c.R, c.A
			}
		}
		maskRow := ((n + 31) / 32) * 4
		mask := make([]byte, maskRow*n)
		hdr := make([]byte, 40)
		binary.LittleEndian.PutUint32(hdr[0:], 40)
		binary.LittleEndian.PutUint32(hdr[4:], uint32(n))
		binary.LittleEndian.PutUint32(hdr[8:], uint32(n*2))
		binary.LittleEndian.PutUint16(hdr[12:], 1)
		binary.LittleEndian.PutUint16(hdr[14:], 32)
		binary.LittleEndian.PutUint32(hdr[20:], uint32(len(px)+len(mask)))
		images = append(images, append(append(hdr, px...), mask...))
	}
	head := make([]byte, 6+16*len(sizes))
	binary.LittleEndian.PutUint16(head[2:], 1)
	binary.LittleEndian.PutUint16(head[4:], uint16(len(sizes)))
	off := len(head)
	for i, n := range sizes {
		e := head[6+16*i:]
		if n < 256 {
			e[0], e[1] = byte(n), byte(n)
		} // 0 means 256
		binary.LittleEndian.PutUint16(e[4:], 1)
		binary.LittleEndian.PutUint16(e[6:], 32)
		binary.LittleEndian.PutUint32(e[8:], uint32(len(images[i])))
		binary.LittleEndian.PutUint32(e[12:], uint32(off))
		off += len(images[i])
	}
	out := head
	for _, im := range images {
		out = append(out, im...)
	}
	return out
}

func replaceAll(s, old, new string) string {
	return string(bytes.ReplaceAll([]byte(s), []byte(old), []byte(new)))
}
