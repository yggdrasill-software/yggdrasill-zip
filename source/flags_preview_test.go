package main

import (
	"image"
	"image/draw"
	"image/png"
	"os"
	"testing"
)

// Lager en oversikt over alle flagg (kjør med FLAGS_PNG=sti).
func TestFlagPreview(t *testing.T) {
	out := os.Getenv("FLAGS_PNG")
	if out == "" {
		t.Skip()
	}
	const w, h = 90, 60
	img := image.NewNRGBA(image.Rect(0, 0, 6*(w+10), 3*(h+10)))
	for i, l := range languages {
		f := RenderFlag(l.Flag, w, h)
		x, y := (i%6)*(w+10), (i/6)*(h+10)
		draw.Draw(img, f.Bounds().Add(image.Pt(x, y)), f, image.Point{}, draw.Src)
	}
	fh, _ := os.Create(out)
	png.Encode(fh, img)
	fh.Close()
}
