// Filament-Bibliothek: Seitenleiste mit Filtern, Tabelle, Barcode-Feld.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

var (
	stock        Stock
	stockView    spoolFilter
	spoolList    []Spool // gefiltert, sortiert und gruppiert
	listRows     []stockRow
	stockMessage string
	stockMarked  int // zuletzt gebuchte Rolle
	barcodeEdit  uintptr

	stockSideScroll int    // die Filter passen nicht in jedes Fenster
	sideMaterial    string // in der Seitenleiste aufgeklappt, immer nur eines
	sidePlaces      string // "drucker" oder "lager" aufgeklappt
)

func stockPath() string { return filepath.Join(filepath.Dir(configPath()), "filament.json") }

func loadSpools() {
	stockView.Order = max(0, min(config.SpoolOrder, len(spoolOrders)-1))
	s, err := loadStock(stockPath())
	if err != nil {
		// Die unlesbare Datei beiseitelegen, damit sie nicht überschrieben wird.
		_ = os.Rename(stockPath(), stockPath()+".defekt")
		alert("Der Filament-Bestand konnte nicht gelesen werden. Die Datei liegt jetzt als filament.json.defekt im Programmordner.\n\n" + err.Error())
		return
	}
	stock = s
	for _, p := range stock.printers() { // Rollen aus früheren Ständen auf Plätze legen
		stock.fillSlots(p)
	}
}

func storeSpools() {
	stock.tidy()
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
	stockView.Printers = stock.printers()
	if len(printerViews()) > 0 && stockSelecting {
		setStockSelecting(false)
	}
	closed := config.Collapsed
	if stockView.Term != "" { // Suchtreffer immer zeigen
		closed = nil
	}
	spoolList = filterSpools(stock.Spools, stockView, lowLimit())
	if stockView.Order == orderRecent {
		listRows = flatRows(spoolList)
	} else {
		spoolList, listRows = groupSpools(spoolList, closed)
	}
	placeSearch()
	updateScroll()
	repaint()
}

// ---- Anordnung

func barcodeRect() rect {
	l := sideWidth() + px(16) + px(216)
	return rc(l, toolTop(), l+px(280), toolBottom())
}
func bookButton() rect {
	r := barcodeRect()
	return rc(int(r.R)+px(8), toolTop(), int(r.R)+px(108), toolBottom())
}
func orderButton() rect {
	l := sideWidth() + px(16)
	return rc(l, toolTop(), l+px(140), toolBottom())
}

// Die Knöpfe der Filament-Bibliothek stehen rechts; in schmalen Fenstern
// rutschen sie in die Zeile darunter.
func narrowStock() bool {
	w, _ := clientSize()
	return w < px(1630)
}
func addButton() rect {
	w, _ := clientSize()
	y, h := toolTop(), toolBottom()-toolTop()
	if narrowStock() {
		y, h = px(56), px(32)
	}
	return rc(w-px(216), y, w-px(16), y+h)
}
func importButton() rect {
	r := addButton()
	return rc(int(r.L)-px(130), int(r.T), int(r.L)-px(10), int(r.B))
}
func syncButton() rect {
	r := importButton()
	return rc(int(r.L)-px(160), int(r.T), int(r.L)-px(10), int(r.B))
}
func mixerButton() rect {
	r := syncButton()
	return rc(int(r.L)-px(110), int(r.T), int(r.L)-px(10), int(r.B))
}
func spoolSearchBox() rect {
	w, _ := clientSize()
	l := int(bookButton().R) + px(76)
	right := w - px(16)
	if !narrowStock() {
		right = int(mixerButton().L) - px(10)
	}
	return rc(l, toolTop(), max(l+px(144), right), toolBottom())
}

const stockHeader = 124 // bis hier reicht der feste Kopf

// listRect: Fläche einer Listenzeile, top ab dem Beginn der Liste.
func listRect(top, height int) rect {
	w, _ := clientSize()
	y := px(stockHeader+top) - scroll
	return rc(sideWidth()+px(16), y, w-px(16), y+px(height))
}
func spoolRow(r stockRow) rect { return listRect(r.top, rowSpool-6) }

// Spalten von rechts gezählt, der Name bekommt den Rest. In schmalen Fenstern
// entfallen Durchmesser und Status.
func wideRow(r rect) bool { return int(r.R-r.L) >= px(1080) }

