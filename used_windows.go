// Fenster „Gedruckt“: Verbrauch eines Drucks vom Bestand abziehen.
package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unsafe"
)

const (
	usedWidth   = 660
	usedVisible = 8 // Farben ohne Rollen mit dem Mausrad
)

type usedRow struct {
	need    Need
	spool   int // Nummer des Eintrags, 0: nichts abziehen
	choices []Spool
	value   string // eingetippte Gramm bei Fehldruck
}

var (
	usedWindow uintptr
	usedHover  = hoverArea{at: point{-1, -1}}
	printRect  rect // Knopf „Gedruckt“ in der Anzeige, leer wenn nicht sichtbar
	useCache   = map[string][]plateUse{}
	druck      struct {
		name    string
		plates  []plateUse
		plate   int // 0: alle
		rows    []usedRow
		failed  bool
		top     int
		edits   [usedVisible]uintptr
		filling bool
		ok      bool
		locked  []uintptr
	}
)

func useFor(f File) []plateUse {
	key := fmt.Sprintf("%s|%d|%d", f.Path, f.Modified, f.Size)
	u, ok := useCache[key]
	if !ok {
		u = readUse(f.Path)
		useCache[key] = u
	}
	return u
}

// printedHeight: Platz für den Knopf, nur bei geslicten Dateien.
func printedHeight(f File) int {
	if len(printUse(f)) == 0 {
		return 0
	}
	return px(40)
}

// drawPrinted zeichnet den Knopf ab top und liefert seine Höhe.
func drawPrinted(dc uintptr, f File, area rect, top int) int {
	h := printedHeight(f)
	if h > 0 {
		printRect = rc(int(area.L)+px(14), top, int(area.R)-px(14), top+px(32))
		greyButton(dc, printRect, "Gedruckt …", fontBold)
	}
	return h
}

func usedRows() int { return min(len(druck.rows), usedVisible) }

func usedListTop() int {
	if len(druck.plates) > 1 {
		return px(108)
	}
	return px(60)
}

func usedRowRect(i int) rect {
	y := usedListTop() + i*px(52)
	return rc(px(20), y, px(usedWidth-20), y+px(46))
}
func usedSpool(i int) rect {
	r := usedRowRect(i)
	return rc(px(200), int(r.T)+px(5), px(usedWidth-130), int(r.B)-px(5))
}
func usedGrams(i int) rect {
	r := usedRowRect(i)
	return rc(px(usedWidth-120), int(r.T)+px(5), px(usedWidth-44), int(r.B)-px(5))
}
func usedPlate() rect { return rc(px(200), px(56), px(usedWidth-130), px(92)) }
func usedBottom() int { return usedListTop() + usedRows()*px(52) }
func usedYesNo(i int) rect {
	y := usedBottom() + px(14)
	l := px(200 + i*100)
	return rc(l, y, l+px(90), y+px(34))
}
func usedCancel() rect {
	y := usedBottom() + px(84)
	return rc(px(usedWidth-150), y, px(usedWidth-20), y+px(36))
}
func usedSave() rect {
	r := usedCancel()
	return rc(int(r.L)-px(160), int(r.T), int(r.L)-px(10), int(r.B))
}

// fillUsed stellt die Zeilen für die gewählte Platte zusammen.
func fillUsed() {
	druck.rows, druck.top = nil, 0
	for _, n := range useOf(druck.plates, druck.plate) {
		list, best := stock.spoolChoices(n)
		row := usedRow{need: n, choices: list, value: strconv.Itoa(grams(n.Grams))}
		if best >= 0 {
			row.spool = list[best].ID
		}
		druck.rows = append(druck.rows, row)
	}
}

// usedEdits: Eingabefelder nur bei Fehldruck, für die sichtbaren Zeilen.
func usedEdits() {
	druck.filling = true
	defer func() { druck.filling = false }()
	for i := range druck.edits {
		if druck.edits[i] != 0 {
			destroyWindow.Call(druck.edits[i])
			druck.edits[i] = 0
		}
		if !druck.failed || i >= usedRows() {
			continue
		}
		r := usedGrams(i)
		druck.edits[i], _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u("EDIT"))), uintptr(unsafe.Pointer(u(druck.rows[druck.top+i].value))),
			0x40000000|0x10000000|0x2|0x80, uintptr(int(r.L)+px(8)), uintptr(int(r.T)+px(7)), uintptr(int(r.R-r.L)-px(16)), uintptr(px(22)), usedWindow, 0, appInstance, 0)
		sendMessage.Call(druck.edits[i], wmSetFont, font, 1)
	}
}

