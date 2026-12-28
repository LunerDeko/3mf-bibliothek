// Filament-Bibliothek: Seitenleiste mit Filtern, Tabelle, Barcode-Feld.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unsafe"
)

var (
	stock        Stock
	stockView    spoolFilter
	spoolList    []Spool // gefiltert und sortiert
	stockMessage string
	stockMarked  int // zuletzt gebuchte Rolle
	barcodeEdit  uintptr
)

func stockPath() string { return filepath.Join(filepath.Dir(configPath()), "filament.json") }

func loadSpools() {
	s, err := loadStock(stockPath())
	if err != nil {
		// Die unlesbare Datei beiseitelegen, damit sie nicht überschrieben wird.
		_ = os.Rename(stockPath(), stockPath()+".defekt")
		alert("Der Filament-Bestand konnte nicht gelesen werden. Die Datei liegt jetzt als filament.json.defekt im Programmordner.\n\n" + err.Error())
		return
	}
	stock = s
}

func storeSpools() {
	if err := saveStock(stockPath(), stock); err != nil {
		alert("Der Filament-Bestand konnte nicht gespeichert werden: " + err.Error())
	}
}

func lowLimit() int {
	if !config.LowWarn {
		return 0
	}
	return max(1, config.LowLimit)
}

func refreshSpools() {
	if !filamentView {
		return
	}
	if stockView.State == stockLow && lowLimit() == 0 {
		stockView.State = stockAll
	}
	stockView.Term = editText(search)
	spoolList = filterSpools(stock.Spools, stockView, lowLimit())
	placeSearch()
	updateScroll()
	repaint()
}

// ---- Anordnung

func barcodeRect() rect {
	l := sideWidth() + px(16) + px(216)
	return rc(l, px(16), l+px(280), px(52))
}
func bookButton() rect {
	r := barcodeRect()
	return rc(int(r.R)+px(8), px(16), int(r.R)+px(108), px(52))
}
func orderButton() rect {
	l := sideWidth() + px(16)
	return rc(l, px(16), l+px(140), px(52))
}
func spoolSearchBox() rect {
	w, _ := clientSize()
	l := int(bookButton().R) + px(76)
	return rc(l, px(16), max(l+px(144), w-px(16)), px(52))
}

const stockHeader = 124 // bis hier reicht der feste Kopf

func spoolRow(i int) rect {
	w, _ := clientSize()
	y := px(stockHeader+i*56) - scroll
	return rc(sideWidth()+px(16), y, w-px(16), y+px(50))
}

// Spalten von rechts gezählt, der Name bekommt den Rest.
func spoolCol(r rect, right, width int) rect {
	x := int(r.R) - px(right)
	return rc(x, int(r.T), x+px(width), int(r.B))
}
func colBrand(r rect) rect    { return spoolCol(r, 746, 120) }
func colMaterial(r rect) rect { return spoolCol(r, 622, 60) }
func colSize(r rect) rect     { return spoolCol(r, 558, 130) }
func colCount(r rect) rect    { return spoolCol(r, 420, 120) }
func colStatus(r rect) rect   { return spoolCol(r, 290, 190) }
func minusButton(r rect) rect {
	c := colCount(r)
	return rc(int(c.L), int(r.T)+px(11), int(c.L)+px(28), int(r.B)-px(11))
}
func plusButton(r rect) rect {
	c := colCount(r)
	return rc(int(c.L)+px(84), int(r.T)+px(11), int(c.L)+px(112), int(r.B)-px(11))
}
func editButton(r rect) rect {
	return rc(int(r.R)-px(80), int(r.T)+px(9), int(r.R)-px(46), int(r.B)-px(9))
}
func deleteButton(r rect) rect {
	return rc(int(r.R)-px(42), int(r.T)+px(9), int(r.R)-px(8), int(r.B)-px(9))
}

func updateSpoolScroll() {
	_, h := clientSize()
	content := px(stockHeader + len(spoolList)*56 + 8)
	page := max(1, h)
	scroll = max(0, min(scroll, content-page))
	si := scrollInfo{Mask: 0x1 | 0x2 | 0x4 | 0x8, Max: int32(max(0, content-1)), Page: uint32(page), Pos: int32(scroll)}
	si.Size = uint32(unsafe.Sizeof(si))
	setScrollInfo.Call(window, 1, uintptr(unsafe.Pointer(&si)), 1)
}

