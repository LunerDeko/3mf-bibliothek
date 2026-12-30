// Drucker-Ansicht: die Plätze als Blöcke, ähnlich wie in Bambu Studio.
package main

import (
	"fmt"
	"slices"
	"strings"
)

// printerViews: die Drucker, die gerade grafisch gezeigt werden; leer: die Liste.
func printerViews() []string {
	switch p := stockView.Place; {
	case p == filterPrinters:
		return stock.printers()
	case p != "" && p != noPlace && p != filterStores && slices.Contains(stock.places(), p) && stock.isPrinter(p):
		return []string{p}
	}
	return nil
}

// printerItem: eine Fläche der Ansicht.
type printerItem struct {
	area    rect
	kind    int
	printer string
	slot    int // Platz, 0: ohne
	id      int // Eintrag darauf, 0: leer
	unit    int // Einheit eines Blocks oder Platzes
}

const (
	itemCard = iota
	itemTitle
	itemSettings
	itemBlock
	itemSlot
	itemLoose // Rolle ohne Platz
	itemHint
)

const (
	cardPad   = 14
	cardGap   = 14
	cardTitle = 42
	cardMin   = 320 // damit Name und Knopf nebeneinander passen
	looseH    = 40
)

// printerLayout ordnet die Drucker nebeneinander an; die zweite Zahl ist die Höhe.
func printerLayout(views []string) (items []printerItem, height int) {
	if len(views) == 0 {
		return nil, 0
	}
	w, _ := clientSize()
	left := sideWidth() + px(16)
	// Gerechnet wird unskaliert, gezeichnet mit der Anzeigegröße.
	avail := max(cardMin+2*cardPad, (w-left-px(16))*100/max(1, px(100)))
	type card struct {
		blocks      []blockBox
		loose       []int
		wide, tall  int // Inhalt
		blockHeight int
	}
	cards := make([]card, len(views))
	widths, heights := make([]int, len(views)), make([]int, len(views))
	for n, p := range views {
		c := &cards[n]
		units := stock.info(p).Units
		c.blocks, c.wide, c.blockHeight = layoutUnits(units, avail-2*cardPad)
		if len(units) == 0 {
			c.blockHeight = 30
		}
		for _, e := range stock.Spools {
			if e.Location == p && e.Slot == 0 && e.Count > 0 {
				c.loose = append(c.loose, e.ID)
			}
		}
		c.tall = cardTitle + c.blockHeight
		if len(c.loose) > 0 {
			c.tall += 10 + len(c.loose)*looseH
		}
		widths[n], heights[n] = max(c.wide, cardMin)+2*cardPad, c.tall+2*cardPad
	}
	places, total := flowCards(widths, heights, avail, cardGap)
	y := px(stockHeader) - scroll
	for n, p := range views {
		c, at := cards[n], places[n]
		area := func(x, top, width, high int) rect {
			return rc(left+px(x), y+px(top), left+px(x+width), y+px(top+high))
		}
		add := func(kind int, r rect, slot, id, unit int) {
			items = append(items, printerItem{r, kind, p, slot, id, unit})
		}
		add(itemCard, area(at.X, at.Y, at.W, at.H), 0, 0, 0)
		x, top, inner := at.X+cardPad, at.Y+cardPad, at.W-2*cardPad
		add(itemTitle, area(x, top, inner-160, 32), 0, 0, 0)
		add(itemSettings, area(x+inner-150, top, 150, 32), 0, 0, 0)
		top += cardTitle
		if len(c.blocks) == 0 {
			add(itemHint, area(x, top, inner, 30), 0, 0, 0)
		}
		shift := x + (inner-c.wide)/2
		for _, b := range c.blocks {
			add(itemBlock, area(shift+b.X, top+b.Y, b.W, b.H), 0, 0, b.Unit)
			for _, s := range b.Slots {
				id := 0
				if i := stock.occupant(p, s.Slot); i >= 0 {
					id = stock.Spools[i].ID
				}
				add(itemSlot, area(shift+s.X, top+s.Y, s.W, s.H), s.Slot, id, b.Unit)
			}
		}
		top += c.blockHeight + 10
		for _, id := range c.loose {
			add(itemLoose, area(x, top, min(inner, 300), 34), 0, id, 0)
			top += looseH
		}
	}
	return items, px(total)
}

