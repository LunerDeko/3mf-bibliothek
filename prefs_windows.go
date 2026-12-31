// Fenster "Einstellungen": links die Kategorien, rechts deren Inhalt.
package main

import (
	"slices"
	"strconv"
	"strings"
	"unsafe"
)

const (
	pageSlicers = iota
	pageColors  // alle Kategorien; danach je eine, in der Reihenfolge von colorCategories
	pageLookColors
	pageUseColors
	pageFileColors
	pageHintColors
	pageAPIColors
	pageSlicerColors
	pageAPIs
	pagePrinters
	pageTypes
	pageFilament
	pageControls
)

var pages = []struct {
	name string
	sub  bool // Unterkategorie (eingerückt)
}{{"Slicer", false}, {"Farben", false},
	{"Oberfläche", true}, {"Bedienung", true}, {"Dateien", true}, {"Filament-Hinweise", true}, {"API", true}, {"Slicer", true}, {"APIs", false}, {"Drucker", false}, {"Dateitypen", false}, {"Filament", false}, {"Bedienung", false}}

const wmPrefsDone = 0x8005

var (
	isZoomed = user32.NewProc("IsZoomed")
	isIconic = user32.NewProc("IsIconic")
)

var (
	prefsPage   int
	prefsScroll int
	prefsEdit   uintptr // Eingabefeld für API-Name oder API-Key
	prefsSecret bool
	prefsCommit func(string)
)

const prefsWidth = 800

// colorTop: "Farbschema", "Farbschema speichern" und "Farben aus Bild" über den Farben.
const colorTop = 3

// navRect: die Unterkategorien sind flacher, damit alles ins Fenster passt.
func navRect(i int) rect {
	y, h := 16, 36
	for j := range i {
		if j < len(pages) && pages[j].sub {
			y += 34
		} else {
			y += 42
		}
	}
	if i < len(pages) && pages[i].sub {
		h = 30
	}
	return rc(px(12), px(y), px(196), px(y+h))
}

var colorOpen = make([]bool, len(colorCategories)) // aufgeklappte Kategorien

func isColorPage() bool { return prefsPage >= pageColors && prefsPage <= pageSlicerColors }

// colorList: die Zeilen der offenen Farbseite und die erste Zeile dafür.
func colorList() ([]colorItem, int) {
	if prefsPage == pageColors {
		return colorItems(-1, colorOpen, chosen()), colorTop
	}
	return colorItems(prefsPage-pageLookColors, colorOpen, chosen()), 0
}

// betaSwitch sitzt über der Versionsnummer.
func betaSwitch() rect {
	b := int(updateButton().T) - px(32)
	return rc(px(12), b-px(36), px(196), b)
}

// updateButton sitzt ganz unten in der Kategorienleiste.
func updateButton() rect {
	_, h := prefsSize()
	b := h - px(12)
	return rc(px(12), b-px(36), px(196), b)
}

// prefsSize ist die Innenfläche des Fensters (vor dem Öffnen: die Startgröße).
func prefsSize() (int, int) {
	var r rect
	if prefsWindow != 0 {
		getClientRect.Call(prefsWindow, uintptr(unsafe.Pointer(&r)))
	}
	if r.R <= 0 || r.B <= 0 {
		return px(prefsWidth), prefsHeight()
	}
	return int(r.R), int(r.B)
}

func contentRight() int {
	w, _ := prefsSize()
	return max(w-px(16), px(560))
}

// contentHeight: Höhe der aktuellen Seite, für die Bildlaufleiste.
func contentHeight() int {
	old := prefsScroll
	prefsScroll = 0
	defer func() { prefsScroll = old }()
	switch prefsPage {
	case pageSlicers:
		return int(slicerOption(2).T) + px(8)
	case pageColors, pageLookColors, pageUseColors, pageFileColors, pageHintColors, pageAPIColors, pageSlicerColors:
		list, top := colorList()
		if prefsPage == pageColors {
			top++ // "Alle Farben zurücksetzen"
		}
		return int(prefRow(max(1, len(list))+top).T) + px(8)
	case pagePrinters:
		return int(prefRow(printerRows()).T) + px(8)
	case pageTypes:
		return int(prefRow(typeSTEP+3).T) + px(8)
	case pageFilament:
		return int(prefRow(5).T) + px(8)
	case pageControls:
		return int(prefRow(3).T) + px(8)
	}
	return int(prefRow(len(config.APIs)+3).T) + px(8)
}