// Seitenleiste: Überschriften und Filterzeilen.
type filterRow struct {
	label   string
	heading bool
	active  bool
	count   int
	pick    func()
}

func filterRows() (rows []filterRow) {
	count := func(match func(Spool) bool) (n int) {
		for _, e := range stock.Spools {
			if match(e) {
				n++
			}
		}
		return n
	}
	head := func(s string) { rows = append(rows, filterRow{label: s, heading: true}) }
	head("Material")
	for _, m := range append([]string{""}, materials...) {
		label := m
		if m == "" {
			label = "Alle"
		}
		rows = append(rows, filterRow{label: label, active: stockView.Material == m,
			count: count(func(e Spool) bool { return m == "" || e.Material == m }), pick: func() { stockView.Material = m }})
	}
	head("Marke")
	for _, b := range append([]string{""}, stock.brands()...) {
		label := b
		if b == "" {
			label = "Alle"
		}
		rows = append(rows, filterRow{label: label, active: stockView.Brand == b,
			count: count(func(e Spool) bool { return b == "" || strings.EqualFold(e.Brand, b) }), pick: func() { stockView.Brand = b }})
	}
	head("Bestand")
	for state, label := range stockStates {
		if state == stockLow && lowLimit() == 0 {
			continue
		}
		n := len(filterSpools(stock.Spools, spoolFilter{State: state}, lowLimit()))
		rows = append(rows, filterRow{label: label, active: stockView.State == state, count: n, pick: func() { stockView.State = state }})
	}
	return rows
}

func filterRowRects(rows []filterRow) []rect {
	list := make([]rect, len(rows))
	y := px(8)
	for i, row := range rows {
		h := px(30)
		if row.heading && i > 0 {
			y += px(10)
		}
		list[i] = rc(px(10), y, sideWidth()-px(10), y+h)
		y += h + px(2)
	}
	return list
}

// ---- Zeichnen

func drawStock(dc uintptr) {
	w, h := clientSize()
	side := sideWidth()
	hoverOff = false
	// Zuerst die Zeilen, danach der feste Kopf darüber.
	for i, e := range spoolList {
		r := spoolRow(i)
		if int(r.B) < px(stockHeader) || int(r.T) > h {
			continue
		}
		hoverOff = int(mouse.Y) < px(stockHeader)
		drawSpoolRow(dc, r, e)
	}
	hoverOff = false
	box(dc, rc(side, 0, w, px(stockHeader-4)), col(cBack))
	greyButton(dc, orderButton(), spoolOrders[stockView.Order]+"  ▾", fontBold)
	for _, field := range []rect{barcodeRect(), searchBox()} {
		roundBox(dc, field, col(cCard), smallRadius())
		roundFrame(dc, field, int32(max(1, px(1))), ref(mix(theme[cCard], theme[cText], 18)), smallRadius())
	}
	button(dc, bookButton(), "Einbuchen")
	text(dc, "Barcode", rc(int(barcodeRect().L)-px(64), px(16), int(barcodeRect().L)-px(6), px(52)), font, on(theme[cBack]), leftLine)
	text(dc, "Suche", rc(int(searchBox().L)-px(60), px(16), int(searchBox().L)-px(6), px(52)), font, on(theme[cBack]), leftLine)
	total := 0
	for _, e := range spoolList {
		total += e.Count
	}
	status := fmt.Sprintf("%d Einträge   •   %s", len(spoolList), rolls(total))
	if stockMessage != "" {
		status += "   •   " + stockMessage
	} else {
		status += "   •   Barcode scannen oder eintippen und Enter drücken"
	}
	text(dc, status, rc(side+px(16), px(60), w-px(16), px(86)), font, muted(), leftLine)
	head := spoolRow(0)
	head.T, head.B = int32(px(92)), int32(px(118))
	title := func(label string, r rect) { text(dc, label, r, fontBold, muted(), leftLine) }
	title("Farbe", rc(int(head.L)+px(52), int(head.T), int(colBrand(head).L), int(head.B)))
	title("Marke", colBrand(head))
	title("Material", colMaterial(head))
	title("Größe", colSize(head))
	title("Anzahl", colCount(head))
	title("Status", colStatus(head))
	box(dc, rc(int(head.L), int(head.B), int(head.R), int(head.B)+max(1, px(1))), ref(mix(theme[cBack], theme[cText], 22)))
	if len(spoolList) == 0 {
		empty := "Noch kein Filament erfasst. Oben rechts auf „+ Filament hinzufügen“ klicken."
		if len(stock.Spools) > 0 {
			empty = "Kein Filament passt zu Suche und Filter."
		}
		text(dc, empty, rc(side, px(stockHeader+20), w, px(stockHeader+80)), font, muted(), centered)
	}

	box(dc, rc(0, 0, side, h), col(cSide))
	rows := filterRows()
	rects := filterRowRects(rows)
	for i, row := range rows {
		r := rects[i]
		if row.heading {
			text(dc, row.label, rc(int(r.L)+px(6), int(r.T), int(r.R), int(r.B)), fontBold, muted(), leftLine)
			continue
		}
		fill := theme[cSide]
		if row.active {
			fill = mix(theme[cSide], theme[cAccent], 24)
		}
		hoverFill(dc, r, fill)
		if row.active {
			roundFrame(dc, r, int32(max(1, px(1))), ref(mix(theme[cSide], theme[cAccent], 60)), smallRadius())
		}
		text(dc, row.label, rc(int(r.L)+px(16), int(r.T), int(r.R)-px(50), int(r.B)), font, on(theme[cSide]), leftLine)
		text(dc, fmt.Sprint(row.count), rc(int(r.R)-px(50), int(r.T), int(r.R)-px(12), int(r.B)), font, muted(), 0x2|0x4|0x20)
	}
}

