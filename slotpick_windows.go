// Auswahlfenster für einen leeren Platz: der eigene Bestand als Farbkacheln,
// nach Material und Sorte gegliedert.
package main

import (
	"fmt"
	"slices"
	"strings"
	"unsafe"
)

const (
	slotPickCols = 6
	slotPickW    = 2*16 + slotPickCols*tileW + (slotPickCols-1)*tileGap
	slotPickTop  = 62 // Höhe der Suchzeile
	slotPickRow  = tileH + tileGap
)

var (
	slotPickWindow uintptr
	slotPickHover  = hoverArea{at: point{-1, -1}}
	slotPick       struct {
		edit   uintptr
		scroll int
		chosen int
	}
)

type slotPickItem struct {
	area    rect
	id      int // 0: Überschrift
	heading string
}

func slotPickSearch() rect { return rc(px(16), px(14), px(slotPickW-16), px(50)) }

// slotPickLayout: Kacheln der vorrätigen Rollen, die zur Suche passen.
func slotPickLayout() (items []slotPickItem, height int) {
	search := ""
	if slotPick.edit != 0 {
		search = strings.ToLower(strings.TrimSpace(editText(slotPick.edit)))
	}
	list := slices.Clone(stock.Spools)
	slices.SortStableFunc(list, func(a, b Spool) int { return strings.Compare(a.kind()+spoolTitle(a), b.kind()+spoolTitle(b)) })
	y, col, kind := px(slotPickTop)-slotPick.scroll, 0, ""
	start := y
	for _, e := range list {
		all := strings.ToLower(e.kind() + " " + spoolTitle(e) + " " + e.Brand + " " + e.Location)
		if e.Count == 0 || slices.ContainsFunc(strings.Fields(search), func(w string) bool { return !strings.Contains(all, w) }) {
			continue
		}
		if k := e.kind(); k != kind {
			if col > 0 {
				y, col = y+px(slotPickRow), 0
			}
			items = append(items, slotPickItem{area: rc(px(16), y, px(slotPickW-16), y+px(30)), heading: k})
			y, kind = y+px(32), k
		}
		x := px(16 + col*(tileW+tileGap))
		items = append(items, slotPickItem{area: rc(x, y, x+px(tileW), y+px(tileH)), id: e.ID})
		if col++; col == slotPickCols {
			y, col = y+px(slotPickRow), 0
		}
	}
	if col > 0 {
		y += px(slotPickRow)
	}
	return items, y - start
}

func slotPickScroll(to int) {
	var r rect
	getClientRect.Call(slotPickWindow, uintptr(unsafe.Pointer(&r)))
	_, h := slotPickLayout()
	slotPick.scroll = max(0, min(to, h+px(slotPickTop)-int(r.B)))
}

// pickForSlot öffnet das Fenster und legt die gewählte Rolle auf den Platz.
func pickForSlot(printer string, slot int) {
	if slotPickWindow != 0 {
		return
	}
	if !slices.ContainsFunc(stock.Spools, func(e Spool) bool { return e.Count > 0 }) {
		notice("Drucker", "In der Filament-Bibliothek ist noch keine Rolle vorrätig.")
		return
	}
	var main rect
	getWindowRect.Call(window, uintptr(unsafe.Pointer(&main)))
	size := rc(0, 0, px(slotPickW), max(px(360), min(px(640), int(main.B-main.T)-px(80))))
	adjustRect.Call(uintptr(unsafe.Pointer(&size)), pickerStyle, 0)
	w, h := int(size.R-size.L), int(size.B-size.T)
	x, y := (int(main.L)+int(main.R)-w)/2, max(0, (int(main.T)+int(main.B)-h)/2)
	slotPick.scroll, slotPick.chosen, slotPick.edit = 0, 0, 0
	title := "Platz " + stock.slotName(printer, slot) + " – " + printer
	slotPickWindow, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u("ThreeMFPlatz"))), uintptr(unsafe.Pointer(u(title))),
		pickerStyle|0x10000000|0x02000000, uintptr(x), uintptr(y), uintptr(w), uintptr(h), window, 0, appInstance, 0)
	if slotPickWindow == 0 {
		return
	}
	applyTheme()
	f := slotPickSearch()
	slotPick.edit, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u("EDIT"))), 0, 0x40000000|0x10000000|0x80,
		uintptr(int(f.L)+px(10)), uintptr(int(f.T)+px(7)), uintptr(int(f.R-f.L)-px(20)), uintptr(px(22)), slotPickWindow, 0, appInstance, 0)
	sendMessage.Call(slotPick.edit, wmSetFont, font, 1)
	sendMessage.Call(slotPick.edit, 0x1501, 1, uintptr(unsafe.Pointer(u("Suchen: Farbe, Material, Marke …"))))
	locked, _, _ := enableWindow.Call(window, 0)
	setForeground.Call(slotPickWindow)
	setFocus.Call(slotPick.edit)

	var m msgT
	for slotPickWindow != 0 {
		r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			postQuit.Call(0)
			break
		}
		if m.Message == wmKeyDown && (m.W == 27 || m.W == 13) {
			if m.W == 27 {
				closeSlotPick()
			}
			continue
		}
		if m.Message == wmMouseWheel && m.Hwnd == slotPick.edit {
			m.Hwnd = slotPickWindow
		}
		if silent(&m) {
			continue
		}
		translateMsg.Call(uintptr(unsafe.Pointer(&m)))
		dispatchMsg.Call(uintptr(unsafe.Pointer(&m)))
	}
	if locked == 0 {
		enableWindow.Call(window, 1)
		setForeground.Call(window)
	}
	if slotPick.chosen != 0 {
		placeOnSlot(slotPick.chosen, printer, slot)
	}
}