func prefRow(i int) rect {
	y := px(16+i*46) - prefsScroll
	return rc(px(216), y, contentRight(), y+px(38))
}

// hexRect: Feld für den Farbcode links neben dem Farbbeispiel.
func hexRect(r rect) rect {
	return rect{r.R - int32(px(286)), r.T + int32(px(6)), r.R - int32(px(196)), r.B - int32(px(6))}
}
func resetRect(r rect) rect {
	return rect{r.R - int32(px(116)), r.T + int32(px(5)), r.R - int32(px(6)), r.B - int32(px(5))}
}

// rightButton: n = 0 ganz rechts in einer Zeile, 1 links daneben.
func rightButton(r rect, n int) rect {
	right := int(r.R) - px(6) - n*px(136)
	return rc(right-px(130), int(r.T)+px(5), right, int(r.B)-px(5))
}

func chosen() []int {
	var list []int
	for i, s := range config.Slicers {
		if s.Selected {
			list = append(list, i)
		}
	}
	return list
}

// ---- Seite "Slicer"

func slicerRow(i int) rect {
	y := px(16+i*54) - prefsScroll
	return rc(px(216), y, contentRight(), y+px(48))
}
func slicerListEnd() int { return int(slicerRow(max(1, len(config.Slicers))).T) }
func slicerButton(i int) rect {
	wd := (contentRight() - px(216) - px(8)) / 2
	l := px(216) + i*(wd+px(8))
	return rc(l, slicerListEnd(), l+wd, slicerListEnd()+px(36))
}
func slicerOption(i int) rect {
	y := slicerListEnd() + px(52+i*46)
	return rc(px(216), y, contentRight(), y+px(38))
}
func thresholdRect() rect {
	r := slicerOption(1)
	return rc(int(r.L)+px(180), int(r.T)+px(7), int(r.L)+px(240), int(r.B)-px(7))
}

// prefsHeight: Starthöhe, passend für die längste Seite.
func prefsHeight() int {
	// Die Farbliste ist länger als mancher Bildschirm; dort wird gescrollt.
	rows := max(colorTop+len(colorCategories)+1, len(chosen()), len(config.APIs)+3)
	return max(px(16+rows*46), px(16+len(config.Slicers)*54+140), int(navRect(len(pages)+3).T)) + px(8)
}

// ---- Öffnen und Aktualisieren

func openSettings(page int) {
	if page == pageSlicers {
		refreshSlicers()
	}
	endPrefsEdit(true)
	prefsPage = page
	if page == pageSlicerColors {
		colorOpen[slicerGroup] = true
	}
	w, h := px(prefsWidth), prefsHeight()
	if config.PrefsW > 0 && config.PrefsH > 0 {
		w, h = config.PrefsW, config.PrefsH
	}
	h = max(h, int(navRect(len(pages)).T)+px(168)) // die Kategorien brauchen Platz
	if prefsWindow == 0 {
		prefsScroll = 0
	}
	openTool(&prefsWindow, "ThreeMFPraeferenzen", "Einstellungen", w, h)
	dragAccept.Call(prefsWindow, 1)
	syncPrefs()
}

// syncPrefs passt Bildlaufleiste und Zahlenfeld an Seite und Fenstergröße an.
func syncPrefs() {
	if prefsWindow == 0 {
		return
	}
	_, h := prefsSize()
	content := contentHeight()
	prefsScroll = max(0, min(prefsScroll, content-h))
	si := scrollInfo{Mask: 0x1 | 0x2 | 0x4, Max: int32(content - 1), Page: uint32(h), Pos: int32(prefsScroll)}
	si.Size = uint32(unsafe.Sizeof(si))
	setScrollInfo.Call(prefsWindow, 1, uintptr(unsafe.Pointer(&si)), 1)
	switch {
	case prefsPage != pageSlicers && thresholdEdit != 0:
		commitThreshold()
		e := thresholdEdit
		thresholdEdit = 0
		destroyWindow.Call(e)
	case prefsPage == pageSlicers:
		t := thresholdRect()
		if thresholdEdit == 0 {
			thresholdEdit, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u("EDIT"))), uintptr(unsafe.Pointer(u(strconv.Itoa(clampThreshold(config.Threshold))))),
				0x40000000|0x10000000|0x00800000|0x1, uintptr(t.L), uintptr(t.T), uintptr(t.R-t.L), uintptr(t.B-t.T), prefsWindow, 0, appInstance, 0)
			sendMessage.Call(thresholdEdit, wmSetFont, fontBold, 1)
		} else {
			moveWindow.Call(thresholdEdit, uintptr(t.L), uintptr(t.T), uintptr(t.R-t.L), uintptr(t.B-t.T), 1)
		}
	}
	invalidate.Call(prefsWindow, 0, 0)
	if pickerWindow != 0 {
		invalidate.Call(pickerWindow, 0, 0)
	}
}

