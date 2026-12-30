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
}

const (
	itemTitle = iota
	itemSettings
	itemBlock
	itemSlot
	itemLoose // Rolle ohne Platz
	itemHint
)

// printerLayout ordnet alles untereinander; die zweite Zahl ist die Höhe.
func printerLayout(views []string) (items []printerItem, height int) {
	w, _ := clientSize()
	left := sideWidth() + px(16)
	width := max(px(blockW), w-left-px(16))
	y := px(stockHeader) - scroll
	start := y
	add := func(kind int, r rect, printer string, slot, id int) {
		items = append(items, printerItem{r, kind, printer, slot, id})
	}
	for _, p := range views {
		add(itemTitle, rc(left, y, left+width-px(160), y+px(32)), p, 0, 0)
		add(itemSettings, rc(left+width-px(150), y, left+width, y+px(32)), p, 0, 0)
		y += px(42)
		units := stock.info(p).Units
		if len(units) == 0 {
			add(itemHint, rc(left, y, left+width, y+px(30)), p, 0, 0)
			y += px(38)
		}
		// Gerechnet wird unskaliert, gezeichnet mit der Anzeigegröße.
		blocks, h := layoutUnits(units, width*100/max(1, px(100)))
		for _, b := range blocks {
			add(itemBlock, rc(left+px(b.X), y+px(b.Y), left+px(b.X+b.W), y+px(b.Y+b.H)), p, 0, 0)
			for _, s := range b.Slots {
				id := 0
				if i := stock.occupant(p, s.Slot); i >= 0 {
					id = stock.Spools[i].ID
				}
				add(itemSlot, rc(left+px(s.X), y+px(s.Y), left+px(s.X+s.W), y+px(s.Y+s.H)), p, s.Slot, id)
			}
		}
		y += px(h) + px(10)
		x := left
		for _, e := range stock.Spools {
			if e.Location != p || e.Slot != 0 || e.Count == 0 {
				continue
			}
			if x+px(250) > left+width && x > left {
				x, y = left, y+px(40)
			}
			add(itemLoose, rc(x, y, x+px(240), y+px(34)), p, 0, e.ID)
			x += px(250)
		}
		if x > left {
			y += px(44)
		}
		y += px(18)
	}
	if len(views) == 0 {
		return nil, 0
	}
	return items, y - start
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
		case itemTitle:
			total := stock.capacity(it.printer)
			s := it.printer
			if total > 0 {
				s += fmt.Sprintf("   %d/%d", stock.held(it.printer), total)
			}
			text(dc, s, r, fontBold, col(cAccent), leftLine)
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
		y := int(body.T) + px(8) + n*px(19)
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
		if !inside(x, y, it.area) {
			continue
		}
		switch it.kind {
		case itemSettings:
			popup(placeMenu(it.printer))
		case itemSlot:
			var list []menuItem
			if i := stock.index(it.id); it.id != 0 && i >= 0 {
				e := stock.Spools[i]
				list = append(list, menuItem{label: "Bearbeiten …", action: func() { editSpool(e.ID) }},
					menuItem{label: "Ins Lager legen", sub: storeItems(e)}, menuItem{})
			}
			picks := spoolPicks(it.id, func(id int) { placeOnSlot(id, it.printer, it.slot) })
			if len(list)+len(picks) == 0 {
				notice("Drucker", "In der Filament-Bibliothek ist noch keine Rolle vorrätig.")
				return
			}
			popup(append(list, picks...))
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
