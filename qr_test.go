package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestQRCode(t *testing.T) {
	// Bekanntes Beispiel für die Reed-Solomon-Prüfwörter (Version 1-M, "HELLO WORLD").
	data := []byte{32, 91, 11, 120, 209, 114, 220, 77, 67, 64, 236, 17, 236, 17, 236, 17}
	want := []byte{196, 35, 39, 119, 235, 215, 231, 226, 93, 23}
	if got := qrParity(data, 10); string(got) != string(want) {
		t.Fatalf("Prüfwörter %v", got)
	}
	if len(qrCode("3MF-ORT:Kiste 1")) != 21+4 {
		t.Fatalf("Größe %d", len(qrCode("3MF-ORT:Kiste 1")))
	}
	if qrCode(strings.Repeat("x", 300)) != nil {
		t.Fatal("zu langer Text")
	}
	var s Stock
	s.Places = []string{"Kiste <1>", "AMS 2 Pro 1"}
	sheet := qrSheet(&s, s.places())
	if strings.Count(sheet, "<svg") != 2 || !strings.Contains(sheet, "Kiste &lt;1&gt;") {
		t.Fatal("Blatt")
	}
	// Die Kennung bleibt beim Umbenennen und beim Wechsel der Art.
	id := s.placeID("Kiste <1>")
	s.renamePlace("Kiste <1>", "Regal")
	s.setInfo("Regal", PlaceInfo{Kind: kindPrinter, Units: []Unit{{Slots: 4}}})
	if len(id) != 16 || s.placeID("Regal") != id || s.placeID("AMS 2 Pro 1") == id || !s.isPrinter("AMS 2 Pro 1") {
		t.Fatal("Kennung")
	}
	// Zum Gegenlesen mit einem fremden Decoder: QR_DIR=/tmp/x go test -run QRCode
	if dir := os.Getenv("QR_DIR"); dir != "" {
		for n := 1; n <= 205; n += 3 {
			text := qrPrefix + strings.Repeat("Küste7 ", 40)[:n]
			code := qrCode(text)
			side := (len(code) + 8) * 6
			img := image.NewGray(image.Rect(0, 0, side, side))
			for y := range side {
				for x := range side {
					cx, cy := x/6-4, y/6-4
					v := uint8(255)
					if cx >= 0 && cy >= 0 && cx < len(code) && cy < len(code) && code[cy][cx] {
						v = 0
					}
					img.SetGray(x, y, color.Gray{Y: v})
				}
			}
			name := dir + "/" + strings.Repeat("0", 3-len(strconv.Itoa(n))) + strconv.Itoa(n)
			f, _ := os.Create(name + ".png")
			png.Encode(f, img)
			f.Close()
			os.WriteFile(name+".txt", []byte(text), 0o600)
		}
	}
}
