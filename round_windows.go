// Runde Flächen, Rahmen und Bildecken.
package main

import (
	"syscall"
	"unsafe"
)

var alphaBlend = syscall.NewLazyDLL("msimg32.dll").NewProc("AlphaBlend")

type cornerKey struct {
	r, ring, corner int
	color           uint32 // wie von GDI verwendet (0x00BBGGRR)
	outside         bool
}

var corners = map[cornerKey]uintptr{}

func cornerBitmap(k cornerKey) uintptr {
	if b, ok := corners[k]; ok {
		return b
	}
	if len(corners) > 600 { // viele Farbwechsel: neu beginnen
		for _, b := range corners {
			deleteObject.Call(b)
		}
		clear(corners)
	}
	head := bitmapHeader{Size: 40, Width: int32(k.r), Height: int32(-k.r), Planes: 1, Bits: 32}
	var bits unsafe.Pointer
	b, _, _ := createSection.Call(0, uintptr(unsafe.Pointer(&head)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if b == 0 || bits == nil {
		return 0
	}
	pixels := unsafe.Slice((*byte)(bits), k.r*k.r*4)
	red, green, blue := int(k.color&255), int(k.color>>8&255), int(k.color>>16&255)
	for y := 0; y < k.r; y++ {
		for x := 0; x < k.r; x++ {
			sx, sy := x, y
			if k.corner&1 != 0 {
				sx = k.r - 1 - x
			}
			if k.corner&2 != 0 {
				sy = k.r - 1 - y
			}
			a := int(cornerAlpha(sx, sy, k.r, k.ring, k.outside))
			p := pixels[(y*k.r+x)*4:]
			p[0], p[1], p[2], p[3] = byte(blue*a/255), byte(green*a/255), byte(red*a/255), byte(a)
		}
	}
	corners[k] = b
	return b
}

func drawCorners(dc uintptr, r rect, radius, ring int, color uintptr, outside bool) {
	mem, _, _ := createDC.Call(dc)
	for c := 0; c < 4; c++ {
		b := cornerBitmap(cornerKey{radius, ring, c, uint32(color), outside})
		if b == 0 {
			continue
		}
		x, y := int(r.L), int(r.T)
		if c&1 != 0 {
			x = int(r.R) - radius
		}
		if c&2 != 0 {
			y = int(r.B) - radius
		}
		old, _, _ := selectObject.Call(mem, b)
		alphaBlend.Call(dc, uintptr(x), uintptr(y), uintptr(radius), uintptr(radius), mem, 0, 0, uintptr(radius), uintptr(radius), 0x01FF0000)
		selectObject.Call(mem, old)
	}
	deleteDC.Call(mem)
}

// radiusFor begrenzt die Rundung auf kleine Flächen wie Haken und Abzeichen.
func radiusFor(r rect, radius int) int {
	return max(0, min(radius, int(r.R-r.L)/2, int(r.B-r.T)/2))
}

// roundBox füllt eine Fläche mit runden Ecken.
func roundBox(dc uintptr, r rect, color uintptr, radius int) {
	n := int32(radiusFor(r, radius))
	if n < 2 {
		box(dc, r, color)
		return
	}
	box(dc, rect{r.L + n, r.T, r.R - n, r.B}, color)
	box(dc, rect{r.L, r.T + n, r.L + n, r.B - n}, color)
	box(dc, rect{r.R - n, r.T + n, r.R, r.B - n}, color)
	drawCorners(dc, r, int(n), 0, color, false)
}

// roundFrame zeichnet einen Rahmen mit runden Ecken.
func roundFrame(dc uintptr, r rect, width int32, color uintptr, radius int) {
	n := int32(radiusFor(r, radius))
	if n <= width {
		frame(dc, r, width, color)
		return
	}
	box(dc, rect{r.L + n, r.T, r.R - n, r.T + width}, color)
	box(dc, rect{r.L + n, r.B - width, r.R - n, r.B}, color)
	box(dc, rect{r.L, r.T + n, r.L + width, r.B - n}, color)
	box(dc, rect{r.R - width, r.T + n, r.R, r.B - n}, color)
	drawCorners(dc, r, int(n), int(width), color, false)
}

// cutCorners rundet bereits Gezeichnetes (Vorschaubilder) mit der Farbe dahinter ab.
func cutCorners(dc uintptr, r rect, behind uintptr, radius int) {
	if n := radiusFor(r, radius); n >= 2 {
		drawCorners(dc, r, n, 0, behind, true)
	}
}

func smallRadius() int { return px(8) }
func cardRadius() int  { return px(12) }