func spoolTitle(e Spool) string {
	if e.Color != "" {
		return e.Color
	}
	return e.Hex
}

func drawPrinters(dc uintptr, views []string) {
	items, _ := printerLayout(views)
	_, h := clientSize()
	for _, it := range items {
		r := it.area
		if int(r.B) < px(stockHeader) || int(r.T) > h {
			continue
		}
		hoverOff = int(mouse.Y) < px(stockHeader)
		switch it.kind {
		case itemCard:
			roundFrame(dc, r, int32(max(1, px(1))), ref(mix(theme[cBack], theme[cText], 14)), cardRadius())
		case itemTitle:
			total := stock.capacity(it.printer)
			s := it.printer
			if total > 0 {
				s += fmt.Sprintf("   %d/%d", stock.held(it.printer), total)
			}
			text(dc, s, r, fontBold, col(cAccent), leftLine|0x8000)
		case itemSettings:
			greyButton(dc, r, "Einstellungen ▾", fontBold)
		case itemHint:
			text(dc, "Noch keine Einheit. Über „Einstellungen“ eine hinzufügen.", r, font, muted(), leftLine)
		case itemBlock:
			roundBox(dc, r, col(cCard), cardRadius())
		case itemSlot:
			drawSlot(dc, it)
		case itemLoose:
			if i := stock.index(it.id); i >= 0 {
				e := stock.Spools[i]
				greyButton(dc, r, "", font)
				c, _ := parseHex(e.Hex)
				drawSwatch(dc, rc(int(r.L)+px(8), int(r.T)+px(7), int(r.L)+px(28), int(r.B)-px(7)), c)
				label := "Ohne Platz: " + spoolTitle(e)
				if e.Count > 1 {
					label += fmt.Sprintf(" ×%d", e.Count)
				}
				text(dc, label, rc(int(r.L)+px(36), int(r.T), int(r.R)-px(8), int(r.B)), font, on(theme[cCard]), leftLine|0x8000)
			}
		}
	}
	hoverOff = false
	drawSlotDrag(dc, items)
}

// drawSlot: Platzname, Restbalken und darunter die Spule in ihrer Farbe.
func drawSlot(dc uintptr, it printerItem) {
	r := it.area
	l, t, right, bottom := int(r.L), int(r.T), int(r.R), int(r.B)
	text(dc, stock.slotName(it.printer, it.slot), rc(l, t, right, t+px(20)), fontBold, muted(), centered)
	bar := rc(l+px(6), t+px(22), right-px(6), t+px(28))
	body := rc(l, t+px(32), right, bottom)
	roundBox(dc, bar, ref(mix(theme[cCard], theme[cText], 16)), px(3))
	i := stock.index(it.id)
	if it.id == 0 || i < 0 {
		hoverFill(dc, body, mix(theme[cCard], theme[cText], 7))
		roundFrame(dc, body, int32(max(1, px(1))), ref(mix(theme[cCard], theme[cText], 22)), smallRadius())
		text(dc, "leer", body, font, muted(), centered)
		return
	}
	e := stock.Spools[i]
	color := theme[cAccent]
	if e.Rest*5 <= e.Weight {
		color = theme[cRestLow]
	}
	fill := bar
	fill.R = fill.L + int32(max(px(6), int(bar.R-bar.L)*e.Rest/max(1, e.Weight)))
	roundBox(dc, fill, ref(color), px(3))
	c, _ := parseHex(e.Hex)
	roundBox(dc, body, ref(c), smallRadius())
	frameColor := ref(mix(theme[cCard], theme[cText], 45))
	if hovered(body) {
		frameColor = col(cAccent)
	}
	roundFrame(dc, body, int32(max(1, px(2))), frameColor, smallRadius())
	ink := on(c)
	row := func(n int, s string, f uintptr) {
		y := int(body.T+body.B)/2 - px(57)/2 + n*px(19) // drei Zeilen, mittig
		text(dc, s, rc(l+px(4), y, right-px(4), y+px(19)), f, ink, centered|0x8000)
	}
	row(0, strings.TrimSpace(e.Material+" "+e.Series), fontBold)
	row(1, spoolTitle(e), font)
	row(2, weightText(e.Rest), font)
}

