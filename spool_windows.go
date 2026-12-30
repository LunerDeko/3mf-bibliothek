// Formular zum Anlegen und Bearbeiten eines Filaments.
package main

import (
	"slices"
	"strconv"
	"strings"
	"unsafe"
)

const (
	spoolWidth = 500
	spoolRows  = 13
)

const (
	fBrand = iota
	fMaterial
	fSeries
	fDiameter
	fColor
	fHex
	fName
	fWeight
	fRest
	fCount
	fBarcode
	fNote
	fPlace
)

var spoolLabels = [spoolRows]string{"Marke", "Material", "Sorte", "Durchmesser", "Farbe", "Farbcode", "Farbname", "Gewicht", "Rest (g)", "Anzahl", "Barcode", "Notiz", "Lagerort"}

var (
	spoolWindow uintptr
	spoolHover  = hoverArea{at: point{-1, -1}}
	form        struct {
		spool    Spool
		start    Spool // Stand beim Öffnen, für "Zurücksetzen"
		ownBrand bool  // neue Marke wird eingetippt
		edits    [spoolRows]uintptr
		error    string
		saved    bool
		filling  bool // Felder werden vom Programm gesetzt
		locked   []uintptr
	}
)

func formRow(i int) rect {
	y := px(16 + i*44)
	return rc(px(150), y, px(spoolWidth-20), y+px(36))
}
func formSave() rect {
	y := px(16 + spoolRows*44 + 32)
	return rc(px(spoolWidth-290), y, px(spoolWidth-160), y+px(36))
}
func formReset() rect {
	r := formSave()
	return rc(px(20), int(r.T), px(160), int(r.B))
}
func formCancel() rect {
	r := formSave()
	return rc(px(spoolWidth-150), int(r.T), px(spoolWidth-20), int(r.B))
}
func formSwatch() rect {
	r := formRow(fHex)
	return rc(int(r.L), int(r.T), int(r.L)+px(56), int(r.B))
}

// spoolField: der Kasten um ein Eingabefeld.
func spoolField(i int) rect {
	r := formRow(i)
	switch {
	case i == fHex:
		r.L += int32(px(66))
	case i == fBrand:
		r.R -= int32(px(44))
	}
	return r
}

func hasEdit(i int) bool {
	switch i {
	case fHex, fName, fRest, fCount, fBarcode, fNote:
		return true
	}
	return i == fBrand && form.ownBrand
}

// spoolForm zeigt das Formular und wartet; ok: gespeichert.
func spoolForm(e Spool, title string) (Spool, bool) {
	if spoolWindow != 0 {
		return e, false
	}
	form.spool, form.start, form.ownBrand, form.error, form.saved = e, e, false, "", false
	form.start.Barcodes = slices.Clone(e.Barcodes)
	form.edits = [spoolRows]uintptr{}
	size := rc(0, 0, px(spoolWidth), int(formSave().B)+px(18))
	adjustRect.Call(uintptr(unsafe.Pointer(&size)), pickerStyle, 0)
	w, h := int(size.R-size.L), int(size.B-size.T)
	var main rect
	getWindowRect.Call(window, uintptr(unsafe.Pointer(&main)))
	x, y := (int(main.L)+int(main.R)-w)/2, max(0, (int(main.T)+int(main.B)-h)/2)
	spoolWindow, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u("ThreeMFSpule"))), uintptr(unsafe.Pointer(u(title))),
		pickerStyle|0x10000000|0x02000000, uintptr(x), uintptr(y), uintptr(w), uintptr(h), window, 0, appInstance, 0)
	if spoolWindow == 0 {
		return e, false
	}
	applyTheme()
	for i, v := range formValues(e) {
		formEdit(i, v)
	}
	form.locked = nil
	if was, _, _ := enableWindow.Call(window, 0); was == 0 {
		form.locked = append(form.locked, window)
	}
	setForeground.Call(spoolWindow)
	setFocus.Call(form.edits[fCount])
	sendMessage.Call(form.edits[fCount], 0xB1, 0, ^uintptr(0))

	var m msgT
	for spoolWindow != 0 {
		r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			postQuit.Call(0)
			break
		}
		if m.Message == wmKeyDown && (m.Hwnd == spoolWindow || slices.Contains(form.edits[:], m.Hwnd)) {
			switch m.W {
			case 13:
				submitSpool()
				continue
			case 27:
				closeSpool()
				continue
			case 9: // Tab: nächstes Feld
				nextField(m.Hwnd)
				continue
			}
		}
		if silent(&m) {
			continue
		}
		translateMsg.Call(uintptr(unsafe.Pointer(&m)))
		dispatchMsg.Call(uintptr(unsafe.Pointer(&m)))
	}
	return form.spool, form.saved
}