func spoolCol(r rect, right, width int) rect {
	x := int(r.R) - px(right)
	return rc(x, int(r.T), x+px(width), int(r.B))
}
func statusWidth(r rect) int {
	if wideRow(r) {
		return 130
	}
	return 0
}
func sizeWidth(r rect) int {
	if wideRow(r) {
		return 80
	}
	return 0
}
func colStatus(r rect) rect { return spoolCol(r, 220, 120) }
func colCount(r rect) rect  { return spoolCol(r, 220+statusWidth(r), 120) }
func colRest(r rect) rect   { return spoolCol(r, 410+statusWidth(r), 170) }
func colSize(r rect) rect   { return spoolCol(r, 410+statusWidth(r)+sizeWidth(r), sizeWidth(r)) }
func colMaterial(r rect) rect {
	return spoolCol(r, 520+statusWidth(r)+sizeWidth(r), 100)
}
func colBrand(r rect) rect { return spoolCol(r, 640+statusWidth(r)+sizeWidth(r), 110) }

// Summenspalten ganz rechts (nur Kopf und Überschriften; in den Zeilen stehen dort die Knöpfe).
func colGroupCount(r rect) rect { return spoolCol(r, 170, 76) }
func colGroupGrams(r rect) rect { return spoolCol(r, 86, 80) }

const rightLine = 0x2 | 0x4 | 0x20 // rechtsbündig, mittig, eine Zeile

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
	content := px(stockHeader + rowsHeight(listRows) + 8)
	if views := printerViews(); len(views) > 0 {
		_, height := printerLayout(views)
		content = px(stockHeader) + height
	}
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
	sub     bool // Sorte unter einem Material
	active  bool
	count   int
	plain   bool // ohne Anzahl
	pick    func()
	group   string // gehört zum aufgeklappten Material: gemeinsamer Rahmen
	toggle  func() // Knopf rechts: Pfeil beim Material, Priorität beim Lagerort
	badge   string // z. B. "P1"
	amount  string // statt der Anzahl, z. B. "3/4"
	over    bool   // mehr Rollen als Plätze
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
	head("Marke")
	for _, b := range append([]string{""}, stock.brands()...) {
		label := b
		if b == "" {
			label = "Alle"
		}
		rows = append(rows, filterRow{label: label, active: stockView.Brand == b,
			count: count(func(e Spool) bool { return b == "" || strings.EqualFold(e.Brand, b) }), pick: func() { stockView.Brand = b }})
	}
	head("Material")
	rows = append(rows, filterRow{label: "Alle", active: stockView.Material == "",
		count: len(stock.Spools), pick: func() { stockView.Material, stockView.Series = "", "" }})
	for i, m := range materials {
		// Die selteneren Materialien nur zeigen, wenn etwas davon im Bestand ist.
		if i >= 3 && stockView.Material != m && count(func(e Spool) bool { return e.Material == m }) == 0 {
			continue
		}
		kinds, open, group := seriesOf(stock.Spools, m), sideMaterial == m, ""
		row := filterRow{label: m, active: stockView.Material == m && stockView.Series == "",
			count: count(func(e Spool) bool { return e.Material == m })}
		row.pick = func() {
			// Wie im Ordnerbaum: auswählen klappt auf, ein zweiter Klick wieder zu.
			again := stockView.Material == m && stockView.Series == "" && sideMaterial == m
			stockView.Material, stockView.Series = m, ""
			sideMaterial = m
			if again || len(kinds) == 0 {
				sideMaterial = ""
			}
			openGroups(m)
		}
		if len(kinds) > 0 {
			row.toggle = func() {
				if sideMaterial == m {
					sideMaterial = ""
				} else {
					sideMaterial = m
				}
			}
		}
		if open && len(kinds) > 0 {
			row.group, group = m, m
		}
		rows = append(rows, row)
		if !open {
			continue
		}
		for _, sr := range kinds { // Sorten eingerückt darunter
			rows = append(rows, filterRow{label: sr, sub: true, group: group, active: stockView.Material == m && stockView.Series == sr,
				count: count(func(e Spool) bool { return e.Material == m && e.Series == sr }),
				pick: func() {
					stockView.Material, stockView.Series = m, sr
					openGroups(m, m+"/"+sr)
				}})
		}
	}
	head("Bestand")
	for state, label := range stockStates {
		if state == stockLow && lowLimit() == 0 {
			continue
		}
		n := len(filterSpools(stock.Spools, spoolFilter{State: state}, lowLimit()))
		rows = append(rows, filterRow{label: label, active: stockView.State == state, count: n, pick: func() { stockView.State = state }})
	}
	head("Lagerort")
	rows = append(rows, filterRow{label: "Alle", active: stockView.Place == "", count: len(stock.Spools), pick: func() { stockView.Place = "" }})
	printers := stock.printers()
	at := func(filter string) int {
		f := spoolFilter{Place: filter, Printers: printers}
		return count(func(e Spool) bool { return f.atPlace(e.Location) })
	}
	category := func(key, label, filter string) {
		open := sidePlaces == key
		row := filterRow{label: label, active: stockView.Place == filter, count: at(filter)}
		if open {
			row.group = key
		}
		row.pick = func() { // wie im Ordnerbaum
			again := stockView.Place == filter && sidePlaces == key
			stockView.Place, sidePlaces = filter, key
			if again {
				sidePlaces = ""
			}
		}
		row.toggle = func() {
			if sidePlaces == key {
				sidePlaces = ""
			} else {
				sidePlaces = key
			}
		}
		rows = append(rows, row)
		if !open {
			return
		}
		list := stock.stores()
		if key == "drucker" {
			list = printers
		}
		for _, p := range list {
			rows = append(rows, filterRow{label: p, sub: true, group: key, active: stockView.Place == p,
				pick: func() { stockView.Place = p }, amount: placeCount(p), over: stock.overfull(p), badge: "…",
				toggle: func() { popup(placeMenu(p)) }})
		}
		if key == "lager" {
			rows = append(rows, filterRow{label: "Ohne Ort", sub: true, group: key, active: stockView.Place == noPlace,
				count: at(noPlace), pick: func() { stockView.Place = noPlace }})
		}
	}
	category("drucker", "Drucker", filterPrinters)
	category("lager", "Lager", filterStores)
	rows = append(rows, filterRow{label: "Orte bearbeiten …", plain: true, pick: editPlaces})
	return rows
}