// usedSize passt das Fenster an die Zahl der Zeilen an.
func usedSize() (int, int) {
	size := rc(0, 0, px(usedWidth), int(usedSave().B)+px(18))
	adjustRect.Call(uintptr(unsafe.Pointer(&size)), pickerStyle, 0)
	return int(size.R - size.L), int(size.B - size.T)
}

func placeUsed(create bool, title string) {
	w, h := usedSize()
	var main rect
	getWindowRect.Call(window, uintptr(unsafe.Pointer(&main)))
	x, y := (int(main.L)+int(main.R)-w)/2, max(0, (int(main.T)+int(main.B)-h)/2)
	if create {
		usedWindow, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u("ThreeMFDruck"))), uintptr(unsafe.Pointer(u(title))),
			pickerStyle|0x10000000|0x02000000, uintptr(x), uintptr(y), uintptr(w), uintptr(h), window, 0, appInstance, 0)
		return
	}
	setWindowPos.Call(usedWindow, 0, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0x4)
	invalidate.Call(usedWindow, 0, 1)
}

func showPrinted() {
	i := panelFile()
	if i < 0 || usedWindow != 0 {
		return
	}
	f := shown[i]
	druck.plates = printUse(f)
	if len(druck.plates) == 0 {
		return
	}
	if len(stock.Spools) == 0 {
		notice("Gedruckt", "In der Filament-Bibliothek ist noch nichts erfasst, von dem etwas abgezogen werden kann.")
		return
	}
	druck.name, druck.plate, druck.failed, druck.ok = f.Name, 0, false, false
	druck.edits = [usedVisible]uintptr{}
	if len(druck.plates) > 1 {
		druck.plate = druck.plates[0].Plate
	}
	fillUsed()
	placeUsed(true, "Gedruckt")
	if usedWindow == 0 {
		return
	}
	applyTheme()
	druck.locked = nil
	if was, _, _ := enableWindow.Call(window, 0); was == 0 {
		druck.locked = append(druck.locked, window)
	}
	setForeground.Call(usedWindow)
	setFocus.Call(usedWindow)

	var m msgT
	for usedWindow != 0 {
		r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			postQuit.Call(0)
			break
		}
		if m.Message == wmKeyDown && (m.W == 13 || m.W == 27) && (m.Hwnd == usedWindow || slices.Contains(druck.edits[:], m.Hwnd)) {
			if m.W == 27 {
				closeUsed()
			}
			continue // abgezogen wird nur über den Knopf
		}
		if silent(&m) {
			continue
		}
		translateMsg.Call(uintptr(unsafe.Pointer(&m)))
		dispatchMsg.Call(uintptr(unsafe.Pointer(&m)))
	}
	if druck.ok {
		applyPrinted()
	}
}

func closeUsed() {
	for _, h := range druck.locked {
		enableWindow.Call(h, 1)
	}
	destroyWindow.Call(usedWindow)
}

// usedAmount: was von dieser Zeile abgezogen wird.
func usedAmount(r usedRow) int {
	if !druck.failed {
		return grams(r.need.Grams)
	}
	n, _ := strconv.Atoi(r.value)
	return n
}

// applyPrinted zieht ab, speichert und bietet „Rückgängig“ an.
func applyPrinted() {
	total := map[int]int{}
	var order []int
	for _, r := range druck.rows {
		if n := usedAmount(r); r.spool != 0 && n > 0 {
			if total[r.spool] == 0 {
				order = append(order, r.spool)
			}
			total[r.spool] += n
		}
	}
	if len(order) == 0 {
		return
	}
	before := stock
	before.Spools = slices.Clone(stock.Spools)
	for i := range before.Spools {
		before.Spools[i].Barcodes = slices.Clone(before.Spools[i].Barcodes)
	}
	var lines []string
	for _, id := range order {
		list, short := stock.consume(id, total[id])
		for _, u := range list {
			i := stock.index(u.id)
			if i < 0 {
				continue
			}
			e := stock.Spools[i]
			line := fmt.Sprintf("• %s: −%d g", e.label(), u.grams)
			if e.Location != "" {
				line += " (" + stock.placeLabel(e) + ")"
			}
			if u.rest == 0 {
				line += ", Spule leer"
			} else {
				line += fmt.Sprintf(", noch %d g auf der Spule", u.rest)
			}
			lines = append(lines, line)
			stockMarked = u.id
		}
		if i := stock.index(id); short > 0 && i >= 0 {
			lines = append(lines, fmt.Sprintf("• %s: %d g mehr als im Bestand eingetragen", stock.Spools[i].label(), short))
		}
	}
	storeSpools()
	refreshSpools()
	repaint()
	if openDialog("Abgezogen", strings.Join(lines, "\n"), "OK", "Rückgängig", "", false, false) == 2 {
		stock = before
		storeSpools()
		refreshSpools()
		repaint()
	}
}

