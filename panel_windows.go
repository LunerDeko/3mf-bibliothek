// Farbanzeige zur angeklickten 3MF-Datei: unten links, als Seitenleiste rechts oder neben der Kachel.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var (
	panelAt = -1 // Nummer der Datei, deren Farben neben der Kachel stehen
	// Zuerst angeklickte Datei, damit der Doppelklick sie trotz Verrücken findet.
	clicked   File
	clickedAt point
	needCache = map[string][]Need{}
	// Passen nicht alle Farben in die Anzeige, scrollt das Mausrad durch.
	needScroll, needMax int
	needPath            string // Datei, zu der needScroll gehört
	sideOpen            bool   // Seitenleiste nur, solange eine 3MF-Datei gewählt ist
	mixOpen             bool   // Mischfarben aufgeklappt
	mixRect             rect   // Zeile "Mischfarben", leer wenn nicht sichtbar
	applyRect           rect   // Knopf "Ähnlich anwenden", leer wenn nicht sichtbar
)

// wheelNeeds scrollt die Farbliste, falls die Maus darüber steht und sie länger ist.
func wheelNeeds(x, y, rows int) bool {
	if needMax == 0 || panelFile() < 0 || !panelHit(x, y) {
		return false
	}
	needScroll = max(0, min(needScroll+rows, needMax))
	repaint()
	return true
}

// panelFile: die angeklickte 3MF-Datei, sonst -1.
func panelFile() int {
	if filamentView || shop || checking() || selPath == "" || !strings.EqualFold(filepath.Ext(selPath), ".3mf") {
		return -1
	}
	return indexOf(selPath)
}

func updatePanel() {
	panelAt = -1
	if config.PanelPlace == "tile" {
		panelAt = panelFile()
	}
	open := config.PanelPlace == "right" && panelFile() >= 0
	if open != sideOpen {
		sideOpen = open
		placeSearch() // die Kopfzeile richtet sich nach dem Raster
	}
	clampSide() // der Ordnerbaum endet über der Anzeige unten links
}

// leftRect: Anzeige unten in der linken Seitenleiste, so hoch wie nötig, höchstens
// die halbe Fensterhöhe.
func leftRect() (rect, bool) {
	if config.PanelPlace != "" || dragging {
		return rect{}, false
	}
	i := panelFile()
	if i < 0 {
		return rect{}, false
	}
	_, h := clientSize()
	n := len(panelRows(needsFor(shown[i]), mixOpen))
	rows := max(1, min(n, (h/2-px(72))/px(46)))
	height := px(72) + rows*px(46)
	if n == 0 {
		height = px(106)
	}
	height += printedHeight(shown[i])
	// Die Vorschau kommt dazu, solange vom Ordnerbaum noch etwas zu sehen bleibt:
	// erst wird die Farbliste kürzer (bis drei Zeilen), dann fällt das Bild weg.
	if preview := previewHeight(shown[i]); preview > 0 {
		room := h - folderTop() - px(150)
		for rows > 3 && height+preview > room {
			rows--
			height -= px(46)
		}
		if height+preview <= room {
			height += preview
		}
	}
	return rc(0, h-height, sideWidth(), h), true
}

// previewHeight: Platz für das Vorschaubild, 0 wenn es fehlt oder ausgeschaltet ist.
func previewHeight(f File) int {
	if t := getThumb(f); config.NoPanelPreview || t == nil || t.pixels == nil {
		return 0
	}
	return imageSize + px(8)
}

// drawPreview zeichnet das Vorschaubild mittig ab top.
func drawPreview(dc uintptr, f File, area rect, top int) {
	x := int(area.L) + (int(area.R-area.L)-imageSize)/2
	drawImage(dc, x, top, getThumb(f).pixels)
}

// sideBottom: unteres Ende des Ordnerbaums.
func sideBottom() int {
	if r, ok := leftRect(); ok {
		return int(r.T)
	}
	_, h := clientSize()
	return h
}

// keepInView: nach dem Auf- oder Zuklappen bleibt die Kachel auf ihrer Höhe.
func keepInView(path string, wasY int) {
	if i := indexOf(path); i >= 0 {
		_, y := slotPos(cardSlot(i))
		scroll += y - wasY
		updateScroll()
	}
}

func panelReserve() int {
	if !sideOpen || shop || filamentView || checking() {
		return 0
	}
	return px(300)
}

func panelSlots() int {
	if panelAt >= 0 {
		return 1
	}
	return 0
}

func panelSlot() int {
	n, _ := columns()
	return slotOfPanel(panelAt, n)
}

