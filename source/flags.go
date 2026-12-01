package main

// Små flagg til språkvelgeren, tegnet med kode (ingen bildefiler).
// Hvert flagg er en funksjon som gir fargen i et punkt (x, y) på et lerret
// som er 1,5 bredt og 1 høyt. RenderFlag glatter kantene ved å ta snitt av
// 4×4 punkter per piksel.

import (
	"image"
	"image/color"
	"math"
)

type rgb struct{ r, g, b float64 }

func hex(v uint32) rgb {
	return rgb{float64(v >> 16 & 0xff), float64(v >> 8 & 0xff), float64(v & 0xff)}
}

const flagW = 1.5

var (
	white = hex(0xFFFFFF)
	black = hex(0x000000)
)

func hstripes(cols ...rgb) func(x, y float64) rgb {
	return func(x, y float64) rgb {
		i := int(y * float64(len(cols)))
		return cols[min(max(i, 0), len(cols)-1)]
	}
}

func vstripes(cols ...rgb) func(x, y float64) rgb {
	return func(x, y float64) rgb {
		i := int(x / flagW * float64(len(cols)))
		return cols[min(max(i, 0), len(cols)-1)]
	}
}

// nordic: kors i et rutenett på W×H enheter. Korset går fra x0 til x1 og y0 til y1.
func nordic(W, H float64, bg rgb, crosses ...struct {
	c              rgb
	x0, x1, y0, y1 float64
}) func(x, y float64) rgb {
	return func(x, y float64) rgb {
		u, v := x/flagW*W, y*H
		col := bg
		for _, k := range crosses {
			if (u >= k.x0 && u < k.x1) || (v >= k.y0 && v < k.y1) {
				col = k.c
			}
		}
		return col
	}
}

type cross = struct {
	c              rgb
	x0, x1, y0, y1 float64
}

func inCircle(x, y, cx, cy, r float64) bool { return math.Hypot(x-cx, y-cy) <= r }

// inStar: femtakket stjerne med sentrum (cx, cy), radius r, første spiss i vinkel rot.
func inStar(x, y, cx, cy, r, rot float64) bool {
	var px, py [10]float64
	for i := 0; i < 10; i++ {
		rr := r
		if i%2 == 1 {
			rr = r * 0.382
		}
		a := rot + float64(i)*math.Pi/5
		px[i], py[i] = cx+rr*math.Cos(a), cy+rr*math.Sin(a)
	}
	in := false
	for i, j := 0, 9; i < 10; j, i = i, i+1 {
		if (py[i] > y) != (py[j] > y) && x < (px[j]-px[i])*(y-py[i])/(py[j]-py[i])+px[i] {
			in = !in
		}
	}
	return in
}

const up = -math.Pi / 2