func usedSpoolText(r usedRow) string {
	for _, e := range r.choices {
		if e.ID == r.spool {
			name := e.Color
			if e.Series != "" && !strings.HasPrefix(name, e.Series) {
				name = e.Series + " " + name
			}
			s := fmt.Sprintf("%s · %d g", name, e.Rest)
			if e.Location != "" {
				s += " · " + stock.placeLabel(e)
			}
			return s
		}
	}
	return "Nichts abziehen"
}

func spoolChoiceMenu(row int) {
	list := []menuItem{{label: "Nichts abziehen", action: func() { druck.rows[row].spool = 0 }}, {}}
	for n, e := range druck.rows[row].choices {
		label := fmt.Sprintf("%s %s · %d g", e.Brand, strings.TrimSpace(e.kind()+" "+e.Color), e.Rest)
		if e.Count > 1 {
			label += fmt.Sprintf(" · %d Rollen", e.Count)
		}
		if e.Location != "" {
			label += " · " + stock.placeLabel(e)
		}
		list = append(list, menuItem{label: label, swatch: e.Hex, breaks: n > 0 && n%20 == 0, action: func() { druck.rows[row].spool = e.ID }})
	}
	popupAt(usedWindow, list)
}

func drawUsed(dc uintptr) {
	usedHover.begin()
	box(dc, rc(0, 0, px(2000), px(2000)), col(cBack))
	text(dc, druck.name, rc(px(20), px(14), px(usedWidth-20), px(44)), fontBold, col(cAccent), 0x4|0x20|0x8000)
	if len(druck.plates) > 1 {
		text(dc, "Platte", rc(px(20), px(56), px(190), px(92)), fontBold, on(theme[cBack]), leftLine)
		label := "Alle Platten"
		if druck.plate > 0 {
			label = fmt.Sprintf("Platte %d", druck.plate)
			for _, p := range druck.plates {
				if p.Plate == druck.plate && p.Name != "" {
					label += "  ·  " + p.Name
				}
			}
		}
		dropButton(dc, usedPlate(), label)
	}
	for i := range usedRows() {
		row := druck.rows[druck.top+i]
		r := usedRowRect(i)
		c, _ := parseHex(row.need.Hex)
		drawSwatch(dc, rc(int(r.L), int(r.T)+px(10), int(r.L)+px(26), int(r.T)+px(36)), c)
		text(dc, strings.TrimSpace(row.need.Material+" "+row.need.Series), rc(px(56), int(r.T)+px(2), px(194), int(r.T)+px(24)), font, on(theme[cBack]), leftLine)
		text(dc, row.need.Hex, rc(px(56), int(r.T)+px(24), px(194), int(r.B)), font, muted(), leftLine)
		dropButton(dc, usedSpool(i), usedSpoolText(row))
		g := usedGrams(i)
		if druck.failed {
			roundBox(dc, g, col(cCard), smallRadius())
			roundFrame(dc, g, int32(max(1, px(1))), ref(mix(theme[cCard], theme[cText], 18)), smallRadius())
		} else {
			text(dc, strconv.Itoa(grams(row.need.Grams)), g, fontBold, on(theme[cBack]), rightLine)
		}
		text(dc, "g", rc(int(g.R)+px(6), int(g.T), px(usedWidth-20), int(g.B)), font, muted(), leftLine)
	}
	y := usedBottom() + px(14)
	text(dc, "Fehldruck?", rc(px(20), y, px(190), y+px(34)), fontBold, on(theme[cBack]), leftLine)
	for i, label := range []string{"Nein", "Ja"} {
		if druck.failed == (i == 1) {
			button(dc, usedYesNo(i), label)
		} else {
			greyButton(dc, usedYesNo(i), label, fontBold)
		}
	}
	hint := "Abgezogen wird, was Bambu Studio berechnet hat (mit Stützen, Prime Tower und Spülmaterial)."
	if druck.failed {
		hint = "Trag ein, wie viel Gramm wirklich verbraucht wurden."
	}
	if len(druck.rows) > usedVisible {
		hint = fmt.Sprintf("Farbe %d–%d von %d, weiter mit dem Mausrad.", druck.top+1, druck.top+usedVisible, len(druck.rows))
	}
	text(dc, hint, rc(px(20), y+px(42), px(usedWidth-20), y+px(66)), font, muted(), leftLine)
	button(dc, usedSave(), "Abziehen")
	greyButton(dc, usedCancel(), "Abbrechen", fontBold)
}

