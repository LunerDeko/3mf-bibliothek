// Fenster "Einstellungen": links die Kategorien, rechts deren Inhalt.
package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unsafe"
)

const (
	pageSlicers = iota
	pageColors
	pageAPIColors
	pageSlicerColors
	pageAPIs
)

var pages = []struct {
	name string
	sub  bool // Unterkategorie (eingerückt)
}{{"Slicer", false}, {"Farben", false}, {"API", true}, {"Slicer", true}, {"APIs", false}}

var appColors = []int{cBack, cSide, cCard, cPreview, cAccent, cText, cHidden, cDelete}
var apiColors = []int{cExternal, cForeign}

const wmPrefsDone = 0x8005

var (
	prefsPage   int
	prefsEdit   uintptr // Eingabefeld für API-Name oder API-Key
	prefsSecret bool
	prefsCommit func(string)
)

const prefsWidth = 800

func navRect(i int) rect {
	y := px(16 + i*42)
	return rc(px(12), y, px(196), y+px(36))
}

// updateButton sitzt ganz unten in der Kategorienleiste.
func updateButton() rect {
	b := prefsHeight() - px(12)
	return rc(px(12), b-px(36), px(196), b)
}
func prefRow(i int) rect {
	y := px(16 + i*46)
	return rc(px(216), y, px(784), y+px(38))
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
	y := px(16 + i*54)
	return rc(px(216), y, px(784), y+px(48))
}
func slicerListEnd() int { return int(slicerRow(max(1, len(config.Slicers))).T) }
func slicerButton(i int) rect {
	l := px(216 + i*288)
	return rc(l, slicerListEnd(), l+px(280), slicerListEnd()+px(36))
}
func slicerOption(i int) rect {
	y := slicerListEnd() + px(52+i*46)
	return rc(px(216), y, px(784), y+px(38))
}
func thresholdRect() rect {
	r := slicerOption(1)
	return rc(int(r.L)+px(180), int(r.T)+px(7), int(r.L)+px(240), int(r.B)-px(7))
}

// prefsHeight: so hoch wie die längste Seite, damit das Fenster beim Wechseln ruhig bleibt.
func prefsHeight() int {
	rows := max(len(appColors)+1, len(chosen()), len(config.APIs)+3)
	return max(int(prefRow(rows).T), int(slicerOption(2).T), int(navRect(len(pages)+2).T)) + px(8)
}

// ---- Öffnen und Aktualisieren

func openSettings(page int) {
	if page == pageSlicers {
		refreshSlicers()
	}
	endPrefsEdit(true)
	prefsPage = page
	openTool(&prefsWindow, "ThreeMFPraeferenzen", "Einstellungen", px(prefsWidth), prefsHeight())
	syncPrefs()
}