func drawSpoolRow(dc uintptr, r rect, e Spool) {
	fill := theme[cCard]
	roundBox(dc, r, ref(fill), smallRadius())
	if e.ID == stockMarked {
		roundFrame(dc, r, int32(px(2)), col(cSelect), smallRadius())
	}
	textColor := on(fill)
	if e.Count == 0 {
		textColor = muted()
	}
	c, _ := parseHex(e.Hex)
	drawSwatch(dc, rc(int(r.L)+px(12), int(r.T)+px(11), int(r.L)+px(40), int(r.B)-px(11)), c)
	name := rc(int(r.L)+px(52), int(r.T), int(colBrand(r).L)-px(8), int(r.B))
	title := e.Color
	if title == "" {
		title = e.Hex
	}
	if e.Note == "" {
		text(dc, title, name, fontBold, textColor, leftLine)
	} else {
		text(dc, title, rect{name.L, name.T + int32(px(4)), name.R, name.T + int32(px(26))}, fontBold, textColor, leftLine)
		text(dc, e.Note, rect{name.L, name.T + int32(px(26)), name.R, name.B - int32(px(4))}, font, muted(), leftLine)
	}
	cell := func(s string, area rect) { text(dc, s, area, font, textColor, leftLine) }
	cell(e.Brand, colBrand(r))
	cell(e.Material, colMaterial(r))
	cell(sizeText(e.Diameter)+"  ·  "+weightText(e.Weight), colSize(r))
	greyButton(dc, minusButton(r), "−", fontBold)
	text(dc, fmt.Sprint(e.Count), rc(int(minusButton(r).R), int(r.T), int(plusButton(r).L), int(r.B)), fontBold, textColor, centered)
	greyButton(dc, plusButton(r), "+", fontBold)
	warn := ref(mix(theme[cDelete], theme[cText], 35))
	switch {
	case e.Count == 0:
		text(dc, "nicht vorrätig", colStatus(r), fontBold, warn, leftLine)
	case low(e.Count, lowLimit()):
		text(dc, "⚠ wird knapp", colStatus(r), fontBold, warn, leftLine)
	default:
		text(dc, "vorrätig", colStatus(r), font, textColor, leftLine)
	}
	iconButton(dc, editButton(r), "\uE70F")
	iconButton(dc, deleteButton(r), "\uE74D")
}

func sizeText(d float64) string { return strings.Replace(fmt.Sprintf("%.2f mm", d), ".", ",", 1) }

func weightText(g int) string {
	return strings.Replace(fmt.Sprintf("%g kg", float64(g)/1000), ".", ",", 1)
}

// ---- Bedienung