var flagPainters = map[string]func(x, y float64) rgb{
	"gb": func(x, y float64) rgb {
		u, v := x/flagW*60, y*30
		blue, red := hex(0x012169), hex(0xC8102E)
		d1 := math.Abs(30*u-60*v) / math.Hypot(30, 60)
		d2 := math.Abs(30*u+60*v-1800) / math.Hypot(30, 60)
		col := blue
		if d1 < 3 || d2 < 3 {
			col = white
		}
		if d1 < 1 || d2 < 1 {
			col = red
		}
		if math.Abs(u-30) < 5 || math.Abs(v-15) < 5 {
			col = white
		}
		if math.Abs(u-30) < 3 || math.Abs(v-15) < 3 {
			col = red
		}
		return col
	},
	"dk": nordic(37, 28, hex(0xC8102E), cross{white, 12, 16, 12, 16}),
	"no": nordic(22, 16, hex(0xBA0C2F), cross{white, 6, 10, 6, 10}, cross{hex(0x00205B), 7, 9, 7, 9}),
	"se": nordic(16, 10, hex(0x006AA7), cross{hex(0xFECC00), 5, 7, 4, 6}),
	"fi": nordic(18, 11, white, cross{hex(0x002F6C), 5, 8, 4, 7}),
	"de": hstripes(black, hex(0xDD0000), hex(0xFFCE00)),
	"nl": hstripes(hex(0xAE1C28), white, hex(0x21468B)),
	"pl": hstripes(white, hex(0xDC143C)),
	"ru": hstripes(white, hex(0x0039A6), hex(0xD52B1E)),
	"ua": hstripes(hex(0x0057B7), hex(0xFFD700)),
	"fr": vstripes(hex(0x002654), white, hex(0xCE1126)),
	"it": vstripes(hex(0x009246), white, hex(0xCE2B37)),
	"es": func(x, y float64) rgb {
		if y < 0.25 || y >= 0.75 {
			return hex(0xAA151B)
		}
		return hex(0xF1BF00)
	},
	"br": func(x, y float64) rgb {
		if inCircle(x, y, flagW/2, 0.5, 0.21) {
			return hex(0x002776)
		}
		if math.Abs(x-flagW/2)/0.62+math.Abs(y-0.5)/0.4 <= 1 {
			return hex(0xFEDF00)
		}
		return hex(0x009739)
	},
	"tr": func(x, y float64) rgb {
		red := hex(0xE30A17)
		if inCircle(x, y, 0.5, 0.5, 0.25) && !inCircle(x, y, 0.5625, 0.5, 0.2) {
			return white
		}
		if inStar(x, y, 0.79, 0.5, 0.125, math.Pi) {
			return white
		}
		return red
	},
	"cn": func(x, y float64) rgb {
		yel := hex(0xFFDE00)
		if inStar(x, y, 0.25, 0.25, 0.15, up) {
			return yel
		}
		for _, p := range [][2]float64{{10, 2}, {12, 4}, {12, 7}, {10, 9}} {
			if inStar(x, y, p[0]/20, p[1]/20, 0.05, up) {
				return yel
			}
		}
		return hex(0xEE1C25)
	},
	"jp": func(x, y float64) rgb {
		if inCircle(x, y, flagW/2, 0.5, 0.3) {
			return hex(0xBC002D)
		}
		return white
	},
	"kr": func(x, y float64) rgb {
		cx, cy, r := flagW/2, 0.5, 0.25
		red, blue := hex(0xCD2E3A), hex(0x0047A0)
		if inCircle(x, y, cx, cy, r) {
			// Taegeuk: rød øverst, blå nederst, med to små halvsirkler.
			if inCircle(x, y, cx-r/2, cy, r/2) {
				return red
			}
			if inCircle(x, y, cx+r/2, cy, r/2) {
				return blue
			}
			if y < cy {
				return red
			}
			return blue
		}
		// Fire trigrammer (forenklet til tre streker hver) i hjørnene.
		for _, c := range [][3]float64{{0.33, 0.22, 1}, {1.17, 0.22, -1}, {0.33, 0.78, -1}, {1.17, 0.78, 1}} {
			a := math.Atan(1/1.5) * c[2]
			dx, dy := x-c[0], y-c[1]
			u := dx*math.Cos(a) + dy*math.Sin(a)  // langs streken... (vinkelrett på diagonalen)
			v := -dx*math.Sin(a) + dy*math.Cos(a) // tvers
			if math.Abs(v) < 0.1 && math.Abs(u) < 0.085 {
				k := math.Mod(u+0.085, 0.06)
				if k < 0.035 {
					return black
				}
			}
		}
		return white
	},
}

// RenderFlag tegner flagget i w×h piksler.
func RenderFlag(code string, w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	paint, ok := flagPainters[code]
	if !ok {
		return img
	}
	const ss = 4
	for py := 0; py < h; py++ {
		for px := 0; px < w; px++ {
			var r, g, b float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					x := (float64(px) + (float64(sx)+0.5)/ss) / float64(w) * flagW
					y := (float64(py) + (float64(sy)+0.5)/ss) / float64(h)
					c := paint(x, y)
					r, g, b = r+c.r, g+c.g, b+c.b
				}
			}
			n := float64(ss * ss)
			img.SetNRGBA(px, py, color.NRGBA{uint8(r/n + 0.5), uint8(g/n + 0.5), uint8(b/n + 0.5), 255})
		}
	}
	return img
}