// syncPrefs passt Größe und Zahlenfeld an die aktuelle Seite an.
func syncPrefs() {
	if prefsWindow == 0 {
		return
	}
	r := windowRect(px(prefsWidth), prefsHeight())
	setWindowPos.Call(prefsWindow, 0, 0, 0, uintptr(r.R-r.L), uintptr(r.B-r.T), 0x2|0x4|0x10)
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
				0x40000000|0x10000000|0x00800000|0x2000|0x1, uintptr(t.L), uintptr(t.T), uintptr(t.R-t.L), uintptr(t.B-t.T), prefsWindow, 0, appInstance, 0)
			sendMessage.Call(thresholdEdit, wmSetFont, fontBold, 1)
			sendMessage.Call(thresholdEdit, 0xC5, 2, 0)
		} else {
			moveWindow.Call(thresholdEdit, uintptr(t.L), uintptr(t.T), uintptr(t.R-t.L), uintptr(t.B-t.T), 1)
		}
	}
	invalidate.Call(prefsWindow, 0, 0)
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
			box(dc, rect{r.L, r.T, r.L + int32(px(4)), r.B}, col(cAccent))
		}
		text(dc, p.name, rect{r.L + int32(px(14)), r.T, r.R, r.B}, fontBold, on(theme[cSide]), leftLine)
	}
	card := func(r rect, label string) {
		box(dc, r, col(cCard))
		text(dc, label, rect{r.L + int32(px(12)), r.T, r.R - int32(px(194)), r.B}, font, on(theme[cCard]), leftLine)
	}
	colorRow := func(r rect, label string, color uint32) {
		hoverFill(dc, r, theme[cCard])
		text(dc, label, rect{r.L + int32(px(12)), r.T, r.R - int32(px(194)), r.B}, font, on(theme[cCard]), leftLine)
		s := rect{r.R - int32(px(186)), r.T + int32(px(7)), r.R - int32(px(128)), r.B - int32(px(7))}
		greyButton(dc, resetRect(r), "Zurücksetzen", font)
		box(dc, rect{s.L - 1, s.T - 1, s.R + 1, s.B + 1}, on(theme[cCard]))
		box(dc, s, ref(color))
	}
	up := updateButton()
	text(dc, fmt.Sprintf("Version %d", currentVersion()), rect{up.L, up.T - int32(px(24)), up.R, up.T}, font, muted(), centered)
	greyButton(dc, up, "Nach Update suchen", fontBold)
	switch prefsPage {
	case pageSlicers:
		for i, s := range config.Slicers {
			r := slicerRow(i)
			hoverFill(dc, r, theme[cCard])
			check := rc(int(r.L)+px(12), int(r.T)+px(14), int(r.L)+px(32), int(r.T)+px(34))
			if s.Selected {
				box(dc, check, col(cAccent))
				text(dc, "\uE73E", check, iconFont, on(theme[cAccent]), centered)
			} else {
				frame(dc, check, int32(max(1, px(2))), muted())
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
	case pageColors, pageAPIColors:
		list := appColors
		if prefsPage == pageAPIColors {
			list = apiColors
		}
		for n, i := range list {
			colorRow(prefRow(n), colorInfo[i].label, theme[i])
		}
		if prefsPage == pageColors {
			button(dc, prefRow(len(list)), "Alle Farben zurücksetzen")
		}
	case pageSlicerColors:
		for n, i := range chosen() {
			s := config.Slicers[i]
			label := s.Name
			if s.Proposed {
				label += " (Vorschlag)"
			}
			colorRow(prefRow(n), label, s.color())
		}
		if len(chosen()) == 0 {
			text(dc, "Noch kein Slicer ausgewählt (Kategorie „Slicer“).", prefRow(0), font, on(theme[cBack]), centered)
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
func clickColor(x, y int, r rect, current uint32, set func(string)) bool {
	switch {
	case inside(x, y, resetRect(r)):
		set("")
	case inside(x, y, r):
		if v, ok := pickColor(prefsWindow, current); ok {
			set(fmt.Sprintf("#%06X", v))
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
	if inside(x, y, updateButton()) {
		startUpdate()
		return
	}
	for i := range pages {
		if inside(x, y, navRect(i)) {
			prefsPage = i
			syncPrefs()
			return
		}
	}
	switch prefsPage {
	case pageSlicers:
		clickSlicerPage(x, y)
	case pageColors, pageAPIColors:
		list := appColors
		if prefsPage == pageAPIColors {
			list = apiColors
		}
		for n, i := range list {
			if clickColor(x, y, prefRow(n), theme[i], func(v string) { setAppColor(colorInfo[i].key, v) }) {
				return
			}
		}
		if prefsPage == pageColors && inside(x, y, prefRow(len(list))) {
			config.Colors = nil
			for i := range config.Slicers {
				config.Slicers[i].Color = ""
			}
			loadTheme()
			store()
			applyTheme()
			repaint()
		}
	case pageSlicerColors:
		for n, i := range chosen() {
			set := func(v string) {
				config.Slicers[i].Color = v
				if v != "" {
					config.Slicers[i].Proposed = false
				}
				store()
				slicersChanged()
			}
			if clickColor(x, y, prefRow(n), config.Slicers[i].color(), set) {
				return
			}
		}
	case pageAPIs:
		clickAPIPage(x, y)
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

func prefsProc(hwnd, msg, w, l uintptr) uintptr {
	switch msg {
	case wmPaint:
		paintBuffered(hwnd, drawPrefs)
		return 0
	case wmEraseBkgnd:
		return 1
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
	case wmDestroy:
		commitThreshold()
		prefsWindow, thresholdEdit, prefsEdit = 0, 0, 0
		return 0
	}
	r, _, _ := defWindowProc.Call(hwnd, msg, w, l)
	return r
}
