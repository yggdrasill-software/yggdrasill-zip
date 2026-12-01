// Lager ikonet (et lite "verdenstre" på en grønn rund flate) som PNG.
package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

func main() {
	const n = 256
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	set := func(x, y int, c color.NRGBA) {
		if x >= 0 && y >= 0 && x < n && y < n {
			img.SetNRGBA(x, y, c)
		}
	}
	bg := color.NRGBA{0x2e, 0x7d, 0x4f, 255}
	leaf := color.NRGBA{0xc8, 0xe6, 0xc9, 255}
	trunk := color.NRGBA{0xf5, 0xe9, 0xd5, 255}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			// avrundet kvadrat
			dx := math.Max(math.Abs(float64(x)-127.5)-88, 0)
			dy := math.Max(math.Abs(float64(y)-127.5)-88, 0)
			if math.Hypot(dx, dy) <= 36 {
				set(x, y, bg)
			}
			// krone: tre sirkler
			for _, c := range [][3]float64{{128, 96, 58}, {84, 122, 40}, {172, 122, 40}} {
				if math.Hypot(float64(x)-c[0], float64(y)-c[1]) <= c[2] {
					set(x, y, leaf)
				}
			}
			// stamme
			if x >= 116 && x <= 140 && y >= 120 && y <= 206 {
				set(x, y, trunk)
			}
			// glidelås-tenner langs stammen
			if y >= 128 && y <= 200 && (y/10)%2 == 0 && ((x >= 108 && x < 116) || (x > 140 && x <= 148)) {
				set(x, y, trunk)
			}
			// røtter
			if y >= 200 && y <= 212 && x >= 88 && x <= 168 {
				set(x, y, trunk)
			}
		}
	}
	f, _ := os.Create(os.Args[1])
	png.Encode(f, img)
	f.Close()
}
