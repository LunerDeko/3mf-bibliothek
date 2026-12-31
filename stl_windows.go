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
	return rc(l, toolTop(), l+px(54), toolBottom())
}

// typeEnd: rechter Rand des Umschalters; ohne Knöpfe der des Sortierknopfs.
func typeEnd() int {
	if n := len(typeChoices(config)); n > 0 {
		return int(typeButton(n - 1).R)
	}
	return int(sortButton().R)
}

func drawTypeButtons(dc uintptr) {
	if shop {
		drawProfileFilters(dc)
		return
	}
	for i, t := range typeChoices(config) {
		if config.TypeFilter == t {
			button(dc, typeButton(i), typeNames[t])
		} else {
			greyButton(dc, typeButton(i), typeNames[t], fontBold)
		}
	}
}

func clickTypeButtons(x, y int) bool {
	if shop {
		return clickProfileFilters(x, y)
	}
	for i, t := range typeChoices(config) {
		if inside(x, y, typeButton(i)) {
			config.TypeFilter, scroll = t, 0
			store()
			filter()
			return true
		}
	}
	return false
}

// drawBadge: kleines Schild oben links auf der Vorschau.
// joined: zur 3MF gehört eine GCODE-Datei, dann steht ein zweites Schild daneben.
func drawBadge(dc uintptr, name string, x, y int, joined bool) {
	color := theme[cBadge3MF]
	kind := fileType(name)
	switch kind {
	case typeSTL:
		color = theme[cBadgeSTL]
	case typeSTEP:
		color = theme[cStep]
	}
	badge := func(r rect, label string, color uint32) {
		roundBox(dc, r, ref(color), px(6))
		text(dc, label, r, fontBold, on(color), centered)
	}
	r := rc(x+px(6), y+px(6), x+px(50), y+px(24))
	gcode := rc(x+px(6), y+px(6), x+px(62), y+px(24))
	switch {
	case isGcode(name):
		badge(gcode, typeNames[typeGcode], theme[cGcode])
		return
	case joined:
		badge(rc(x+px(54), y+px(6), x+px(110), y+px(24)), typeNames[typeGcode], theme[cGcode])
	}
	badge(r, typeNames[kind], color)
}

// toggleType blendet eine Dateiart ein oder aus; die letzte bleibt stehen.
func toggleType(t int) {
	next := config
	switch t {
	case type3MF:
		next.No3MF = !next.No3MF
	case typeSTL:
		next.NoSTL = !next.NoSTL
	case typeSTEP:
		next.ShowSTEP = !next.ShowSTEP
	}
	if next.No3MF && next.NoSTL && !next.ShowSTEP {
		return
	}
	cleanTypes(&next)
	config = next
	if config.NoSTL && picking {
		stopPicking()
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