// commitThreshold übernimmt die Zahl; zu kleine Werte werden auf das Minimum gesetzt.
func commitThreshold() {
	if thresholdEdit == 0 {
		return
	}
	n, _ := strconv.Atoi(strings.TrimSpace(editText(thresholdEdit)))
	n = clampThreshold(n)
	if editText(thresholdEdit) != strconv.Itoa(n) {
		setWindowText.Call(thresholdEdit, uintptr(unsafe.Pointer(u(strconv.Itoa(n)))))
	}
	if n != config.Threshold {
		config.Threshold = n
		store()
		slicersChanged()
	}
}

func startPrefsEdit(value string, r rect, secret bool, commit func(string)) {
	endPrefsEdit(true)
	style := uintptr(0x40000000 | 0x10000000 | 0x00800000 | 0x80)
	prefsEdit, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u("EDIT"))), uintptr(unsafe.Pointer(u(value))),
		style, uintptr(r.L), uintptr(r.T), uintptr(r.R-r.L), uintptr(r.B-r.T), prefsWindow, 0, appInstance, 0)
	prefsSecret, prefsCommit = secret, commit
	sendMessage.Call(prefsEdit, wmSetFont, fontBold, 1)
	if secret {
		sendMessage.Call(prefsEdit, 0xCC, uintptr('●'), 0)
	}
	setFocus.Call(prefsEdit)
	sendMessage.Call(prefsEdit, 0xB1, 0, ^uintptr(0))
}

func endPrefsEdit(save bool) {
	e := prefsEdit
	if e == 0 {
		return
	}
	prefsEdit = 0 // zuerst, damit nichts doppelt passiert
	value, commit := editText(e), prefsCommit
	destroyWindow.Call(e)
	if save {
		commit(value)
	}
	syncPrefs()
}

// ---- Zeichnen