func clickUsed(x, y int) {
	switch {
	case len(druck.plates) > 1 && inside(x, y, usedPlate()):
		var list []menuItem
		pick := func(n int) {
			druck.plate = n
			fillUsed()
			placeUsed(false, "")
			usedEdits()
		}
		for _, p := range druck.plates {
			list = append(list, menuItem{label: fmt.Sprintf("Platte %d", p.Plate), detail: p.Name, action: func() { pick(p.Plate) }})
		}
		list = append(list, menuItem{label: "Alle Platten", action: func() { pick(0) }})
		popupAt(usedWindow, list)
	case inside(x, y, usedYesNo(0)), inside(x, y, usedYesNo(1)):
		if failed := inside(x, y, usedYesNo(1)); failed != druck.failed {
			druck.failed = failed
			usedEdits()
		}
	case inside(x, y, usedSave()):
		druck.ok = true
		closeUsed()
		return
	case inside(x, y, usedCancel()):
		closeUsed()
		return
	default:
		for i := range usedRows() {
			if inside(x, y, usedSpool(i)) {
				spoolChoiceMenu(druck.top + i)
				break
			}
		}
	}
	if usedWindow != 0 {
		invalidate.Call(usedWindow, 0, 0)
	}
}

func usedProc(hwnd, msg, w, l uintptr) uintptr {
	if r, ok := quiet(msg, l); ok {
		return r
	}
	switch msg {
	case wmPaint:
		paintBuffered(hwnd, drawUsed)
		return 0
	case wmEraseBkgnd:
		return 1
	case wmMeasureItem:
		measureMenuItem(l)
		return 1
	case wmDrawItem:
		drawMenuItem(l)
		return 1
	case wmMouseMove:
		trackLeave(hwnd)
		x, y := xy(l)
		usedHover.move(hwnd, x, y)
		return 0
	case 0x2A3:
		usedHover.move(hwnd, -1, -1)
		return 0
	case wmMouseWheel:
		step := 1
		if int16(w>>16) > 0 {
			step = -1
		}
		if top := max(0, min(druck.top+step, len(druck.rows)-usedVisible)); top != druck.top {
			druck.top = top
			usedEdits()
			invalidate.Call(hwnd, 0, 0)
		}
		return 0
	case wmLButtonUp:
		clickUsed(xy(l))
		return 0
	case wmCommand:
		if druck.filling || w>>16 != 0x300 {
			return 0
		}
		if i := slices.Index(druck.edits[:], l); i >= 0 && l != 0 {
			t := editText(l)
			clean := digitsOnly(t)
			if len(clean) > 4 {
				clean = clean[:4]
			}
			druck.rows[druck.top+i].value = clean
			if clean != t {
				druck.filling = true
				setText(l, clean)
				druck.filling = false
				sendMessage.Call(l, 0xB1, uintptr(len(clean)), uintptr(len(clean)))
			}
		}
		return 0
	case wmCtlColorEdit:
		setTextColor.Call(w, on(theme[cCard]))
		setBkColor.Call(w, col(cCard))
		return editBrush
	case wmClose:
		closeUsed()
		return 0
	case wmDestroy:
		usedWindow = 0
		return 0
	}
	r, _, _ := defWindowProc.Call(hwnd, msg, w, l)
	return r
}