func stockClick(x, y int) {
	stockMessage = ""
	defer focusBarcode()
	if x < sideWidth() {
		rows := filterRows()
		for i, r := range filterRowRects(rows) {
			if !rows[i].heading && inside(x, y, r) {
				rows[i].pick()
				scroll = 0
				refreshSpools()
				return
			}
		}
		return
	}
	switch {
	case inside(x, y, orderButton()):
		var list []menuItem
		for i, name := range spoolOrders {
			list = append(list, menuItem{label: name, action: func() {
				stockView.Order = i
				refreshSpools()
			}})
		}
		popup(list)
	case inside(x, y, bookButton()):
		scanned(true)
	case y >= px(stockHeader):
		for i, e := range spoolList {
			r := spoolRow(i)
			switch {
			case !inside(x, y, r):
				continue
			case inside(x, y, minusButton(r)):
				bookSpool(e.ID, -1)
			case inside(x, y, plusButton(r)):
				bookSpool(e.ID, 1)
			case inside(x, y, editButton(r)):
				editSpool(e.ID)
			case inside(x, y, deleteButton(r)):
				deleteSpool(e.ID)
			}
			return
		}
	}
	repaint()
}

func stockMenu(x, y int) {
	if x < sideWidth() || y < px(stockHeader) {
		return
	}
	for i, e := range spoolList {
		if inside(x, y, spoolRow(i)) {
			popup([]menuItem{
				{label: "Bearbeiten …", action: func() { editSpool(e.ID) }},
				{},
				{label: "Löschen …", action: func() { deleteSpool(e.ID) }},
			})
			return
		}
	}
}

func bookSpool(id, n int) {
	stock.add(id, n)
	if i := stock.index(id); i >= 0 {
		e := stock.Spools[i]
		stockMessage, stockMarked = "✓ "+e.label()+": jetzt "+rolls(e.Count), id
	}
	storeSpools()
	refreshSpools()
}

func deleteSpool(id int) {
	i := stock.index(id)
	if i < 0 || openDialog("Filament löschen", "„"+stock.Spools[i].label()+"“ ganz aus der Liste löschen?\n\nWenn nur keine Rolle mehr da ist, reicht es, die Anzahl auf 0 zu setzen.",
		"Löschen", "Abbrechen", "", true, true) != 1 {
		return
	}
	stock.delete(id)
	storeSpools()
	refreshSpools()
}

func saveSpool(e Spool) {
	id := stock.put(e)
	storeSpools()
	stockMarked = id
	if i := stock.index(id); i >= 0 {
		stockMessage = "✓ Gespeichert: " + stock.Spools[i].label() + " (" + rolls(stock.Spools[i].Count) + ")"
	}
	refreshSpools()
}

func addSpool(barcode string) {
	e := Spool{Brand: presetBrands[0], Material: materials[0], Diameter: 1.75, Weight: 1000, Count: 1}
	if barcode != "" {
		e.Barcodes = []string{barcode}
	}
	if result, ok := spoolForm(e, "Filament hinzufügen"); ok {
		saveSpool(result)
	}
	focusBarcode()
}

func editSpool(id int) {
	i := stock.index(id)
	if i < 0 {
		return
	}
	e := stock.Spools[i]
	e.Barcodes = slices.Clone(e.Barcodes)
	if result, ok := spoolForm(e, "Filament bearbeiten"); ok {
		saveSpool(result)
	}
	focusBarcode()
}

// ---- Barcode: ein Scanner tippt die Nummer und drückt Enter.

func showBarcodeField() {
	if barcodeEdit == 0 {
		r := barcodeRect()
		barcodeEdit, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u("EDIT"))), 0, 0x40000000|0x10000000|0x80,
			uintptr(int(r.L)+px(12)), uintptr(int(r.T)+px(6)+topBar()), uintptr(int(r.R-r.L)-px(24)), uintptr(px(24)), window, 0, appInstance, 0)
		sendMessage.Call(barcodeEdit, wmSetFont, font, 1)
	}
}

func hideBarcodeField() {
	if barcodeEdit != 0 {
		destroyWindow.Call(barcodeEdit)
		barcodeEdit = 0
	}
}

func focusBarcode() {
	if filamentView && barcodeEdit != 0 {
		setFocus.Call(barcodeEdit)
	}
}

func scanned(enter bool) {
	code := strings.TrimSpace(editText(barcodeEdit))
	setText(barcodeEdit, "")
	if !enter || code == "" {
		repaint()
		return
	}
	if i := stock.byBarcode(code); i >= 0 {
		bookSpool(stock.Spools[i].ID, 1)
		return
	}
	addSpool(code)
}