func drawPrefs(dc uintptr) {
	prefsHover.begin()
	box(dc, rc(0, 0, px(2000), px(4000)), col(cBack))
	box(dc, rc(0, 0, px(208), px(4000)), col(cSide))
	for i, p := range pages {
		r := navRect(i)
		if p.sub {
			r.L += int32(px(18))
		}
		base := mix(theme[cSide], theme[cText], 9)
		if i == prefsPage {
			base = mix(theme[cSide], theme[cAccent], 45)
		}
		hoverFill(dc, r, base)
		if i == prefsPage {
			roundFrame(dc, r, int32(max(1, px(1))), col(cAccent), smallRadius())
		}
		text(dc, p.name, rect{r.L + int32(px(14)), r.T, r.R, r.B}, fontBold, on(theme[cSide]), leftLine)
	}
	card := func(r rect, label string) {
		roundBox(dc, r, col(cCard), smallRadius())
		text(dc, label, rect{r.L + int32(px(12)), r.T, r.R - int32(px(194)), r.B}, font, on(theme[cCard]), leftLine)
	}
	colorRow := func(r rect, label string, color uint32) {
		hoverFill(dc, r, theme[cCard])
		text(dc, label, rect{r.L + int32(px(12)), r.T, r.R - int32(px(294)), r.B}, font, on(theme[cCard]), leftLine)
		h := hexRect(r)
		greyButton(dc, h, hexText(color), font)
		s := rect{r.R - int32(px(186)), r.T + int32(px(7)), r.R - int32(px(128)), r.B - int32(px(7))}
		greyButton(dc, resetRect(r), "Zurücksetzen", font)
		roundBox(dc, rect{s.L - 1, s.T - 1, s.R + 1, s.B + 1}, on(theme[cCard]), px(7))
		roundBox(dc, s, ref(color), smallRadius())
	}
	toggle := func(sw rect, label string, on_ bool) {
		hoverFill(dc, sw, mix(theme[cSide], theme[cText], 9))
		check := rc(int(sw.L)+px(10), int(sw.T)+px(8), int(sw.L)+px(30), int(sw.T)+px(28))
		if !on_ {
			roundFrame(dc, check, int32(max(1, px(2))), muted(), px(5))
		} else {
			roundBox(dc, check, col(cAccent), px(5))
			text(dc, "\uE73E", check, iconFont, on(theme[cAccent]), centered)
		}
		text(dc, label, rect{sw.L + int32(px(40)), sw.T, sw.R, sw.B}, fontBold, on(theme[cSide]), leftLine)
	}
	toggle(betaSwitch(), "Beta-Updates", config.BetaUpdates)
	up := updateButton()
	text(dc, "Version "+versionName(currentVersion(), currentBeta()), rect{up.L, up.T - int32(px(24)), up.R, up.T}, font, muted(), centered)
	greyButton(dc, up, "Nach Update suchen", fontBold)
	switch prefsPage {
	case pageSlicers:
		for i, s := range config.Slicers {
			r := slicerRow(i)
			hoverFill(dc, r, theme[cCard])
			check := rc(int(r.L)+px(12), int(r.T)+px(14), int(r.L)+px(32), int(r.T)+px(34))
			if s.Selected {
				roundBox(dc, check, col(cAccent), px(5))
				text(dc, "\uE73E", check, iconFont, on(theme[cAccent]), centered)
			} else {
				roundFrame(dc, check, int32(max(1, px(2))), muted(), px(5))
			}
			left, right := int(r.L)+px(44), int(r.R)-px(8)
			text(dc, s.Name, rc(left, int(r.T)+px(4), right, int(r.T)+px(26)), fontBold, on(theme[cCard]), leftLine)
			text(dc, s.Path, rc(left, int(r.T)+px(25), right, int(r.T)+px(45)), font, muted(), 0x4|0x20|0x4000)
		}
		if len(config.Slicers) == 0 {
			text(dc, "Kein Slicer gefunden. Nutze „Slicer suchen …“.", slicerRow(0), font, on(theme[cBack]), centered)
		}
		button(dc, slicerButton(0), "Slicer suchen …")
		greyButton(dc, slicerButton(1), "Aktualisieren", fontBold)
		r := slicerOption(0)
		card(r, "Standard-Slicer")
		name := "keiner ausgewählt"
		if s, ok := defaultSlicer(config); ok {
			name = s.Name
		}
		greyButton(dc, rect{r.L + int32(px(180)), r.T + int32(px(5)), r.R - int32(px(6)), r.B - int32(px(5))}, name+"  ▾", fontBold)
		r = slicerOption(1)
		card(r, "Zusammenfassen ab")
		text(dc, "Slicern (mind. 3)", rect{r.L + int32(px(250)), r.T, r.R, r.B}, font, on(theme[cCard]), leftLine)
	case pageColors, pageLookColors, pageUseColors, pageFileColors, pageHintColors, pageAPIColors, pageSlicerColors:
		list, top := colorList()
		if prefsPage == pageColors {
			drawSchemeRows(dc, card)
			drawImageRow(dc, card)
		}
		for n, item := range list {
			r := prefRow(n + top)
			switch {
			case item.head >= 0:
				hoverFill(dc, r, theme[cBack])
				glyph := "\uE76C"
				if colorOpen[item.head] {
					glyph = "\uE70D"
				}
				text(dc, glyph, rc(int(r.L)+px(6), int(r.T), int(r.L)+px(30), int(r.B)), iconFont, on(theme[cBack]), centered)
				text(dc, colorCategories[item.head].name, rc(int(r.L)+px(36), int(r.T), int(r.R), int(r.B)), fontBold, col(cAccent), leftLine)
				box(dc, rect{r.L, r.B - int32(max(1, px(1))), r.R, r.B}, ref(mix(theme[cBack], theme[cText], 22)))
			case item.color >= 0:
				colorRow(r, colorInfo[item.color].label, theme[item.color])
				drawAdded(dc, r, item.color)
			default:
				s := config.Slicers[item.slicer]
				label := s.Name
				if s.Proposed {
					label += " (Vorschlag)"
				}
				colorRow(r, label, s.color())
			}
		}
		if prefsPage == pageColors {
			button(dc, prefRow(len(list)+top), "Alle Farben zurücksetzen")
		}
		if prefsPage == pageSlicerColors && len(list) == 0 {
			text(dc, "Noch kein Slicer ausgewählt (Kategorie „Slicer“).", prefRow(0), font, on(theme[cBack]), centered)
		}
	case pagePrinters:
		drawPrinterPage(dc)
	case pageFilament:
		drawFilamentPage(dc, card)
	case pageControls:
		drawControlsPage(dc)
	case pageTypes:
		for t := type3MF; t <= typeSTEP; t++ {
			r := prefRow(t - type3MF)
			hoverFill(dc, r, theme[cCard])
			check := rc(int(r.L)+px(12), int(r.T)+px(9), int(r.L)+px(32), int(r.T)+px(29))
			if typeShown(config, t) {
				roundBox(dc, check, col(cAccent), px(5))
				text(dc, "\uE73E", check, iconFont, on(theme[cAccent]), centered)
			} else {
				roundFrame(dc, check, int32(max(1, px(2))), muted(), px(5))
			}
			text(dc, typeNames[t]+"-Dateien anzeigen", rc(int(r.L)+px(44), int(r.T), int(r.R), int(r.B)), fontBold, on(theme[cCard]), leftLine)
		}
		top := prefRow(typeSTEP)
		for i, line := range []string{
			"Aus STEP-Dateien lässt sich keine 3MF direkt erstellen.",
			"Tipp: Erlaubt dein Slicer nur eine Instanz, kannst du die Dateien",
			"nacheinander öffnen, dann landen sie in einem Projekt.",
			"",
			"Mindestens ein Dateityp bleibt ausgewählt.",
		} {
			y := int(top.T) + i*px(22)
			text(dc, line, rc(int(top.L), y, int(top.R), y+px(22)), font, muted(), leftLine)
		}
	case pageAPIs:
		for n, a := range config.APIs {
			r := prefRow(n)
			card(r, a.Name)
			del := rightButton(r, 0)
			hoverFill(dc, del, theme[cDelete])
			text(dc, "Entfernen", del, fontBold, on(theme[cDelete]), centered)
			greyButton(dc, rightButton(r, 1), "Umbenennen", fontBold)
		}
		button(dc, prefRow(len(config.APIs)), "+  API hinzufügen")
		r := prefRow(len(config.APIs) + 1)
		if config.NoN3D {
			greyButton(dc, r, "+  N3D Designs wieder hinzufügen", fontBold)
			break
		}
		state, label := "N3D-API-Key: nicht eingegeben", "Key eingeben"
		if apiKey != "" {
			state, label = "N3D-API-Key: gespeichert", "Key ändern"
		}
		card(r, state)
		greyButton(dc, rightButton(r, 0), label, fontBold)
		if prefsEdit != 0 && prefsSecret {
			text(dc, "Key mit Strg+V einfügen und Enter drücken (Esc bricht ab).", prefRow(len(config.APIs)+2), font, muted(), leftLine)
		}
	}
}