// spoolPicks: alle Rollen nach Material und Sorte.
func spoolPicks(skip int, pick func(id int)) (list []menuItem) {
	sorted := slices.Clone(stock.Spools)
	slices.SortStableFunc(sorted, func(a, b Spool) int { return strings.Compare(a.kind()+spoolTitle(a), b.kind()+spoolTitle(b)) })
	groups := map[string][]menuItem{}
	var kinds []string
	for _, e := range sorted {
		if e.Count == 0 || e.ID == skip {
			continue
		}
		label := fmt.Sprintf("%s · %s · %d g", spoolTitle(e), e.Brand, e.Rest)
		if e.Count > 1 {
			label += fmt.Sprintf(" · %d Rollen", e.Count)
		}
		if e.Location != "" {
			label += " · " + stock.placeLabel(e)
		}
		k := e.kind()
		if groups[k] == nil {
			kinds = append(kinds, k)
		}
		groups[k] = append(groups[k], menuItem{label: label, swatch: e.Hex, breaks: len(groups[k]) > 0 && len(groups[k])%20 == 0,
			action: func() { pick(e.ID) }})
	}
	for _, k := range kinds {
		list = append(list, menuItem{label: k, sub: groups[k]})
	}
	return list
}

// stored: die Rolle kommt aus dem Drucker ins Lager.
func storeItems(e Spool) (list []menuItem) {
	for _, p := range append(stock.stores(), "") {
		list = append(list, menuItem{label: placeText(p), action: func() {
			movedSpools(e.Count, stock.move(e.ID, max(1, e.Count), p), p)
		}})
	}
	return list
}

func placeOnSlot(id int, printer string, slot int) {
	id = stock.assign(id, printer, slot)
	if i := stock.index(id); i >= 0 {
		stockMessage, stockMarked = "✓ "+stock.Spools[i].label()+" → "+stock.placeLabel(stock.Spools[i]), id
	}
	storeSpools()
	refreshSpools()
}

func clickPrinters(x, y int) {
	items, _ := printerLayout(printerViews())
	for _, it := range items {
		if !inside(x, y, it.area) || it.kind == itemCard || it.kind == itemBlock {
			continue
		}
		switch it.kind {
		case itemSettings:
			popup(placeMenu(it.printer))
		case itemSlot:
			i := stock.index(it.id)
			if it.id == 0 || i < 0 {
				pickForSlot(it.printer, it.slot)
				return
			}
			e := stock.Spools[i]
			list := []menuItem{{label: "Bearbeiten …", action: func() { editSpool(e.ID) }},
				{label: "Ins Lager legen", sub: storeItems(e)}}
			if picks := spoolPicks(it.id, func(id int) { placeOnSlot(id, it.printer, it.slot) }); len(picks) > 0 {
				list = append(append(list, menuItem{}), picks...)
			}
			popup(list)
		case itemLoose:
			if i := stock.index(it.id); i >= 0 {
				e := stock.Spools[i]
				var free []menuItem
				for slot := 1; slot <= stock.capacity(it.printer); slot++ {
					if stock.occupant(it.printer, slot) < 0 {
						free = append(free, menuItem{label: stock.slotName(it.printer, slot), action: func() { placeOnSlot(e.ID, it.printer, slot) }})
					}
				}
				var list []menuItem
				if len(free) > 0 {
					list = append(list, menuItem{label: "Auf Platz", sub: free})
				}
				popup(append(list, menuItem{label: "Ins Lager legen", sub: storeItems(e)},
					menuItem{label: "Bearbeiten …", action: func() { editSpool(e.ID) }}))
			}
		}
		return
	}
	repaint()
}