func filterRowRects(rows []filterRow) []rect {
	list := make([]rect, len(rows))
	y := px(8) - stockSideScroll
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

// filterArrow: die Fläche des Pfeils am rechten Rand einer Zeile.
func filterArrow(r rect) rect {
	return rc(int(r.R)-px(32), int(r.T)+px(3), int(r.R)-px(6), int(r.B)-px(3))
}

// scrollFilters rollt die Seitenleiste, bis die letzte Zeile sichtbar ist.
func scrollFilters(by int) {
	_, h := clientSize()
	rects := filterRowRects(filterRows())
	end := int(rects[len(rects)-1].B) + stockSideScroll + px(8)
	stockSideScroll = max(0, min(stockSideScroll+by, end-h))
	repaint()
}

// ---- Zeichnen

func drawStock(dc uintptr) {
	w, h := clientSize()
	side := sideWidth()
	hoverOff = false
	// Zuerst die Zeilen, danach der feste Kopf darüber.
	views := printerViews()
	rows := listRows
	if len(views) > 0 {
		rows = nil
		drawPrinters(dc, views)
	}
	for _, row := range rows {
		r := listRect(row.top, row.height)
		if int(r.B) < px(stockHeader) || int(r.T) > h {
			continue
		}
		if row.spool < 0 {
			drawStockHeading(dc, r, row)
			continue
		}
		hoverOff = int(mouse.Y) < px(stockHeader)
		drawSpoolRow(dc, spoolRow(row), spoolList[row.spool])
	}
	hoverOff = false
	box(dc, rc(side, 0, w, px(stockHeader-4)), col(cBack))
	order := spoolOrders[stockView.Order]
	if stockView.Order == orderRecent {
		order = "Neueste" // der volle Name passt nicht auf den Knopf
	}
	greyButton(dc, orderButton(), order+"  ▾", fontBold)
	for _, field := range []rect{barcodeRect(), searchBox()} {
		roundBox(dc, field, col(cCard), smallRadius())
		roundFrame(dc, field, int32(max(1, px(1))), ref(mix(theme[cCard], theme[cText], 18)), smallRadius())
	}
	button(dc, bookButton(), "Einbuchen")
	text(dc, "Barcode", rc(int(barcodeRect().L)-px(64), toolTop(), int(barcodeRect().L)-px(6), toolBottom()), font, on(theme[cBack]), leftLine)
	text(dc, "Suche", rc(int(searchBox().L)-px(60), toolTop(), int(searchBox().L)-px(6), toolBottom()), font, on(theme[cBack]), leftLine)
	total, weight := 0, 0
	for _, e := range spoolList {
		total += e.Count
		weight += e.grams()
	}
	entries := fmt.Sprintf("%d Einträge", len(spoolList))
	if len(spoolList) == 1 {
		entries = "1 Eintrag"
	}
	status := entries + "   •   " + rolls(total) + "   •   " + weightText(weight)
	if stockMessage != "" {
		status += "   •   " + stockMessage
	} else {
		status += "   •   Barcode scannen und Enter drücken"
	}
	right := w - px(16)
	if narrowStock() {
		right = int(mixerButton().L) - px(10)
	}
	switch {
	case stockSelecting:
		drawStockBar(dc)
	case len(spoolList) > 0 && len(views) == 0:
		greyButton(dc, stockPickButton(), "Mehrere auswählen", fontBold)
		text(dc, status, rc(int(stockPickButton().R)+px(12), px(60), right, px(86)), font, muted(), leftLine)
	default:
		text(dc, status, rc(side+px(16), px(60), right, px(86)), font, muted(), leftLine)
	}
	greyButton(dc, mixerButton(), "Mischer", fontBold)
	greyButton(dc, syncButton(), "Handy-Abgleich", fontBold)
	greyButton(dc, importButton(), "Importieren", fontBold)
	button(dc, addButton(), "+  Filament hinzufügen")
	if len(views) == 0 {
		drawListHead(dc)
	}

	box(dc, rc(0, 0, side, h), col(cSide))
	entriesAt := filterRows()
	rects := filterRowRects(entriesAt)
	groupFill := mix(theme[cSide], theme[cText], 4)
	groupLine := ref(mix(theme[cSide], theme[cText], 16))
	frames := map[string]rect{}     // je aufgeklapptem Zweig ein Rahmen
	for i, row := range entriesAt { // erst die Fläche darunter
		if row.group == "" {
			continue
		}
		f, ok := frames[row.group]
		if !ok {
			f = rects[i]
			f.T -= int32(px(1))
		}
		f.B = rects[i].B + int32(px(1))
		frames[row.group] = f
	}
	for _, f := range frames {
		roundBox(dc, f, ref(groupFill), smallRadius())
	}
	for i, row := range entriesAt {
		r := rects[i]
		if row.heading {
			text(dc, row.label, rc(int(r.L)+px(6), int(r.T), int(r.R), int(r.B)), fontBold, muted(), leftLine)
			continue
		}
		fill := theme[cSide]
		if row.group != "" {
			fill = groupFill
			if row.sub { // Trennlinie über jeder Sorte
				box(dc, rc(int(r.L)+px(10), int(r.T)-px(1), int(r.R)-px(10), int(r.T)-px(1)+max(1, px(1))), groupLine)
			}
		}
		if row.active {
			fill = mix(theme[cSide], theme[cAccent], 24)
		}
		hoverFill(dc, r, fill)
		if row.active {
			roundFrame(dc, r, int32(max(1, px(1))), ref(mix(theme[cSide], theme[cAccent], 60)), smallRadius())
		}
		indent, color, face := px(16), on(theme[cSide]), font
		if row.group != "" && !row.sub { // Name des offenen Materials
			color, face = col(cAccent), fontBold
		}
		if row.sub {
			indent = px(34)
			if !row.active {
				color = muted()
			}
		}
		text(dc, row.label, rc(int(r.L)+indent, int(r.T), int(r.R)-px(82), int(r.B)), face, color, leftLine)
		if !row.plain { // rechts bleibt Platz für den Pfeil, damit die Zahlen untereinander stehen
			amount, tint := row.amount, muted()
			if amount == "" {
				amount = fmt.Sprint(row.count)
			}
			if row.over {
				tint = col(cLow)
			}
			text(dc, amount, rc(int(r.R)-px(82), int(r.T), int(r.R)-px(36), int(r.B)), font, tint, 0x2|0x4|0x20)
		}
		if row.badge != "" {
			a := filterArrow(r)
			zone(a)
			if hovered(a) {
				roundBox(dc, a, ref(mix(theme[cSide], theme[cAccent], 60)), px(6))
			}
			roundFrame(dc, a, int32(max(1, px(1))), ref(mix(theme[cSide], theme[cText], 22)), px(6))
			text(dc, row.badge, a, font, on(theme[cSide]), centered)
		} else if row.toggle != nil {
			glyph := "\uE76C"
			if row.group != "" {
				glyph = "\uE70D"
			}
			a := filterArrow(r)
			zone(a)
			if hovered(a) {
				roundBox(dc, a, ref(mix(theme[cSide], theme[cAccent], 60)), px(6))
			}
			text(dc, glyph, a, iconFont, on(theme[cSide]), centered)
		}
	}
	for _, f := range frames {
		roundFrame(dc, f, int32(max(1, px(1))), groupLine, smallRadius())
	}
}

func toggleGroup(key string) {
	if stockView.Term != "" {
		return
	}
	if i := slices.Index(config.Collapsed, key); i >= 0 {
		config.Collapsed = slices.Delete(config.Collapsed, i, i+1)
	} else {
		config.Collapsed = append(config.Collapsed, key)
	}
	store()
	refreshSpools()
}

// openGroups klappt auf, was gerade gezeigt werden soll.
func openGroups(keys ...string) {
	before := len(config.Collapsed)
	config.Collapsed = slices.DeleteFunc(config.Collapsed, func(k string) bool { return slices.Contains(keys, k) })
	if len(config.Collapsed) != before {
		store()
	}
}

// revealSpool: ein gerade gebuchter Eintrag soll zu sehen sein.
func revealSpool(id int) {
	if i := stock.index(id); i >= 0 {
		main, sub := groupKeys(stock.Spools[i])
		openGroups(main, sub)
	}
}

// foldArea: der Pfeil vor einer Überschrift.
func foldArea(r rect) rect { return rect{r.L, r.T, r.L + int32(px(30)), r.B} }

// drawStockHeading: Material groß mit Trennlinie, Sorte darunter kleiner.
func drawStockHeading(dc uintptr, r rect, row stockRow) {
	bottom := int(r.B) - px(4)
	hoverFill(dc, rc(int(r.L), bottom-px(26), int(r.R), bottom), theme[cBack])
	glyph := "\uE70D"
	if row.closed {
		glyph = "\uE76C"
	}
	text(dc, glyph, rc(int(r.L), bottom-px(26), int(r.L)+px(22), bottom), iconFont, muted(), centered)
	label := rc(int(r.L)+px(34), bottom-px(26), int(r.R)-px(250), bottom)
	if row.main {
		label.L = r.L + int32(px(26))
		text(dc, row.title, label, fontBold, col(cAccent), leftLine)
		box(dc, rc(int(r.L), bottom, int(r.R), bottom+max(1, px(2))), ref(mix(theme[cBack], theme[cText], 22)))
	} else {
		text(dc, row.title, label, fontBold, on(theme[cBack]), leftLine)
	}
	// Rechtsbündig in zwei Spalten, damit die Zahlen untereinander stehen.
	line := rc(int(r.L), int(label.T), int(r.R), bottom)
	text(dc, strconv.Itoa(row.rolls), colGroupCount(line), font, muted(), rightLine)
	text(dc, weightText(row.grams), colGroupGrams(line), font, muted(), rightLine)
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
	indent := 0
	if stockSelecting { // Kästchen vor der Farbe
		indent = px(34)
		check := rc(int(r.L)+px(12), int(r.T)+px(15), int(r.L)+px(32), int(r.T)+px(35))
		if stockChecked[e.ID] {
			roundFrame(dc, r, int32(px(2)), col(cAccent), smallRadius())
			roundBox(dc, check, col(cAccent), px(5))
			text(dc, "\uE73E", check, iconFont, on(theme[cAccent]), centered)
		} else {
			roundFrame(dc, check, int32(max(1, px(2))), muted(), px(5))
		}
	}
	drawSwatch(dc, rc(int(r.L)+px(12)+indent, int(r.T)+px(11), int(r.L)+px(40)+indent, int(r.B)-px(11)), c)
	name := rc(int(r.L)+px(52)+indent, int(r.T), int(colBrand(r).L)-px(8), int(r.B))
	title := e.Color
	if title == "" {
		title = e.Hex
	}
	under := e.Note
	if e.Location != "" {
		under = strings.TrimSuffix(stock.placeLabel(e)+" · "+e.Note, " · ")
	}
	if under == "" {
		text(dc, title, name, fontBold, textColor, leftLine)
	} else {
		text(dc, title, rect{name.L, name.T + int32(px(4)), name.R, name.T + int32(px(26))}, fontBold, textColor, leftLine)
		text(dc, under, rect{name.L, name.T + int32(px(26)), name.R, name.B - int32(px(4))}, font, muted(), leftLine)
	}
	cell := func(s string, area rect) { text(dc, s, area, font, textColor, leftLine) }
	cell(e.Brand, colBrand(r))
	cell(e.kind(), colMaterial(r))
	if wideRow(r) {
		cell(sizeText(e.Diameter), colSize(r))
	}
	drawRest(dc, colRest(r), e, textColor)
	if !stockSelecting {
		greyButton(dc, minusButton(r), "−", fontBold)
		greyButton(dc, plusButton(r), "+", fontBold)
	}
	text(dc, fmt.Sprint(e.Count), rc(int(minusButton(r).R), int(r.T), int(plusButton(r).L), int(r.B)), fontBold, textColor, centered)
	if wideRow(r) {
		switch {
		case e.Count == 0:
			text(dc, "nicht vorrätig", colStatus(r), fontBold, col(cMissing), leftLine)
		case low(gramsOf(stock.Spools, e), lowLimit()):
			text(dc, "⚠ wird knapp", colStatus(r), fontBold, col(cLow), leftLine)
		case e.open() && hasFull(stock.Spools, e):
			text(dc, "angebrochen", colStatus(r), font, textColor, leftLine)
		case e.open(): // keine volle Rolle mehr
			text(dc, "angebrochen", colStatus(r), fontBold, col(cOpen), leftLine)
		default:
			text(dc, "vorrätig", colStatus(r), font, textColor, leftLine)
		}
	}
	if !stockSelecting {
		iconButton(dc, editButton(r), "\uE70F")
		iconButton(dc, deleteButton(r), "\uE74D")
	}
}

// barBed: der dunkle Grund unter einem Restbalken.
func barBed(dc uintptr, r rect) {
	roundBox(dc, rect{r.L - 1, r.T - 1, r.R + 1, r.B + 1}, ref(mix(theme[cCard], theme[cText], 35)), px(4))
	roundBox(dc, r, ref(mix(theme[cCard], 0x101014, 75)), px(3))
}

// drawRest: "750 g / 1000 g" mit Balken; bei mehreren vollen gilt das je Spule.
func drawRest(dc uintptr, area rect, e Spool, textColor uintptr) {
	rest := e.Rest
	if e.Count == 0 {
		rest = 0
	}
	l, r := int(area.L), int(area.R)-px(20)
	text(dc, weightText(rest)+" / "+weightText(e.Weight), rc(l, int(area.T)+px(6), r, int(area.T)+px(28)), font, textColor, leftLine)
	bar := rc(l, int(area.T)+px(33), r, int(area.T)+px(39))
	barBed(dc, bar)
	if rest > 0 {
		color := theme[barColor(rest, config.steps())]
		fill := bar
		fill.R = fill.L + int32(max(px(6), int(bar.R-bar.L)*rest/e.Weight))
		roundBox(dc, fill, ref(color), px(3))
	}
}

func sizeText(d float64) string { return strings.Replace(fmt.Sprintf("%.2f mm", d), ".", ",", 1) }

func weightText(g int) string {
	return fmt.Sprintf("%d g", g)
}

// ---- Bedienung

func stockClick(x, y int) {
	stockMessage = ""
	defer focusBarcode() // tut im Auswahlmodus nichts
	if x < sideWidth() {
		rows := filterRows()
		for i, r := range filterRowRects(rows) {
			if !rows[i].heading && inside(x, y, r) {
				if rows[i].toggle != nil && inside(x, y, filterArrow(r)) {
					rows[i].toggle() // nur auf- oder zuklappen, der Filter bleibt
				} else {
					rows[i].pick()
					scroll = 0
					refreshSpools()
				}
				scrollFilters(0)
				return
			}
		}
		return
	}
	if stockSelecting && (y >= px(stockHeader) || inside(x, y, stockBar(0)) || inside(x, y, stockBar(1)) || inside(x, y, stockBar(2)) || inside(x, y, stockBar(3))) {
		clickStockSelect(x, y)
		return
	}
	switch {
	case !stockSelecting && len(printerViews()) == 0 && len(spoolList) > 0 && inside(x, y, stockPickButton()):
		setStockSelecting(true)
		return
	case inside(x, y, orderButton()):
		var list []menuItem
		for i, name := range spoolOrders {
			list = append(list, menuItem{label: name, action: func() {
				stockView.Order, config.SpoolOrder = i, i
				store()
				scroll = 0
				refreshSpools()
			}})
		}
		popup(list)
	case inside(x, y, bookButton()):
		scanned(true)
	case inside(x, y, addButton()):
		addSpool("")
	case inside(x, y, mixerButton()):
		showMixer()
	case inside(x, y, syncButton()):
		syncDialog()
	case inside(x, y, importButton()):
		importSpools()
	case y >= px(stockHeader) && len(printerViews()) > 0:
		clickPrinters(x, y)
		return
	case y >= px(stockHeader):
		for _, row := range listRows {
			if row.spool < 0 {
				if inside(x, y, listRect(row.top, row.height)) {
					toggleGroup(row.key)
					return
				}
				continue
			}
			r, e := spoolRow(row), spoolList[row.spool]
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
	if x < sideWidth() { // Rechtsklick auf einen Lagerort
		rows := filterRows()
		for i, r := range filterRowRects(rows) {
			if rows[i].badge != "" && inside(x, y, r) {
				rows[i].toggle()
				return
			}
		}
		return
	}
	if y < px(stockHeader) {
		return
	}
	if len(printerViews()) > 0 {
		menuPrinters(x, y)
		return
	}
	for _, row := range listRows {
		if row.spool >= 0 && inside(x, y, spoolRow(row)) {
			e := spoolList[row.spool]
			if stockSelecting {
				return
			}
			popup([]menuItem{
				{label: "Bearbeiten …", action: func() { editSpool(e.ID) }},
				{label: "Mehrere auswählen", action: func() {
					setStockSelecting(true)
					stockChecked[e.ID] = true
					repaint()
				}},
				{label: "Verlegen", sub: moveItems(e)},
				{},
				{label: "Löschen …", action: func() { deleteSpool(e.ID) }},
			})
			return
		}
	}
}

func bookSpool(id, n int) { booked(stock.add(id, n)) }

// booked meldet eine Buchung und speichert.
func booked(id int) {
	if i := stock.index(id); i >= 0 {
		e := stock.Spools[i]
		stockMessage, stockMarked = "✓ "+e.label()+": jetzt "+rolls(rollsOf(stock.Spools, e)), id
		revealSpool(id)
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
	if e.ID == 0 {
		e.Added = time.Now().Unix()
	}
	// Neuer Ort bei mehreren Rollen: alle oder nur eine?
	one, place := false, e.Location
	if i := stock.index(e.ID); e.ID != 0 && i >= 0 && e.Count > 1 && stock.Spools[i].Location != place {
		switch openDialog("Lagerort", fmt.Sprintf("Sollen alle %d Rollen nach „%s“ oder nur eine?", e.Count, placeText(place)),
			fmt.Sprintf("Alle %d", e.Count), "Nur eine", "Abbrechen", false, false) {
		case 2:
			one, e.Location = true, stock.Spools[i].Location
		case 0:
			e.Location = stock.Spools[i].Location
		}
	}
	if i := stock.index(e.ID); e.ID != 0 && i >= 0 && stock.Spools[i].Location != e.Location {
		e.Slot = 0
	}
	id := stock.put(e)
	if one {
		id = stock.move(id, 1, place)
	}
	stock.fillSlots(place)
	storeSpools()
	stockMarked = id
	revealSpool(id)
	if i := stock.index(id); i >= 0 {
		stockMessage = "✓ Gespeichert: " + stock.Spools[i].label() + " (" + rolls(rollsOf(stock.Spools, stock.Spools[i])) + ")" + fullHint(place)
	}
	refreshSpools()
}

func addSpool(barcode string) {
	e := Spool{Brand: presetBrands[0], Material: materials[0], Diameter: 1.75, Weight: 1000, Rest: 1000, Count: 1}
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

// importSpools liest eine Datei im Format von filament.json.
func importSpools() {
	buf := make([]uint16, 32768)
	pattern := utf16.Encode([]rune("Filament-Bestand (*.json)\x00*.json\x00\x00"))
	o := openName{Owner: window, Filter: &pattern[0], File: &buf[0], MaxFile: uint32(len(buf)),
		Title: u("Filament-Bestand importieren"), Flags: 0x1000 | 0x800 | 0x8}
	o.Size = uint32(unsafe.Sizeof(o))
	if ok, _, _ := openFileName.Call(uintptr(unsafe.Pointer(&o))); ok == 0 {
		return
	}
	in, err := loadStock(syscall.UTF16ToString(buf))
	if err != nil || len(in.Spools) == 0 {
		notice("Import", "Diese Datei enthält keinen lesbaren Filament-Bestand.")
		return
	}
	answer := 1
	if len(stock.Spools) > 0 {
		answer = openDialog("Import", fmt.Sprintf("%d Einträge gefunden.\n\n„Hinzufügen“ ergänzt deinen Bestand. „Ersetzen“ tauscht ihn komplett aus; der alte wird als filament.json.vorher aufgehoben.", len(in.Spools)),
			"Hinzufügen", "Ersetzen", "Abbrechen", false, true)
	}
	switch answer {
	case 1:
	case 2:
		if err := saveStock(stockPath()+".vorher", stock); err != nil {
			alert("Der alte Bestand konnte nicht gesichert werden: " + err.Error())
			return
		}
		stock = Stock{}
	default:
		return
	}
	stock.merge(in)
	storeSpools()
	stockMarked, stockMessage = 0, fmt.Sprintf("✓ %d Einträge importiert", len(in.Spools))
	refreshSpools()
}

// ---- Barcode: ein Scanner tippt die Nummer und drückt Enter.

func showBarcodeField() {
	if barcodeEdit == 0 {
		r := barcodeRect()
		barcodeEdit, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u("EDIT"))), 0, 0x40000000|0x10000000|0x80,
			uintptr(int(r.L)+px(12)), uintptr(int(r.T)+px(8)+topBar()), uintptr(int(r.R-r.L)-px(24)), uintptr(px(24)), window, 0, appInstance, 0)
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
	if filamentView && barcodeEdit != 0 && !stockSelecting {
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
		// Nur Eingescanntes rückt nach vorne; bei „+“ spränge sonst die Zeile unter der Maus weg.
		id := stock.add(stock.Spools[i].ID, 1)
		if i := stock.index(id); i >= 0 {
			stock.Spools[i].Added = time.Now().Unix()
		}
		booked(id)
		return
	}
	addSpool(code)
}

// drawListHead: die Spaltenüberschriften der Liste.
func drawListHead(dc uintptr) {
	w, _ := clientSize()
	side := sideWidth()
	head := listRect(0, rowSpool)
	head.T, head.B = int32(px(92)), int32(px(118))
	title := func(label string, r rect) { text(dc, label, r, fontBold, muted(), leftLine) }
	title("Farbe", rc(int(head.L)+px(52), int(head.T), int(colBrand(head).L), int(head.B)))
	title("Marke", colBrand(head))
	title("Material", colMaterial(head))
	if wideRow(head) {
		title("Ø", colSize(head))
	}
	title("Rest", colRest(head))
	title("Anzahl", colCount(head))
	if wideRow(head) {
		title("Status", colStatus(head))
	}
	// Die Summen der Überschriften haben eigene Spalten.
	text(dc, "Anzahl", colGroupCount(head), fontBold, muted(), rightLine)
	text(dc, "Menge", colGroupGrams(head), fontBold, muted(), rightLine)
	box(dc, rc(int(head.L), int(head.B), int(head.R), int(head.B)+max(1, px(1))), ref(mix(theme[cBack], theme[cText], 22)))
	if len(spoolList) == 0 {
		empty := "Noch kein Filament erfasst. Oben rechts auf „+ Filament hinzufügen“ klicken."
		if len(stock.Spools) > 0 {
			empty = "Kein Filament passt zu Suche und Filter."
		}
		text(dc, empty, rc(side, px(stockHeader+20), w, px(stockHeader+80)), font, muted(), centered)
	}
}