// ---- Klicks

// clickColor behandelt eine Farbzeile; false: nicht getroffen.
func clickColor(x, y int, r rect, current uint32, set func(string), live func(uint32), undo func()) bool {
	switch {
	case inside(x, y, hexRect(r)):
		startPrefsEdit(hexText(current), hexRect(r), false, func(v string) {
			c, ok := parseHex(v)
			switch {
			case !ok:
				notice("Farbcode", "Bitte einen Code wie #EAC26A eingeben.")
			case c != current:
				config.Recent = addRecent(config.Recent, c)
				set(hexText(c))
			}
		})
	case inside(x, y, resetRect(r)):
		set("")
	case inside(x, y, r):
		if v, ok := pickColor(prefsWindow, current, live, undo); ok {
			set(hexText(v))
		}
	default:
		return false
	}
	return true
}

func setAppColor(key, value string) {
	if value == "" {
		delete(config.Colors, key)
	} else {
		if config.Colors == nil {
			config.Colors = map[string]string{}
		}
		config.Colors[key] = value
	}
	loadTheme()
	store()
	applyTheme()
	repaint()
}

func clickPrefs(x, y int) {
	if inside(x, y, betaSwitch()) {
		config.BetaUpdates = !config.BetaUpdates
		store()
		invalidate.Call(prefsWindow, 0, 0)
		return
	}
	if inside(x, y, updateButton()) {
		startUpdate()
		return
	}
	for i := range pages {
		if inside(x, y, navRect(i)) {
			prefsPage, prefsScroll = i, 0
			syncPrefs()
			return
		}
	}
	switch prefsPage {
	case pageSlicers:
		clickSlicerPage(x, y)
	case pageColors, pageLookColors, pageUseColors, pageFileColors, pageHintColors, pageAPIColors, pageSlicerColors:
		clickColorPage(x, y)
	case pageAPIs:
		clickAPIPage(x, y)
	case pagePrinters:
		clickPrinterPage(x, y)
	case pageFilament:
		clickFilamentPage(x, y)
	case pageControls:
		clickControlsPage(x, y)
	case pageTypes:
		for t := type3MF; t <= typeSTEP; t++ {
			if inside(x, y, prefRow(t-type3MF)) {
				toggleType(t)
				return
			}
		}
	}
}