// cardSlot: Platz der i-ten Datei im Raster.
func cardSlot(i int) int {
	if panelAt < 0 {
		return i
	}
	n, _ := columns()
	return slotOfCard(i, panelAt, n)
}

// inlineRect: Feld der Anzeige, bis an die Kachel herangezogen.
func inlineRect() rect {
	x, y := slotPos(panelSlot())
	cx, cy := slotPos(panelAt)
	r := rc(x, y, x+cardWidth(), y+cardHeight())
	switch {
	case cy == y && x > cx:
		r.L = int32(cx + cardWidth() - px(8))
	case cy == y:
		r.R = int32(cx + px(8))
	}
	return r
}

func sideRect() rect {
	w, h := clientSize()
	return rc(w-panelReserve(), 0, w, h)
}

func panelClose() rect {
	var r rect
	if left, ok := leftRect(); ok {
		r = left
	} else if config.PanelPlace == "right" {
		r = sideRect()
	} else {
		r = inlineRect()
	}
	return rc(int(r.R)-px(36), int(r.T)+px(8), int(r.R)-px(8), int(r.T)+px(36))
}

func panelHit(x, y int) bool {
	left, isLeft := leftRect()
	switch {
	case isLeft:
		return inside(x, y, left)
	case panelReserve() > 0:
		return inside(x, y, sideRect())
	case panelAt >= 0:
		return y >= headerHeight() && inside(x, y, inlineRect())
	}
	return false
}

func panelClick(x, y int) bool {
	if !panelHit(x, y) {
		return false
	}
	if panelFile() >= 0 && inside(x, y, mixRect) {
		mixOpen = !mixOpen
		updateScroll()
		repaint()
		return true
	}
	if panelFile() >= 0 && inside(x, y, applyRect) {
		applySimilar()
		return true
	}
	if panelFile() >= 0 && inside(x, y, printRect) {
		showPrinted()
		return true
	}
	if i := panelFile(); i >= 0 && inside(x, y, panelClose()) {
		path := selPath
		_, wasY := slotPos(cardSlot(i))
		selPath = ""
		updateScroll()
		keepInView(path, wasY)
		repaint()
	}
	return true
}

// openClicked öffnet beim Doppelklick die beim ersten Klick getroffene Datei.
func openClicked(x, y int) bool {
	if clicked.Path == "" || absInt(x-int(clickedAt.X)) > px(8) || absInt(y-int(clickedAt.Y)) > px(8) {
		return false
	}
	f := clicked
	clicked = File{}
	if s, ok := defaultSlicer(config); ok {
		openWith(s, f)
	} else {
		openSlicerWindow()
	}
	return true
}

func absInt(n int) int { return max(n, -n) }

func needsFor(f File) []Need {
	key := fmt.Sprintf("%s|%d|%d", f.Path, f.Modified, f.Size)
	needs, ok := needCache[key]
	if !ok {
		needs = readNeeds(f.Path)
		needCache[key] = needs
	}
	return needs
}

// matchText: Meldung und Farbe; low: dahinter steht noch "· knapp" in eigener Farbe.
func matchText(m Match) (status string, color uintptr, isLow bool) {
	switch m.State {
	case matchHave:
		return "✓ " + rolls(m.Rolls) + " · " + weightText(m.Grams), col(cOk), low(m.Grams, lowLimit())
	case matchSimilar:
		if m.Other != "" {
			return "≈ in " + m.Other + ": " + m.Name + " (" + rolls(m.Rolls) + ")", col(cSimilar), false
		}
		name := m.Name
		if m.Series != "" && !strings.HasPrefix(name, m.Series) {
			name = m.Series + " " + name
		}
		return "≈ ähnlich: " + name + " (" + rolls(m.Rolls) + ")", col(cSimilar), false
	case matchEmpty:
		return "nicht vorrätig", col(cMissing), false
	}
	return "fehlt", col(cMissing), false
}

func rolls(n int) string {
	if n == 1 {
		return "1 Rolle"
	}
	return fmt.Sprintf("%d Rollen", n)
}

func drawSwatch(dc uintptr, r rect, c uint32) {
	roundBox(dc, rect{r.L - 1, r.T - 1, r.R + 1, r.B + 1}, ref(mix(theme[cCard], theme[cText], 45)), px(6))
	roundBox(dc, r, ref(c), px(5))
}

