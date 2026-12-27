// Lange Knopf-Aufschriften laufen beim Draufzeigen seitwärts durch.
package main

import (
	"syscall"
	"time"
	"unsafe"
)

const (
	wmTimer      = 0x0113
	marqueeTimer = 7
)

var (
	setTimer      = user32.NewProc("SetTimer")
	killTimer     = user32.NewProc("KillTimer")
	textExtent    = gdi32.NewProc("GetTextExtentPoint32W")
	saveDC        = gdi32.NewProc("SaveDC")
	restoreDC     = gdi32.NewProc("RestoreDC")
	intersectClip = gdi32.NewProc("IntersectClipRect")

	hoverKey     string // Knopf unter der Maus
	marqueeKey   string // Knopf, dessen Text gerade läuft
	marqueeStart time.Time
	marqueeSeen  bool
)

func textWidth(dc uintptr, s string, f uintptr) int {
	selectObject.Call(dc, f)
	w, _ := syscall.UTF16FromString(s)
	var size point
	textExtent.Call(dc, uintptr(unsafe.Pointer(&w[0])), uintptr(len(w)-1), uintptr(unsafe.Pointer(&size)))
	return int(size.X)
}

// buttonText zeichnet zentriert; passt der Text nicht, läuft er beim Draufzeigen.
func buttonText(dc uintptr, key, s string, r rect, color uintptr) {
	scrollText(dc, key, s, r, fontBold, color, key == hoverKey)
}

// scrollText wie buttonText, mit eigener Schrift; active: Text darf laufen.
func scrollText(dc uintptr, key, s string, r rect, f, color uintptr, active bool) {
	inner := rect{r.L + int32(px(6)), r.T, r.R - int32(px(6)), r.B}
	over := textWidth(dc, s, f) - int(inner.R-inner.L)
	switch {
	case over <= 0:
		text(dc, s, r, f, color, centered)
	case !active:
		text(dc, s, inner, f, color, leftLine) // abgeschnitten mit …
	default:
		marqueeSeen = true
		if marqueeKey != key {
			marqueeKey, marqueeStart = key, time.Now()
			setTimer.Call(window, marqueeTimer, 30, 0)
		}
		moved := inner
		moved.L -= int32(marqueeOffset(time.Since(marqueeStart), over, px(40)))
		moved.R = moved.L + int32(over) + (inner.R - inner.L) + int32(px(4))
		state, _, _ := saveDC.Call(dc)
		intersectClip.Call(dc, uintptr(inner.L), uintptr(inner.T), uintptr(inner.R), uintptr(inner.B))
		text(dc, s, moved, f, color, 0x4|0x20)
		restoreDC.Call(dc, state)
	}
}

func marqueeDone() {
	if !marqueeSeen && marqueeKey != "" {
		marqueeKey = ""
		killTimer.Call(window, marqueeTimer)
	}
}
