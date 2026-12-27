// STL-Vorschauen (eigener Arbeiter mit Zwischenspeicher), Umschalter und Schild.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
)

var stlQueue = make(chan job, 64)

// stlLoader läuft getrennt, damit große STL-Dateien die 3MF-Bilder nicht aufhalten.
func stlLoader() {
	for j := range stlQueue {
		t := &thumb{}
		func() {
			defer func() { _ = recover() }()
			sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%06x|%d|hell", j.file.Path, j.file.Modified, j.tint, imageSize)))
			cache := filepath.Join(dataDir(), "stl_images", hex.EncodeToString(sum[:16])+".png")
			var img image.Image
			if data, err := os.ReadFile(cache); err == nil {
				img, _ = png.Decode(bytes.NewReader(data))
			}
			if img == nil {
				if img = stlImage(j.file.Path, imageSize*2, j.tint); img == nil {
					return
				}
				img = shrink(img, imageSize)
				var out bytes.Buffer
				if png.Encode(&out, img) == nil && os.MkdirAll(filepath.Dir(cache), 0o755) == nil {
					_ = os.WriteFile(cache, out.Bytes(), 0o600)
				}
			}
			t.pixels = render(img, imageSize, j.bg)
		}()
		mu.Lock()
		thumbs[j.key] = t
		mu.Unlock()
		postMessage.Call(window, wmThumb, 0, 0)
	}
}

func typeButton(i int) rect {
	l := int(sortButton().R) + px(8) + i*px(58)
	return rc(l, px(16), l+px(54), px(52))
}

func drawTypeButtons(dc uintptr) {
	if shop || config.NoSTL {
		return
	}
	for i, label := range []string{"Alle", "3MF", "STL"} {
		if config.TypeFilter == i {
			button(dc, typeButton(i), label)
		} else {
			greyButton(dc, typeButton(i), label, fontBold)
		}
	}
}

func clickTypeButtons(x, y int) bool {
	if shop || config.NoSTL {
		return false
	}
	for i := 0; i < 3; i++ {
		if inside(x, y, typeButton(i)) {
			config.TypeFilter, scroll = i, 0
			store()
			filter()
			return true
		}
	}
	return false
}

// drawBadge: kleines Schild oben links auf der Vorschau.
func drawBadge(dc uintptr, name string, x, y int) {
	label, color := "3MF", theme[cAccent]
	if isSTL(name) {
		label, color = "STL", theme[cExternal]
	}
	r := rc(x+px(6), y+px(6), x+px(46), y+px(24))
	box(dc, r, ref(color))
	text(dc, label, r, fontBold, on(color), centered)
}

func toggleSTL() {
	config.NoSTL = !config.NoSTL
	if config.NoSTL {
		config.TypeFilter = typeAll
	}
	scroll = 0
	store()
	placeSearch()
	rescan()
	repaint()
	invalidate.Call(prefsWindow, 0, 0)
}

// thumbKey: Schlüssel des Vorschaubilds im Speicher.
func thumbKey(f File) string {
	k := fmt.Sprintf("%s|%d|%06x", f.Path, f.Modified, theme[cPreview])
	if isSTL(f.Name) {
		k += fmt.Sprintf("|%06x", theme[cSTL])
	}
	return k
}