// drawNeeds listet die Farben ab top; bei zu vielen mit Rollbalken.
func drawNeeds(dc uintptr, f File, area rect, top int) {
	l, r := int(area.L)+px(14), int(area.R)-px(10)
	needs := withUse(needsFor(f), printUse(f))
	list := panelRows(needs, mixOpen)
	mixRect = rect{}
	if needPath != f.Path {
		needPath, needScroll = f.Path, 0
	}
	rowH := px(46)
	fit := max(1, (int(area.B)-top-px(26))/rowH)
	needMax = max(0, len(list)-fit)
	needScroll = min(needScroll, needMax)
	if len(needs) == 0 {
		text(dc, "Keine Farbangaben in dieser Datei.", rc(l, top, r, top+px(60)), font, muted(), 0x10)
		return
	}
	if needMax > 0 {
		bottom := top + fit*rowH
		text(dc, fmt.Sprintf("%d–%d von %d · Mausrad", needScroll+1, needScroll+fit, len(list)),
			rc(l, bottom, r, bottom+px(22)), font, muted(), leftLine)
		h := fit * rowH
		bar := rc(int(area.R)-px(8), top, int(area.R)-px(4), bottom)
		roundBox(dc, bar, ref(mix(theme[cCard], theme[cText], 15)), px(4))
		bar.T = int32(top + h*needScroll/len(list))
		bar.B = int32(top + h*(needScroll+fit)/len(list))
		roundBox(dc, bar, ref(mix(theme[cCard], theme[cText], 50)), px(4))
	}
	for i, n := range list[needScroll:min(needScroll+fit, len(list))] {
		y := top + i*rowH
		if n == mixHeader {
			mixRect = rc(int(area.L)+px(8), y+px(4), int(area.R)-px(12), y+px(40))
			hoverFill(dc, mixRect, theme[cCard])
			glyph := "\uE76C"
			if mixOpen {
				glyph = "\uE70D"
			}
			text(dc, glyph, rc(l, y+px(4), l+px(26), y+px(40)), iconFont, on(theme[cCard]), centered)
			text(dc, fmt.Sprintf("Mischfarben (%d)", mixCount(needs)), rc(l+px(36), y+px(4), r, y+px(40)), fontBold, on(theme[cCard]), leftLine)
			continue
		}
		c, _ := parseHex(n.Hex)
		drawSwatch(dc, rc(l, y+px(8), l+px(26), y+px(34)), c)
		kind := strings.TrimSpace(n.Material + " " + n.Series)
		if n.Diameter > 2 {
			kind += " · " + sizeText(n.Diameter)
		}
		label := strings.TrimSpace(kind + "  " + n.Hex)
		if n.Grams > 0 {
			label += fmt.Sprintf("  ·  %.0f g", n.Grams)
		}
		text(dc, label, rc(l+px(36), y+px(2), r, y+px(22)), font, on(theme[cCard]), leftLine)
		if n.Mix != "" { // statt Bestand: woraus gemischt wird
			x := l + px(36)
			for _, part := range mixParts(n.Mix) {
				c, _ := parseHex(part.Hex)
				drawSwatch(dc, rc(x, y+px(25), x+px(13), y+px(38)), c)
				text(dc, fmt.Sprintf("%d %%", part.Percent), rc(x+px(18), y+px(21), x+px(66), y+px(42)), font, muted(), leftLine)
				x += px(68)
			}
			continue
		}
		m := matchNeed(stock.Spools, n)
		status, color, isLow := matchText(m)
		if n.Grams > 0 { // dann zählt, ob es für den Druck reicht, nicht „knapp“
			isLow = false
			if have := haveGrams(stock.Spools, n, m); (m.State == matchHave || m.State == matchSimilar) && have < grams(n.Grams) {
				status, color = fmt.Sprintf("✗ zu wenig: %d g da, %d g nötig", have, grams(n.Grams)), col(cMissing)
			}
		}
		text(dc, status, rc(l+px(36), y+px(21), r, y+px(42)), fontBold, color, leftLine)
		if x := l + px(36) + textWidth(dc, status, fontBold); isLow {
			text(dc, " · knapp", rc(x, y+px(21), r, y+px(42)), fontBold, col(cLow), leftLine)
		}
	}
}

func panelTitle(dc uintptr, area rect) {
	text(dc, "Filament", rc(int(area.L)+px(14), int(area.T)+px(8), int(area.R)-px(40), int(area.T)+px(36)), fontBold, col(cAccent), leftLine)
	c := panelClose()
	hoverFill(dc, c, theme[cCard])
	text(dc, "\uE711", c, iconFont, on(theme[cCard]), centered)
	applyRect, printRect = rect{}, rect{}
	if i := panelFile(); i >= 0 && len(similarSwaps(stock.Spools, needsFor(shown[i]))) > 0 {
		applyRect = rc(int(c.L)-px(158), int(c.T), int(c.L)-px(8), int(c.B))
		greyButton(dc, applyRect, "Ähnlich anwenden", fontBold)
	}
}

