// Seite "Farben": alle Kategorien in zwei Spalten. Die beiden nebeneinander
// liegenden klappen gemeinsam auf und zu.
package main

type colorCell struct {
	item colorItem
	r    rect
}

// colorGrid: die Zellen der Übersicht und ihr unteres Ende.
func colorGrid() (cells []colorCell, bottom int) {
	left, gap := px(216), px(12)
	wd := (contentRight() - left - gap) / 2
	y := int(prefRow(colorTop).T)
	for pair := range colorOpen {
		end := y + px(38)
		for side := range 2 {
			g := pair*2 + side
			l := left + side*(wd+gap)
			cells = append(cells, colorCell{colorItem{g, -1, -1}, rc(l, y, l+wd, y+px(34))})
			if !colorOpen[pair] {
				continue
			}
			for n, item := range colorItems(g, chosen()) {
				top := y + px(38+n*36)
				cells = append(cells, colorCell{item, rc(l, top, l+wd, top+px(33))})
				end = max(end, top+px(36))
			}
		}
		y = end + px(8)
	}
	return cells, y
}

func colorAllButton() rect {
	_, b := colorGrid()
	return rc(px(216), b, contentRight(), b+px(38))
}

// cellParts: Farbcode (bei schmalem Fenster leer), Farbfeld und Zurücksetzen.
func cellParts(r rect) (hex, swatch, reset rect) {
	right := int(r.R) - px(4)
	reset = rc(right-px(28), int(r.T)+px(4), right, int(r.B)-px(4))
	swatch = rc(int(reset.L)-px(38), int(r.T)+px(7), int(reset.L)-px(6), int(r.B)-px(7))
	if int(r.R-r.L) >= px(300) {
		hex = rc(int(swatch.L)-px(80), int(r.T)+px(4), int(swatch.L)-px(6), int(r.B)-px(4))
	}
	return
}

func slicerLabel(s Slicer) string {
	if s.Proposed {
		return s.Name + " (Vorschlag)"
	}
	return s.Name
}

func drawColorGrid(dc uintptr) {
	cells, _ := colorGrid()
	for _, c := range cells {
		r := c.r
		if g := c.item.head; g >= 0 {
			hoverFill(dc, r, theme[cBack])
			glyph := "\uE76C"
			if colorOpen[g/2] {
				glyph = "\uE70D"
			}
			text(dc, glyph, rc(int(r.L)+px(4), int(r.T), int(r.L)+px(26), int(r.B)), iconFont, on(theme[cBack]), centered)
			text(dc, colorCategories[g].name, rc(int(r.L)+px(30), int(r.T), int(r.R), int(r.B)), fontBold, col(cAccent), leftLine)
			box(dc, rect{r.L, r.B - int32(max(1, px(1))), r.R, r.B}, ref(mix(theme[cBack], theme[cText], 22)))
			continue
		}
		var label string
		var color uint32
		if i := c.item.color; i >= 0 {
			label, color = colorInfo[i].label, theme[i]
		} else {
			s := config.Slicers[c.item.slicer]
			label, color = slicerLabel(s), s.color()
		}
		hoverFill(dc, r, theme[cCard])
		hex, swatch, reset := cellParts(r)
		end := swatch.L
		if hex.R > 0 {
			end = hex.L
			greyButton(dc, hex, hexText(color), font)
		}
		text(dc, label, rc(int(r.L)+px(12), int(r.T), int(end)-px(6), int(r.B)), font, on(theme[cCard]), leftLine)
		if i := c.item.color; i >= 0 && imported.added[i] { // nicht aus dem Bild
			roundBox(dc, rc(int(r.L)+px(3), int(r.T)+px(15), int(r.L)+px(9), int(r.T)+px(21)), col(cAccent), px(3))
		}
		roundBox(dc, rect{swatch.L - 1, swatch.T - 1, swatch.R + 1, swatch.B + 1}, on(theme[cCard]), px(7))
		roundBox(dc, swatch, ref(color), smallRadius())
		greyButton(dc, reset, "\uE7A7", iconFont)
	}
	button(dc, colorAllButton(), "Alle Farben zurücksetzen")
}

func clickColorGrid(x, y int) {
	if clickSchemeRows(x, y) || clickImageRow(x, y) {
		return
	}
	if inside(x, y, colorAllButton()) {
		resetColors()
		return
	}
	cells, _ := colorGrid()
	for _, c := range cells {
		if !inside(x, y, c.r) {
			continue
		}
		if g := c.item.head; g >= 0 {
			colorOpen[g/2] = !colorOpen[g/2]
			syncPrefs()
			return
		}
		hex, _, reset := cellParts(c.r)
		clickItem(x, y, c.item, c.r, hex, reset)
		return
	}
}
