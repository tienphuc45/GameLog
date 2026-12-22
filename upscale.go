package main

import (
	_ "embed"
	"encoding/binary"
	"image"
	"image/color"
	"math"
	"runtime"
	"sync"
)

// Twice the size with a small neural network, for League's rank frames, which Riot only ships at the size of its
// loading screen (web/frames.js shows them larger). It runs twice, then the edges are sharpened. The network is Anime4K's "Upscale CNN x2 (L)" by bloc97 (MIT licence, see THIRD_PARTY.md); its
// numbers are in upscale.bin. Four layers of 3 by 3 filters: 3 → 8, then both signs of 8 → 8, → 8, → 12, and the
// twelve are the four new pixels of each colour, added to the plainly enlarged picture.

//go:embed upscale.bin
var upscaleBin []byte

var upscaleLayers = [][2]int{{3, 8}, {16, 8}, {16, 8}, {16, 12}} // numbers in, numbers out

func upscaleNet() (w [][]float32, b [][]float32) {
	f := make([]float32, len(upscaleBin)/4)
	for i := range f {
		f[i] = math.Float32frombits(binary.LittleEndian.Uint32(upscaleBin[i*4:]))
	}
	for _, l := range upscaleLayers {
		n := l[0] * l[1] * 9
		w, b = append(w, f[:n]), append(b, f[n:n+l[1]])
		f = f[n+l[1]:]
	}
	return
}

// eachRow runs fn for the rows 0…h-1, shared out over the processor's cores.
func eachRow(h int, fn func(y int)) {
	n := min(runtime.NumCPU(), h)
	var wg sync.WaitGroup
	for k := 0; k < n; k++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for y := h * k / n; y < h*(k+1)/n; y++ {
				fn(y)
			}
		}()
	}
	wg.Wait()
}

// twiceRGB enlarges a picture of w by h points, three numbers from 0 to 1 each.
func twiceRGB(in []float32, w, h int) []float32 {
	ws, bs := upscaleNet()
	x := in
	for li, l := range upscaleLayers {
		ni, no := l[0], l[1]
		half := ni
		if li > 0 {
			half = ni / 2 // stored once, read as max(v,0) and max(-v,0)
		}
		y := make([]float32, w*h*no)
		// weights laid out as [place][in][out], so that the inner loop runs over the outputs
		wt := make([]float32, 9*ni*no)
		for o := 0; o < no; o++ {
			for i := 0; i < ni; i++ {
				for p := 0; p < 9; p++ {
					wt[(p*ni+i)*no+o] = ws[li][(o*ni+i)*9+p]
				}
			}
		}
		src := x
		eachRow(h, func(r int) {
			for c := 0; c < w; c++ {
				out := y[(r*w+c)*no : (r*w+c+1)*no]
				copy(out, bs[li])
				for p := 0; p < 9; p++ {
					rr, cc := min(max(r+p/3-1, 0), h-1), min(max(c+p%3-1, 0), w-1)
					v := src[(rr*w+cc)*half : (rr*w+cc+1)*half]
					for i, a := range v {
						if a == 0 {
							continue
						}
						k := i
						if li > 0 && a < 0 {
							a, k = -a, i+half
						}
						q := wt[(p*ni+k)*no : (p*ni+k+1)*no]
						for o := range out {
							out[o] += a * q[o]
						}
					}
				}
			}
		})
		x = y
	}
	out := make([]float32, w*h*12)
	eachRow(2*h, func(Y int) {
		fy := (float32(Y)+.5)/2 - .5
		y0 := int(math.Floor(float64(fy)))
		ty := fy - float32(y0)
		ya, yb := max(y0, 0), min(y0+1, h-1)
		for X := 0; X < 2*w; X++ {
			fx := (float32(X)+.5)/2 - .5
			x0 := int(math.Floor(float64(fx)))
			tx := fx - float32(x0)
			xa, xb := max(x0, 0), min(x0+1, w-1)
			cell := x[(Y/2*w+X/2)*12:]
			for c := 0; c < 3; c++ {
				top := in[(ya*w+xa)*3+c]*(1-tx) + in[(ya*w+xb)*3+c]*tx
				bot := in[(yb*w+xa)*3+c]*(1-tx) + in[(yb*w+xb)*3+c]*tx
				out[(Y*2*w+X)*3+c] = min(max(top*(1-ty)+bot*ty+cell[c*4+Y%2*2+X%2], 0), 1)
			}
		}
	})
	return out
}