// formValues: Inhalt der Eingabefelder zu einem Eintrag.
func formValues(e Spool) map[int]string {
	barcode := ""
	if len(e.Barcodes) > 0 {
		barcode = e.Barcodes[len(e.Barcodes)-1]
	}
	return map[int]string{fHex: e.Hex, fName: e.Color, fRest: strconv.Itoa(e.Rest), fCount: strconv.Itoa(e.Count), fBarcode: barcode, fNote: e.Note}
}

func dropBrandEdit() {
	if form.edits[fBrand] != 0 {
		destroyWindow.Call(form.edits[fBrand])
		form.edits[fBrand] = 0
	}
}

// resetSpool stellt den Stand beim Öffnen wieder her.
func resetSpool() {
	form.spool, form.ownBrand, form.error = form.start, false, ""
	form.spool.Barcodes = slices.Clone(form.start.Barcodes)
	dropBrandEdit()
	for i, v := range formValues(form.spool) {
		setField(i, v)
	}
	setFocus.Call(form.edits[fCount])
	sendMessage.Call(form.edits[fCount], 0xB1, 0, ^uintptr(0))
	invalidate.Call(spoolWindow, 0, 1)
}

func formEdit(i int, value string) {
	r := spoolField(i)
	form.filling = true
	form.edits[i], _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u("EDIT"))), uintptr(unsafe.Pointer(u(value))),
		0x40000000|0x10000000|0x80, uintptr(int(r.L)+px(10)), uintptr(int(r.T)+px(7)), uintptr(int(r.R-r.L)-px(20)), uintptr(px(22)), spoolWindow, 0, appInstance, 0)
	form.filling = false
	sendMessage.Call(form.edits[i], wmSetFont, font, 1)
}

func setField(i int, value string) {
	form.filling = true
	setText(form.edits[i], value)
	form.filling = false
}

func nextField(from uintptr) {
	start := slices.Index(form.edits[:], from)
	for step := 1; step <= spoolRows; step++ {
		if h := form.edits[(start+step+spoolRows)%spoolRows]; h != 0 {
			setFocus.Call(h)
			sendMessage.Call(h, 0xB1, 0, ^uintptr(0))
			return
		}
	}
}

func fieldText(i int) string { return strings.TrimSpace(editText(form.edits[i])) }

func submitSpool() {
	e := form.spool
	if form.ownBrand {
		e.Brand = fieldText(fBrand)
	}
	hex, ok := cleanHex(fieldText(fHex))
	count, err := strconv.Atoi(fieldText(fCount))
	rest, restErr := strconv.Atoi(fieldText(fRest))
	if fieldText(fRest) == "" {
		rest, restErr = e.Weight, nil // leer: volle Spule
	}
	switch {
	case e.Brand == "":
		form.error = "Bitte einen Namen für die neue Marke eingeben."
	case !ok:
		form.error = "Bitte eine Farbe wählen (Liste, Farbfeld oder Code wie #FF6A13)."
	case err != nil || count < 0:
		form.error = "Bitte bei Anzahl eine Zahl eingeben."
	case restErr != nil || rest < 0 || rest > e.Weight:
		form.error = "Rest: eine Zahl von 0 bis " + strconv.Itoa(e.Weight) + " eingeben."
	default:
		if rest == 0 { // leer gedruckt
			count = 0
		}
		e.Rest = rest
		e.Hex, e.Color, e.Count, e.Note = hex, fieldText(fName), min(count, maxCount), fieldText(fNote)
		// Das Feld zeigt den letzten Barcode; weitere bleiben erhalten.
		if n := len(e.Barcodes); n > 0 {
			e.Barcodes = e.Barcodes[:n-1]
		}
		if code := fieldText(fBarcode); code != "" && !slices.Contains(e.Barcodes, code) {
			e.Barcodes = append(e.Barcodes, code)
		}
		if e.Color == "" {
			e.Color = hex
		}
		form.spool, form.saved = e, true
		closeSpool()
		return
	}
	invalidate.Call(spoolWindow, 0, 0)
}

func closeSpool() {
	for _, h := range form.locked {
		enableWindow.Call(h, 1) // zuerst, damit der Fokus zurückkommt
	}
	destroyWindow.Call(spoolWindow)
}

func dropButton(dc uintptr, r rect, label string) {
	greyButton(dc, r, "", font)
	text(dc, label, rc(int(r.L)+px(12), int(r.T), int(r.R)-px(30), int(r.B)), font, on(theme[cCard]), leftLine)
	text(dc, "\uE70D", rc(int(r.R)-px(32), int(r.T), int(r.R)-px(6), int(r.B)), iconFont, on(theme[cCard]), centered)
}