// applySimilar legt die angepasste Kopie an und wählt sie aus.
func applySimilar() {
	i := panelFile()
	if i < 0 {
		return
	}
	f := shown[i]
	target, skipped, err := applyColors(f.Path, similarSwaps(stock.Spools, needsFor(f)), profileDirs())
	if err != nil {
		alert("Die Kopie konnte nicht erstellt werden.\n\n" + err.Error())
		return
	}
	if info, err := os.Stat(target); err == nil {
		f.Path, f.Name = target, filepath.Base(target)
		f.Modified, f.Size = info.ModTime().UnixNano(), info.Size()
		all = append(all, f)
	}
	selPath = target
	refreshView()
	ensureVisible(target)
	rescan()
	if len(skipped) > 0 {
		notice(appName, "Kopie erstellt. Bei diesen Filamenten wurde nur die Farbe getauscht, weil Bambu Studio dafür kein passendes Profil hat:\n\n"+
			strings.Join(skipped, "\n"))
	}
}

// profileDirs: die von Bambu Studio gepflegten Profile zuerst, dann die der Installation.
func profileDirs() []string {
	const sub = `profiles\BBL\filament`
	dirs := []string{filepath.Join(os.Getenv("APPDATA"), `BambuStudio\system\BBL\filament`)}
	for _, s := range config.Slicers {
		if strings.Contains(strings.ToLower(filepath.Base(s.Path)), "bambu") {
			dirs = append(dirs, filepath.Join(filepath.Dir(s.Path), "resources", sub))
		}
	}
	return append(dirs, filepath.Join(os.Getenv("ProgramFiles"), `Bambu Studio\resources`, sub))
}

func drawInlinePanel(dc uintptr) {
	if panelAt < 0 || panelAt >= len(shown) {
		return
	}
	area := inlineRect()
	roundBox(dc, area, col(cCard), cardRadius())
	// Ein Rahmen um Kachel und Anzeige: beides gehört zusammen.
	cx, cy := slotPos(panelAt)
	if cy == int(area.T) {
		union := rect{min(area.L, int32(cx)), area.T, max(area.R, int32(cx+cardWidth())), area.B}
		roundFrame(dc, union, int32(px(3)), col(cSelect), cardRadius())
	} else {
		roundFrame(dc, area, int32(px(3)), col(cSelect), cardRadius())
	}
	panelTitle(dc, area)
	top := int(area.T) + px(46)
	top += drawPrinted(dc, shown[panelAt], area, top)
	drawNeeds(dc, shown[panelAt], area, top)
}

func drawLeftPanel(dc uintptr) {
	area, ok := leftRect()
	if !ok {
		return
	}
	box(dc, area, col(cCard))
	box(dc, rect{area.L, area.T, area.R, area.T + int32(max(1, px(1)))}, ref(mix(theme[cCard], theme[cText], 22)))
	panelTitle(dc, area) // ohne Namen: das Modell ist im Raster markiert
	f := shown[panelFile()]
	top := int(area.T) + px(46)
	top += drawPrinted(dc, f, area, top)
	// Nur, wenn leftRect dafür Platz gelassen hat.
	n := len(panelRows(needsFor(f), mixOpen))
	if p := previewHeight(f); p > 0 && int(area.B)-top-p >= px(26)+max(1, min(n, 3))*px(46) {
		drawPreview(dc, f, area, top)
		top += p
	}
	drawNeeds(dc, f, area, top)
}

func drawSidePanel(dc uintptr) {
	if panelReserve() == 0 {
		return
	}
	off := hoverOff
	hoverOff = dragging
	defer func() { hoverOff = off }()
	area := sideRect()
	box(dc, area, col(cCard))
	box(dc, rect{area.L, area.T, area.L + int32(max(1, px(1))), area.B}, ref(mix(theme[cCard], theme[cText], 22)))
	l, r := int(area.L)+px(14), int(area.R)-px(14)
	i := panelFile()
	if i < 0 {
		return
	}
	panelTitle(dc, area)
	f := shown[i]
	top := px(46)
	top += drawPrinted(dc, f, area, top)
	if p := previewHeight(f); p > 0 {
		drawPreview(dc, f, area, top)
		top += p
	}
	text(dc, f.Name, rc(l, top, r, top+px(40)), fontBold, on(theme[cCard]), 0x1|0x10|0x2000|0x8000)
	drawNeeds(dc, f, area, top+px(48))
}
