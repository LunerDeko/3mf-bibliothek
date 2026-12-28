package main

import (
	"image"
	"image/color"
	"testing"
)

func paint(img *image.RGBA, r image.Rectangle, c uint32) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			img.Set(x, y, color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255})
		}
	}
}

func TestImageColors(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1000, 600))
	paint(img, img.Bounds(), 0x101418)
	paint(img, image.Rect(0, 0, 180, 600), 0x1A2026)
	paint(img, image.Rect(220, 80, 620, 500), 0x242C34)
	paint(img, image.Rect(240, 100, 600, 300), 0x3A4652)
	paint(img, image.Rect(220, 20, 340, 60), 0xE0B050)
	paint(img, image.Rect(400, 20, 460, 40), 0xF0F0F0)
	got, added, ok := imageColors(img)
	want := map[int]uint32{cBack: 0x101418, cSide: 0x1A2026, cCard: 0x242C34, cPreview: 0x3A4652, cAccent: 0xE0B050, cText: 0xF0F0F0}
	for i, c := range want {
		if !ok || got[i] != c || added[i] {
			t.Errorf("%s: %06X ergänzt=%v, erwartet %06X", colorInfo[i].label, got[i], added[i], c)
		}
	}
	if !added[cDelete] || !added[cHover] || !added[cHidden] {
		t.Error("fehlende Farben nicht markiert")
	}
}

func TestImageColorsPlain(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	paint(img, img.Bounds(), 0xFAFAFA)
	got, added, ok := imageColors(img)
	if !ok || got[cBack] != 0xFAFAFA || !added[cText] || !added[cCard] || contrast(got[cText], got[cBack]) < 7 {
		t.Fatal(got, added)
	}
	if _, _, ok := imageColors(image.NewRGBA(image.Rect(0, 0, 5, 5))); ok { // ganz durchsichtig
		t.Fatal("leer")
	}
}

func TestReadablePreview(t *testing.T) {
	for _, c := range []uint32{0x000000, 0x2B2A38, 0xFFFFFF} {
		got := readablePreview(c)
		if l := luminance(got); got == c || l < darkestPreview-0.005 || l > lightestPreview+0.005 {
			t.Errorf("%06X -> %06X (%f)", c, got, l)
		}
		t.Logf("%06X -> %06X", c, got)
	}
	if readablePreview(0x334951) != 0x334951 { // Vorschau von "Modern" bleibt
		t.Error("Modern geändert")
	}
}