func drawSpoolForm(dc uintptr) {
	spoolHover.begin()
	box(dc, rc(0, 0, px(2000), px(2000)), col(cBack))
	for i, label := range spoolLabels {
		r := formRow(i)
		text(dc, label, rc(px(20), int(r.T), int(r.L)-px(8), int(r.B)), fontBold, on(theme[cBack]), leftLine)
		if hasEdit(i) {
			f := spoolField(i)
			roundBox(dc, f, col(cCard), smallRadius())
			roundFrame(dc, f, int32(max(1, px(1))), ref(mix(theme[cCard], theme[cText], 18)), smallRadius())
		}
	}
	e := form.spool
	if form.ownBrand { // zurück zur Liste
		r := formRow(fBrand)
		dropButton(dc, rc(int(r.R)-px(38), int(r.T), int(r.R), int(r.B)), "")
	} else {
		dropButton(dc, formRow(fBrand), e.Brand)
	}
	dropButton(dc, formRow(fMaterial), e.Material)
	series := e.Series
	if series == "" {
		series = "ohne"
	}
	// Die Sorte ist nur Anzeige: Sie kommt mit der Farbe.
	sr := formRow(fSeries)
	text(dc, series, rc(int(sr.L)+px(12), int(sr.T), int(sr.R), int(sr.B)), font, muted(), leftLine)
	dropButton(dc, formRow(fDiameter), sizeText(e.Diameter))
	choose := "Aus Herstellerfarben wählen"
	if len(colorsFor(formBrand(), e.Material)) == 0 {
		choose = "Keine Liste – Sorte und Farbe wählen"
	}
	dropButton(dc, formRow(fColor), choose)
	sw := formSwatch()
	zone(sw)
	if c, ok := cleanHex(editText(form.edits[fHex])); ok {
		v, _ := parseHex(c)
		drawSwatch(dc, sw, v)
	} else {
		greyButton(dc, sw, "wählen", font)
	}
	dropButton(dc, formRow(fWeight), weightText(e.Weight))
	dropButton(dc, formRow(fPlace), placeText(e.Location))
	if form.error != "" {
		y := int(formSave().T) - px(30)
		text(dc, form.error, rc(px(20), y, px(spoolWidth-20), y+px(24)), fontBold, ref(mix(theme[cDelete], theme[cText], 35)), leftLine)
	}
	button(dc, formSave(), "Speichern")
	greyButton(dc, formCancel(), "Abbrechen", fontBold)
	greyButton(dc, formReset(), "Zurücksetzen", fontBold)
}

func formBrand() string {
	if form.ownBrand {
		return ""
	}
	return form.spool.Brand
}

func spoolMenu(list []menuItem) {
	popupAt(spoolWindow, list)
	if spoolWindow != 0 {
		invalidate.Call(spoolWindow, 0, 0)
	}
}

func brandMenu() {
	var list []menuItem
	for _, b := range stock.brands() {
		list = append(list, menuItem{label: b, action: func() {
			form.spool.Brand, form.ownBrand = b, false
			dropBrandEdit()
		}})
	}
	list = append(list, menuItem{}, menuItem{label: "Neu anlegen …", action: func() {
		form.ownBrand = true
		if form.edits[fBrand] == 0 {
			formEdit(fBrand, "")
		}
		setFocus.Call(form.edits[fBrand])
	}})
	spoolMenu(list)
}

// setSeries übernimmt die Sorte zur gewählten Farbe. Bambu TPU 75A gibt es
// nur in 2,85 mm, die anderen Bambu-Sorten nur in 1,75 mm.
func setSeries(series string) {
	form.spool.Series = series
	if formBrand() != "Bambu Lab" || form.spool.Material != "TPU" {
		return
	}
	form.spool.Diameter = 1.75
	if series == "75A" {
		form.spool.Diameter = 2.85
	}
}

// colorMenu: immer alle Sorten, darunter die Farben der Sorte.
func colorMenu() {
	own := func(series string) menuItem {
		return menuItem{label: "Eigene Farbe …", action: func() {
			if chooseColor() {
				setSeries(series)
			}
		}}
	}
	var list []menuItem
	all := colorsFor(formBrand(), form.spool.Material)
	for _, s := range all {
		series := seriesName(form.spool.Material, s.Name)
		var colors []menuItem
		for n, c := range s.Colors {
			colors = append(colors, menuItem{label: c.Name, swatch: c.Hex, breaks: n > 0 && n%16 == 0,
				action: func() {
					form.spool.Hex = c.Hex
					setSeries(series)
					setField(fHex, c.Hex)
					setField(fName, c.Name)
				}})
		}
		if len(all) == 1 && series == "" {
			list = colors
		} else {
			list = append(list, menuItem{label: s.Name, sub: append(colors, menuItem{}, own(series))})
		}
	}
	if all == nil { // ohne Farbliste: Sorte wählen, dann die Farbe selbst
		for _, series := range seriesOf(stock.Spools, form.spool.Material) {
			list = append(list, menuItem{label: form.spool.Material + " " + series, sub: []menuItem{own(series)}})
		}
	}
	if list == nil {
		chooseColor()
		return
	}
	last := own("")
	last.label = "Eigene Farbe ohne Sorte …"
	list = append(list, menuItem{}, last)
	spoolMenu(list)
}