// twice enlarges a picture that may be see-through: laid on black and on white, the difference is how much shows through.
func twice(img *image.NRGBA) *image.NRGBA {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	on := func(bg float32) []float32 {
		f := make([]float32, w*h*3)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				p := img.NRGBAAt(img.Rect.Min.X+x, img.Rect.Min.Y+y)
				a := float32(p.A) / 255
				for c, v := range [3]uint8{p.R, p.G, p.B} {
					f[(y*w+x)*3+c] = float32(v)/255*a + bg*(1-a)
				}
			}
		}
		return twiceRGB(f, w, h)
	}
	k, l := on(0), on(1)
	out := image.NewNRGBA(image.Rect(0, 0, 2*w, 2*h))
	for y := 0; y < 2*h; y++ {
		for x := 0; x < 2*w; x++ {
			i := (y*2*w + x) * 3
			a := 1 - (l[i]-k[i]+l[i+1]-k[i+1]+l[i+2]-k[i+2])/3
			if a < 1.0/255 {
				continue
			}
			a = min(a, 1)
			b := func(v float32) uint8 { return uint8(min(v/a, 1)*255 + .5) }
			out.SetNRGBA(x, y, color.NRGBA{b(k[i]), b(k[i+1]), b(k[i+2]), uint8(a*255 + .5)})
		}
	}
	return out
}

// sharpen lifts what differs from its surroundings: s is how wide those are (the spread of a Gaussian), k how much.
func sharpen(img *image.NRGBA, s, k float64) *image.NRGBA {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	n := int(s*3 + .5)
	g := make([]float32, 2*n+1)
	sum := float32(0)
	for i := range g {
		d := float64(i - n)
		g[i] = float32(math.Exp(-d * d / (2 * s * s)))
		sum += g[i]
	}
	for i := range g {
		g[i] /= sum
	}
	a, b, c := make([]float32, w*h*3), make([]float32, w*h*3), make([]float32, w*h*3) // colours as they show, on black
	eachRow(h, func(y int) {
		for x := 0; x < w; x++ {
			p := img.Pix[y*img.Stride+x*4:]
			for j := 0; j < 3; j++ {
				a[(y*w+x)*3+j] = float32(p[j]) * float32(p[3]) / 255
			}
		}
	})
	blur := func(in, out []float32, dx, dy int) {
		eachRow(h, func(y int) {
			for x := 0; x < w; x++ {
				var v [3]float32
				for i, f := range g {
					q := (min(max(y+(i-n)*dy, 0), h-1)*w + min(max(x+(i-n)*dx, 0), w-1)) * 3
					v[0] += in[q] * f
					v[1] += in[q+1] * f
					v[2] += in[q+2] * f
				}
				copy(out[(y*w+x)*3:], v[:])
			}
		})
	}
	blur(a, b, 1, 0)
	blur(b, c, 0, 1)
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	eachRow(h, func(y int) {
		for x := 0; x < w; x++ {
			al := img.Pix[y*img.Stride+x*4+3]
			if al == 0 {
				continue
			}
			o := out.Pix[y*out.Stride+x*4:]
			for j := 0; j < 3; j++ {
				i := (y*w+x)*3 + j
				o[j] = uint8(min(max((a[i]+(a[i]-c[i])*float32(k))*255/float32(al), 0), 255) + .5)
			}
			o[3] = al
		}
	})
	return out
}