// menuPrinters: Rechtsklick auf eine Einheit oder den Kopf eines Druckers.
func menuPrinters(x, y int) {
	items, _ := printerLayout(printerViews())
	for k := len(items) - 1; k >= 0; k-- { // Plätze liegen über Block und Kasten
		it := items[k]
		if !inside(x, y, it.area) {
			continue
		}
		switch it.kind {
		case itemSlot, itemBlock:
			popup(unitMenu(it.printer, it.unit))
		default:
			popup(placeMenu(it.printer))
		}
		return
	}
}

// ---- Rollen ziehen und tauschen

var slotDrag struct {
	id       int // gezogener Eintrag, 0: nichts
	from, at point
	moving   bool
}

func slotDragStart(x, y int) bool {
	if y < px(stockHeader) || stockSelecting {
		return false
	}
	items, _ := printerLayout(printerViews())
	for _, it := range items {
		if (it.kind == itemSlot || it.kind == itemLoose) && it.id != 0 && inside(x, y, it.area) {
			slotDrag.id, slotDrag.moving = it.id, false
			slotDrag.from = point{int32(x), int32(y)}
			slotDrag.at = slotDrag.from
			setCapture.Call(window)
			return true
		}
	}
	return false
}

func slotDragMove(x, y int) {
	if slotDrag.id == 0 {
		return
	}
	slotDrag.at = point{int32(x), int32(y)}
	if !slotDrag.moving {
		dx, dy := x-int(slotDrag.from.X), y-int(slotDrag.from.Y)
		if dx*dx+dy*dy < px(8)*px(8) {
			return
		}
		slotDrag.moving = true
	}
	// am oberen und unteren Rand mitrollen
	_, h := clientSize()
	if y > h-px(40) {
		scrollTo(scroll + px(24))
	} else if y < px(stockHeader)+px(30) {
		scrollTo(scroll - px(24))
	}
	setCursor.Call(appCursor)
	repaint()
}

func slotDragCancel() {
	if slotDrag.id != 0 {
		slotDrag.id, slotDrag.moving = 0, false
		repaint()
	}
}

// slotDragEnd: true, wenn gezogen wurde (dann ist es kein Klick).
func slotDragEnd(x, y int) bool {
	id, moving := slotDrag.id, slotDrag.moving
	if id == 0 {
		return false
	}
	slotDrag.id, slotDrag.moving = 0, false // vor dem Loslassen, das meldet sich sofort
	releaseCapture.Call()
	if !moving {
		return false
	}
	items, _ := printerLayout(printerViews())
	for _, it := range items {
		if it.kind == itemSlot && y >= px(stockHeader) && inside(x, y, it.area) && it.id != id {
			placeOnSlot(id, it.printer, it.slot)
			focusBarcode()
			return true
		}
	}
	repaint()
	focusBarcode()
	return true
}

// drawSlotDrag zeigt das Ziel und die Rolle an der Maus.
func drawSlotDrag(dc uintptr, items []printerItem) {
	i := stock.index(slotDrag.id)
	if !slotDrag.moving || i < 0 {
		return
	}
	x, y := int(slotDrag.at.X), int(slotDrag.at.Y)
	for _, it := range items {
		if it.kind == itemSlot && inside(x, y, it.area) && it.id != slotDrag.id {
			body := it.area
			body.T += int32(px(32))
			roundFrame(dc, body, int32(max(2, px(3))), col(cAccent), smallRadius())
		}
	}
	e := stock.Spools[i]
	c, _ := parseHex(e.Hex)
	r := rc(x+px(14), y+px(10), x+px(214), y+px(44))
	roundBox(dc, r, col(cAccent), smallRadius())
	drawSwatch(dc, rc(int(r.L)+px(7), int(r.T)+px(7), int(r.L)+px(27), int(r.B)-px(7)), c)
	text(dc, spoolTitle(e), rc(int(r.L)+px(35), int(r.T), int(r.R)-px(8), int(r.B)), fontBold, on(theme[cAccent]), leftLine|0x8000)
}