func clickColorPage(x, y int) {
	list, top := colorList()
	if prefsPage == pageColors {
		if clickSchemeRows(x, y) || clickImageRow(x, y) {
			return
		}
		if inside(x, y, prefRow(len(list)+top)) {
			for i := range config.Slicers {
				config.Slicers[i].Color = ""
			}
			switchScheme(activeScheme(config).Name)
			return
		}
	}
	for n, item := range list {
		r := prefRow(n + top)
		if !inside(x, y, r) {
			continue
		}
		switch i := item.color; {
		case item.head >= 0:
			colorOpen[item.head] = !colorOpen[item.head]
			syncPrefs()
		case i >= 0:
			clickColor(x, y, r, theme[i], func(v string) {
				if v == "" { // zurück auf die Farbe des gewählten Schemas
					v = activeScheme(config).Colors[colorInfo[i].key]
				}
				imported.added[i] = false // selbst geändert
				setAppColor(colorInfo[i].key, v)
			}, func(c uint32) { theme[i] = c }, loadTheme)
		default:
			s := item.slicer
			set := func(v string) {
				config.Slicers[s].Color = v
				if v != "" {
					config.Slicers[s].Proposed = false
				}
				store()
				slicersChanged()
			}
			before := config.Slicers[s].Color
			live := func(c uint32) { config.Slicers[s].Color = hexText(c) }
			undo := func() { config.Slicers[s].Color = before }
			clickColor(x, y, r, config.Slicers[s].color(), set, live, undo)
		}
		return
	}
}

func clickSlicerPage(x, y int) {
	for i := range config.Slicers {
		if inside(x, y, slicerRow(i)) {
			toggleSlicer(i)
			return
		}
	}
	switch {
	case inside(x, y, slicerButton(0)):
		searchSlicer()
	case inside(x, y, slicerButton(1)):
		refreshSlicers()
	case inside(x, y, slicerOption(0)):
		var list []menuItem
		for _, i := range chosen() {
			s := config.Slicers[i]
			list = append(list, menuItem{label: s.Name, action: func() {
				config.Default = s.Path
				store()
				slicersChanged()
			}})
		}
		if list != nil {
			popup(list)
		}
	}
}

func clickAPIPage(x, y int) {
	for n, a := range config.APIs {
		r := prefRow(n)
		if inside(x, y, rightButton(r, 0)) {
			removeAPI(a.ID)
			syncPrefs()
			return
		}
		if inside(x, y, rightButton(r, 1)) {
			field := rc(int(r.L)+px(8), int(r.T)+px(7), int(r.L)+px(280), int(r.B)-px(7))
			startPrefsEdit(a.Name, field, false, func(name string) {
				name = strings.TrimSpace(name)
				if i := slices.IndexFunc(config.APIs, func(e APIEntry) bool { return e.ID == a.ID }); i >= 0 && name != "" {
					config.APIs[i].Name = name
					store()
					repaint()
				}
			})
			return
		}
	}
	if inside(x, y, prefRow(len(config.APIs))) {
		config.APIs = append(config.APIs, newAPI(config.APIs))
		store()
		clampSide()
		repaint()
		syncPrefs()
		return
	}
	r := prefRow(len(config.APIs) + 1)
	if config.NoN3D {
		if inside(x, y, r) {
			config.NoN3D = false
			config.APIs = apiList(config.APIs, false)
			store()
			clampSide()
			filter()
			syncPrefs()
		}
		return
	}
	if inside(x, y, rightButton(r, 0)) && busy == "" {
		field := rc(int(r.L)+px(8), int(r.T)+px(7), int(r.R)-px(8), int(r.B)-px(7))
		startPrefsEdit("", field, true, saveKey)
		invalidate.Call(prefsWindow, 0, 0)
	}
}

