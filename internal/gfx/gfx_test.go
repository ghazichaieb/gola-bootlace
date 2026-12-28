package gfx

import (
	"bytes"
	"image/color"
	"image/png"
	"testing"
)

func TestBackground(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(Background()))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != Width || b.Dy() != Height {
		t.Fatalf("size %v", b)
	}
	if len(Background()) > 400<<10 {
		t.Fatalf("the picture is %d bytes: too much to fetch at every boot", len(Background()))
	}
}

// The logo on the picture is in Gola Red, like the rule under it: no pixel keeps the paler red the logo had before.
func TestLogoRed(t *testing.T) {
	logo, err := png.Decode(bytes.NewReader(logoPNG))
	if err != nil {
		t.Fatal(err)
	}
	count := map[color.NRGBA]int{}
	for y := logo.Bounds().Min.Y; y < logo.Bounds().Max.Y; y++ {
		for x := logo.Bounds().Min.X; x < logo.Bounds().Max.X; x++ {
			count[color.NRGBAModel.Convert(logo.At(x, y)).(color.NRGBA)]++
		}
	}
	if n := count[color.NRGBA{0xc1, 0x00, 0x16, 0xff}]; n < 10000 {
		t.Errorf("only %d pixels of the logo are in Gola Red", n)
	}
	if n := count[color.NRGBA{0xbf, 0x21, 0x26, 0xff}]; n != 0 {
		t.Errorf("%d pixels of the logo are still in the old red", n)
	}
}
