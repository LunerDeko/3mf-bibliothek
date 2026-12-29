// Fenster "Neue Filamente" nach dem Handy-Abgleich. Es sperrt nichts und nimmt
// den Fokus nicht weg, damit ein Barcode-Scanner weiter ins Barcode-Feld tippt.
package main

import (
	"fmt"
	"unsafe"
)

var (
	arrivalWindow uintptr
	arrivalHover  = hoverArea{at: point{-1, -1}}
	arrivals      []Spool // Count: Zahl der neuen Rollen
	arrivalTop    int     // erste sichtbare Zeile
)

const (
	arrivalWidth = 480
	arrivalRow   = 50
	arrivalMax   = 8 // Zeilen, danach wird gerollt
)

func arrivalLines() int { return min(len(arrivals), arrivalMax) }

func arrivalRect(i int) rect {
	top := px(56 + i*arrivalRow)
	return rc(px(16), top, px(arrivalWidth-16), top+px(arrivalRow-6))
}

func arrivalDone() rect {
	top := px(56 + arrivalLines()*arrivalRow + 8)
	return rc(px(arrivalWidth-146), top, px(arrivalWidth-16), top+px(36))
}

// showArrivals ergänzt ein noch offenes Fenster.
func showArrivals(list []Spool) {
	if len(list) == 0 {
		return
	}
	for _, e := range list {
		arrivals = addNew(arrivals, e)
	}
	openArrivals()
}

func openArrivals() {
	if len(arrivals) == 0 {
		return
	}
	if minimized, _, _ := isIconic.Call(window); minimized != 0 {
		return // kommt beim Wiederherstellen
	}
	if arrivalWindow != 0 {
		destroyWindow.Call(arrivalWindow) // neu öffnen, die Höhe kann sich geändert haben
	}
	arrivalTop = 0
	size := rc(0, 0, px(arrivalWidth), int(arrivalDone().B)+px(16))
	adjustRect.Call(uintptr(unsafe.Pointer(&size)), pickerStyle, 0)
	w, h := int(size.R-size.L), int(size.B-size.T)
	var main rect
	getWindowRect.Call(window, uintptr(unsafe.Pointer(&main)))
	x, y := (int(main.L)+int(main.R)-w)/2, max(0, (int(main.T)+int(main.B)-h)/2)
	arrivalWindow, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u("ThreeMFNeu"))), uintptr(unsafe.Pointer(u("Handy-Abgleich"))),
		pickerStyle, uintptr(x), uintptr(y), uintptr(w), uintptr(h), window, 0, appInstance, 0)
	if arrivalWindow == 0 {
		arrivals = nil
		return
	}
	applyTheme()
	showWindow.Call(arrivalWindow, 4) // zeigen, ohne zu aktivieren
}

func closeArrivals() {
	arrivals = nil
	destroyWindow.Call(arrivalWindow)
}

func drawArrivals(dc uintptr) {
	arrivalHover.begin()
	box(dc, rc(0, 0, px(2000), px(2000)), col(cBack))
	total := 0
	for _, e := range arrivals {
		total += e.Count
	}
	text(dc, "Neu vom Handy: "+rolls(total), rc(px(16), px(14), px(arrivalWidth-16), px(46)), fontBold, col(cAccent), leftLine)
	for i := 0; i < arrivalLines() && arrivalTop+i < len(arrivals); i++ {
		e, r := arrivals[arrivalTop+i], arrivalRect(i)
		roundBox(dc, r, col(cCard), smallRadius())
		c, _ := parseHex(e.Hex)
		drawSwatch(dc, rc(int(r.L)+px(10), int(r.T)+px(9), int(r.L)+px(36), int(r.B)-px(9)), c)
		name := e.Color
		if name == "" {
			name = e.Hex
		}
		l, right, middle := int(r.L)+px(48), int(r.R)-px(110), (int(r.T)+int(r.B))/2
		text(dc, name, rc(l, int(r.T)+px(1), right, middle+px(1)), fontBold, on(theme[cCard]), leftLine)
		text(dc, e.Brand+" · "+e.kind(), rc(l, middle-px(1), right, int(r.B)-px(1)), font, muted(), leftLine)
		text(dc, "+"+rolls(e.Count), rc(right, int(r.T), int(r.R)-px(12), int(r.B)), fontBold, on(theme[cCard]), 0x2|0x4|0x20)
	}
	done := arrivalDone()
	if n := len(arrivals); n > arrivalMax {
		top, height := int(arrivalRect(0).T), px(arrivalMax*arrivalRow-6)
		y := top + height*arrivalTop/n
		box(dc, rc(px(arrivalWidth-11), y, px(arrivalWidth-5), y+height*arrivalMax/n), ref(mix(theme[cCard], theme[cText], 30)))
		text(dc, fmt.Sprintf("%d–%d von %d", arrivalTop+1, arrivalTop+arrivalMax, n),
			rc(px(16), int(done.T), int(done.L)-px(8), int(done.B)), font, muted(), leftLine)
	}
	button(dc, done, "Fertig")
}

func arrivalProc(hwnd, msg, w, l uintptr) uintptr {
	switch msg {
	case wmPaint:
		paintBuffered(hwnd, drawArrivals)
		return 0
	case wmEraseBkgnd:
		return 1
	case wmMouseWheel:
		by := 1
		if int16(w>>16) > 0 {
			by = -1
		}
		arrivalTop = max(0, min(arrivalTop+by, len(arrivals)-arrivalMax))
		invalidate.Call(hwnd, 0, 0)
		return 0
	case wmMouseMove:
		trackLeave(hwnd)
		x, y := xy(l)
		arrivalHover.move(hwnd, x, y)
		return 0
	case 0x2A3: // Maus hat das Fenster verlassen
		arrivalHover.move(hwnd, -1, -1)
		return 0
	case wmLButtonUp:
		if x, y := xy(l); inside(x, y, arrivalDone()) {
			closeArrivals()
		}
		return 0
	case 0x100: // Enter oder Esc
		if w == 13 || w == 27 {
			closeArrivals()
		}
		return 0
	case wmClose:
		closeArrivals()
		return 0
	case wmDestroy:
		arrivalWindow = 0
		return 0
	}
	r, _, _ := defWindowProc.Call(hwnd, msg, w, l)
	return r
}