func chooseColor() bool {
	current := uint32(0x808080)
	before := editText(form.edits[fHex])
	if c, ok := cleanHex(before); ok {
		current, _ = parseHex(c)
	}
	owner := spoolWindow
	v, ok := pickColor(owner, current, func(c uint32) {
		setField(fHex, hexText(c))
		invalidate.Call(owner, 0, 0)
	}, func() { setField(fHex, before) })
	if ok {
		setField(fHex, hexText(v))
	}
	invalidate.Call(owner, 0, 0)
	return ok
}

func clickSpoolForm(x, y int) {
	e := &form.spool
	brand := formRow(fBrand)
	if form.ownBrand {
		brand.L = brand.R - int32(px(38))
	}
	switch {
	case inside(x, y, brand):
		brandMenu()
	case inside(x, y, formRow(fMaterial)):
		var list []menuItem
		for _, m := range materials {
			list = append(list, menuItem{label: m, action: func() {
				if e.Material != m { // Farbe und Sorte gehören zum alten Material
					e.Hex, e.Color, e.Series = "", "", ""
					setField(fHex, "")
					setField(fName, "")
				}
				e.Material = m
				if !slices.Contains(diameters(m), e.Diameter) {
					e.Diameter = 1.75
				}
			}})
		}
		spoolMenu(list)
	case inside(x, y, formRow(fDiameter)):
		var list []menuItem
		for _, d := range diameters(e.Material) {
			list = append(list, menuItem{label: sizeText(d), action: func() { e.Diameter = d }})
		}
		spoolMenu(list)
	case inside(x, y, formRow(fColor)):
		colorMenu()
	case inside(x, y, formSwatch()):
		chooseColor()
	case inside(x, y, formRow(fWeight)):
		var list []menuItem
		for _, g := range spoolWeights {
			list = append(list, menuItem{label: weightText(g), action: func() {
				if r := fieldText(fRest); r == strconv.Itoa(e.Weight) || r == "" { // voll bleibt voll
					setField(fRest, strconv.Itoa(g))
				}
				e.Weight = g
			}})
		}
		spoolMenu(list)
	case inside(x, y, formRow(fPlace)):
		var list []menuItem
		for _, p := range append([]string{""}, stock.places()...) {
			list = append(list, menuItem{label: placeText(p), action: func() { e.Location = p }})
		}
		spoolMenu(list)
	case inside(x, y, formSave()):
		submitSpool()
	case inside(x, y, formReset()):
		resetSpool()
	case inside(x, y, formCancel()):
		closeSpool()
	}
}

func spoolProc(hwnd, msg, w, l uintptr) uintptr {
	if r, ok := quiet(msg, l); ok {
		return r
	}
	switch msg {
	case wmPaint:
		paintBuffered(hwnd, drawSpoolForm)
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
		spoolHover.move(hwnd, x, y)
		return 0
	case 0x2A3: // Maus hat das Fenster verlassen
		spoolHover.move(hwnd, -1, -1)
		return 0
	case wmLButtonUp:
		clickSpoolForm(xy(l))
		return 0
	case wmCommand:
		if form.filling || w>>16 != 0x300 {
			return 0
		}
		switch l {
		case form.edits[fCount], form.edits[fRest]: // nur Zahlen, ohne Ton
			t := editText(l)
			clean := digitsOnly(t)
			if len(clean) > 4 {
				clean = clean[:4]
			}
			if clean != t {
				field := fCount
				if l == form.edits[fRest] {
					field = fRest
				}
				setField(field, clean)
				sendMessage.Call(l, 0xB1, uintptr(len(clean)), uintptr(len(clean)))
			}
		case form.edits[fHex]:
			invalidate.Call(hwnd, 0, 0)
		}
		return 0
	case wmCtlColorEdit:
		setTextColor.Call(w, on(theme[cCard]))
		setBkColor.Call(w, col(cCard))
		return editBrush
	case wmClose:
		closeSpool()
		return 0
	case wmDestroy:
		spoolWindow = 0
		return 0
	}
	r, _, _ := defWindowProc.Call(hwnd, msg, w, l)
	return r
}