func closeSlotPick() {
	enableWindow.Call(window, 1) // zuerst, damit der Fokus zurückkommt
	destroyWindow.Call(slotPickWindow)
}

func drawSlotPick(dc uintptr) {
	slotPickHover.begin()
	box(dc, rc(0, 0, px(2000), px(3000)), col(cBack))
	items, _ := slotPickLayout()
	for _, it := range items {
		r := it.area
		if int(r.B) < px(slotPickTop) {
			continue
		}
		if it.id == 0 {
			text(dc, it.heading, r, fontBold, col(cAccent), leftLine)
			continue
		}
		i := stock.index(it.id)
		if i < 0 {
			continue
		}
		e := stock.Spools[i]
		c, _ := parseHex(e.Hex)
		hoverOff = int(slotPickHover.at.Y) < px(slotPickTop)
		frameColor := ref(mix(theme[cCard], theme[cText], 45))
		roundBox(dc, r, ref(c), smallRadius())
		if hovered(r) {
			frameColor = col(cAccent)
		}
		hoverOff = false
		roundFrame(dc, r, int32(max(1, px(2))), frameColor, smallRadius())
		ink := on(c)
		row := func(n int, s string, f uintptr) {
			y := int(r.T) + px(10) + n*px(20)
			text(dc, s, rc(int(r.L)+px(4), y, int(r.R)-px(4), y+px(20)), f, ink, centered|0x8000)
		}
		row(0, spoolTitle(e), fontBold)
		row(1, e.Brand, font)
		grams := weightText(e.Rest)
		if e.Count > 1 {
			grams += fmt.Sprintf(" ×%d", e.Count)
		}
		row(2, grams, font)
		where := stock.placeLabel(e)
		if where == "" {
			where = "Kein Ort"
		}
		row(4, where, font)
	}
	// Kopf über den Kacheln
	box(dc, rc(0, 0, px(slotPickW), px(slotPickTop-4)), col(cBack))
	f := slotPickSearch()
	roundBox(dc, f, col(cCard), smallRadius())
	roundFrame(dc, f, int32(max(1, px(1))), ref(mix(theme[cCard], theme[cText], 18)), smallRadius())
	if len(items) == 0 {
		text(dc, "Keine Rolle passt zur Suche.", rc(px(16), px(slotPickTop), px(slotPickW-16), px(slotPickTop+30)), font, muted(), leftLine)
	}
}

func slotPickProc(hwnd, msg, w, l uintptr) uintptr {
	if r, ok := quiet(msg, l); ok {
		return r
	}
	switch msg {
	case wmPaint:
		paintBuffered(hwnd, drawSlotPick)
		return 0
	case wmEraseBkgnd:
		return 1
	case wmMouseMove:
		trackLeave(hwnd)
		x, y := xy(l)
		slotPickHover.move(hwnd, x, y)
		return 0
	case 0x2A3:
		slotPickHover.move(hwnd, -1, -1)
		return 0
	case wmMouseWheel:
		slotPickScroll(slotPick.scroll - int(int16(w>>16))*px(80)/120)
		invalidate.Call(hwnd, 0, 0)
		return 0
	case wmLButtonUp:
		x, y := xy(l)
		items, _ := slotPickLayout()
		for _, it := range items {
			if it.id != 0 && y >= px(slotPickTop) && inside(x, y, it.area) {
				slotPick.chosen = it.id
				closeSlotPick()
				break
			}
		}
		return 0
	case wmCommand:
		if w>>16 == 0x300 && l == slotPick.edit {
			slotPick.scroll = 0
			invalidate.Call(hwnd, 0, 0)
		}
		return 0
	case wmCtlColorEdit:
		setTextColor.Call(w, on(theme[cCard]))
		setBkColor.Call(w, col(cCard))
		return editBrush
	case wmClose:
		closeSlotPick()
		return 0
	case wmDestroy:
		slotPickWindow = 0
		return 0
	}
	r, _, _ := defWindowProc.Call(hwnd, msg, w, l)
	return r
}