func scrollPrefs(to int) {
	endPrefsEdit(true)
	prefsScroll = to
	syncPrefs()
}

// rememberPrefsSize merkt sich die gezogene Größe (nicht im maximierten Zustand).
func rememberPrefsSize() {
	if zoomed, _, _ := isZoomed.Call(prefsWindow); zoomed != 0 {
		return
	}
	if minimized, _, _ := isIconic.Call(prefsWindow); minimized != 0 {
		return
	}
	w, h := prefsSize()
	if w != config.PrefsW || h != config.PrefsH {
		config.PrefsW, config.PrefsH = w, h
		store()
	}
}

func prefsProc(hwnd, msg, w, l uintptr) uintptr {
	if r, ok := quiet(msg, l); ok {
		return r
	}
	switch msg {
	case wmMeasureItem:
		measureMenuItem(l)
		return 1
	case wmDrawItem:
		drawMenuItem(l)
		return 1
	case 0x233: // Datei hineingezogen
		dropImage(w)
		return 0
	case wmPaint:
		paintBuffered(hwnd, drawPrefs)
		return 0
	case wmEraseBkgnd:
		return 1
	case wmSize:
		syncPrefs()
		return 0
	case 0x24: // kleinste erlaubte Größe
		info := (*[5]point)(*(*unsafe.Pointer)(unsafe.Pointer(&l)))
		smallest := windowRect(px(620), int(navRect(len(pages)).T)+px(168))
		info[3] = point{smallest.R - smallest.L, smallest.B - smallest.T}
		return 0
	case wmMouseWheel:
		scrollPrefs(prefsScroll - int(int16(w>>16))*px(60)/120)
		return 0
	case wmVScroll:
		si := scrollInfo{Mask: 0x17}
		si.Size = uint32(unsafe.Sizeof(si))
		getScrollInfo.Call(hwnd, 1, uintptr(unsafe.Pointer(&si)))
		to := prefsScroll
		switch w & 0xffff {
		case 0:
			to -= px(40)
		case 1:
			to += px(40)
		case 2:
			to -= int(si.Page)
		case 3:
			to += int(si.Page)
		case 4, 5:
			to = int(si.Track)
		}
		scrollPrefs(to)
		return 0
	case wmMouseMove:
		trackLeave(hwnd)
		x, y := xy(l)
		prefsHover.move(hwnd, x, y)
		return 0
	case 0x2A3: // Maus hat das Fenster verlassen
		prefsHover.move(hwnd, -1, -1)
		return 0
	case wmLButtonUp:
		setFocus.Call(hwnd) // Zahlenfeld verlassen übernimmt den Wert
		endPrefsEdit(true)
		clickPrefs(xy(l))
		return 0
	case wmCommand:
		if l == thresholdEdit && w>>16 == 0x200 {
			commitThreshold()
		}
		// Das Key-Feld bleibt beim Fensterwechsel offen (zum Kopieren des Keys).
		if l == prefsEdit && prefsEdit != 0 && !prefsSecret && w>>16 == 0x200 {
			postMessage.Call(hwnd, wmPrefsDone, l, 0)
		}
		return 0
	case wmPrefsDone:
		if w == prefsEdit {
			endPrefsEdit(true)
		}
		return 0
	case wmCtlColorEdit:
		setTextColor.Call(w, on(theme[cCard]))
		setBkColor.Call(w, col(cCard))
		return editBrush
	case wmClose:
		commitThreshold()
		endPrefsEdit(false)
		rememberPrefsSize()
	case wmDestroy:
		commitThreshold()
		prefsWindow, thresholdEdit, prefsEdit = 0, 0, 0
		forgetImport()
		return 0
	}
	r, _, _ := defWindowProc.Call(hwnd, msg, w, l)
	return r
}
