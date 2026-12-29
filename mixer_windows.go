// Mischer: bis zu drei Farben nach Prozent mischen und als Rezept speichern.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unsafe"
)

const (
	mixWidth = 560
	mixList  = 4 // sichtbare Rezepte
)

// Eingabefelder
const (
	mCode    = 0 // 0..2: Farbcode je Platz
	mPercent = 3 // 3..4: Prozent für Platz 1 und 2
	mName    = 5
	mFields  = 6
)

var (
	mixWindow uintptr
	mixHover  = hoverArea{at: point{-1, -1}}
	mixer     struct {
		slots   [3]RecipePart // Hex leer: Platz frei; Percent: Eingabe
		edits   [mFields]uintptr
		recipes []Recipe
		scroll  int
		armed   int // Rezept, dessen Löschen bestätigt werden muss, sonst -1
		filling bool
	}
)

func recipesPath() string { return filepath.Join(filepath.Dir(configPath()), "mischungen.json") }

func mixRow(i int) int { return px(16 + i*44) }
func mixPick(i int) rect {
	return rc(px(64), mixRow(i), px(304), mixRow(i)+px(36))
}
func mixBox(f int) rect {
	switch {
	case f == mName:
		return rc(px(100), px(256), px(390), px(292))
	case f >= mPercent:
		y := mixRow(f - mPercent)
		return rc(px(424), y, px(494), y+px(36))
	}
	return rc(px(312), mixRow(f), px(416), mixRow(f)+px(36))
}
func mixClear() rect { return rc(px(522), mixRow(2)+px(4), px(550), mixRow(2)+px(32)) }
func mixSave() rect  { return rc(px(398), px(256), px(mixWidth-20), px(292)) }
func recipeRow(n int) rect {
	y := px(340 + n*44)
	return rc(px(20), y, px(mixWidth-20), y+px(40))
}
func recipeDelete(r rect) rect {
	return rc(int(r.R)-px(92), int(r.T)+px(4), int(r.R)-px(4), int(r.B)-px(4))
}

func showMixer() {
	if mixWindow != 0 {
		return
	}
	list, err := loadRecipes(recipesPath())
	if err != nil {
		_ = os.Rename(recipesPath(), recipesPath()+".defekt")
		alert("Die Rezepte konnten nicht gelesen werden. Die Datei liegt jetzt als mischungen.json.defekt im Programmordner.\n\n" + err.Error())
	}
	mixer.recipes, mixer.scroll, mixer.armed = list, 0, -1
	mixer.slots = [3]RecipePart{{Percent: 50}, {}, {}}
	mixer.edits = [mFields]uintptr{}

	size := rc(0, 0, px(mixWidth), int(recipeRow(mixList).T)+px(32))
	adjustRect.Call(uintptr(unsafe.Pointer(&size)), pickerStyle, 0)
	w, h := int(size.R-size.L), int(size.B-size.T)
	var main rect
	getWindowRect.Call(window, uintptr(unsafe.Pointer(&main)))
	x, y := (int(main.L)+int(main.R)-w)/2, max(0, (int(main.T)+int(main.B)-h)/2)
	mixWindow, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u("ThreeMFMischer"))), uintptr(unsafe.Pointer(u("Mischer"))),
		pickerStyle|0x10000000|0x02000000, uintptr(x), uintptr(y), uintptr(w), uintptr(h), window, 0, appInstance, 0)
	if mixWindow == 0 {
		return
	}
	applyTheme()
	for f := range mFields {
		r := mixBox(f)
		mixer.filling = true
		mixer.edits[f], _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u("EDIT"))), 0, 0x40000000|0x10000000|0x80,
			uintptr(int(r.L)+px(10)), uintptr(int(r.T)+px(7)), uintptr(int(r.R-r.L)-px(20)), uintptr(px(22)), mixWindow, 0, appInstance, 0)
		mixer.filling = false
		sendMessage.Call(mixer.edits[f], wmSetFont, font, 1)
	}
	fillMixer()
	locked, _, _ := enableWindow.Call(window, 0)
	setForeground.Call(mixWindow)

	var m msgT
	for mixWindow != 0 {
		r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			postQuit.Call(0)
			break
		}
		if m.Message == wmKeyDown && (m.Hwnd == mixWindow || slices.Contains(mixer.edits[:], m.Hwnd)) {
			switch m.W {
			case 13:
				saveMix()
				continue
			case 27:
				closeMixer()
				continue
			case 9:
				nextMixField(m.Hwnd)
				continue
			}
		}
		if silent(&m) {
			continue
		}
		translateMsg.Call(uintptr(unsafe.Pointer(&m)))
		dispatchMsg.Call(uintptr(unsafe.Pointer(&m)))
	}
	if locked == 0 { // war vorher bedienbar
		enableWindow.Call(window, 1)
		setForeground.Call(window)
	}
}

func closeMixer() {
	enableWindow.Call(window, 1) // zuerst, damit der Fokus zurückkommt
	destroyWindow.Call(mixWindow)
}

func mixUsed() (used [3]bool, typed [3]int) {
	for i, s := range mixer.slots {
		used[i], typed[i] = s.Hex != "", s.Percent
	}
	return used, typed
}

// mixShares: Anteile je Platz; solange nur eine Farbe gewählt ist, zählt der
// zweite Platz als der letzte.
func mixShares() ([3]int, bool) {
	used, typed := mixUsed()
	ok := used[0]
	if !used[2] {
		used[0], used[1] = true, true
	}
	out, valid := shares(used, typed)
	return out, ok && valid && (mixer.slots[1].Hex != "" || mixer.slots[2].Hex != "")
}

// percentTyped: Platz i hat ein Eingabefeld (er ist nicht der letzte).
func percentTyped(i int) bool {
	return i == 0 || i == 1 && mixer.slots[1].Hex != "" && mixer.slots[2].Hex != ""
}

func setMixField(f int, value string) {
	mixer.filling = true
	setText(mixer.edits[f], value)
	mixer.filling = false
}

// showPercentFields blendet die Prozentfelder passend zur Anzahl der Farben ein.
func showPercentFields() {
	for i := range 2 {
		show := uintptr(0)
		if percentTyped(i) {
			show = 5
		}
		showWindow.Call(mixer.edits[mPercent+i], show)
	}
}

func fillMixer() {
	for i, s := range mixer.slots {
		setMixField(mCode+i, s.Hex)
	}
	for i := range 2 {
		v := ""
		if mixer.slots[i].Percent > 0 {
			v = strconv.Itoa(mixer.slots[i].Percent)
		}
		setMixField(mPercent+i, v)
	}
	showPercentFields()
	invalidate.Call(mixWindow, 0, 0)
}

// pickSlot belegt einen Platz mit einer Farbe.
func pickSlot(i int, hex, name, material string) {
	s := &mixer.slots[i]
	third := i == 2 && s.Hex == ""
	s.Hex, s.Name, s.Material = hex, name, material
	setMixField(mCode+i, hex)
	if third && hex != "" { // Platz 2 gibt die Hälfte seines Anteils ab
		rest := max(2, 100-mixer.slots[0].Percent)
		mixer.slots[1].Percent = (rest + 1) / 2
		setMixField(mPercent+1, strconv.Itoa(mixer.slots[1].Percent))
	}
	showPercentFields()
}

func mixColorMenu(i int) {
	var list, own []menuItem
	seen := map[string]bool{}
	for _, e := range stock.Spools {
		if e.Count == 0 || seen[e.Hex+e.Material+e.Series] {
			continue
		}
		seen[e.Hex+e.Material+e.Series] = true
		own = append(own, menuItem{label: e.Color + "  (" + strings.TrimSpace(e.Material+" "+e.Series) + ")", swatch: e.Hex,
			breaks: len(own) > 0 && len(own)%18 == 0, action: func() { pickSlot(i, e.Hex, e.Color, e.Material) }})
	}
	if own != nil {
		list = append(list, menuItem{label: "Aus meinem Bestand", sub: own}, menuItem{})
	}
	bambu := func(material string) (out []menuItem) {
		for _, s := range colorsFor("Bambu Lab", material) {
			var colors []menuItem
			for n, c := range s.Colors {
				colors = append(colors, menuItem{label: c.Name, swatch: c.Hex, breaks: n > 0 && n%16 == 0,
					action: func() { pickSlot(i, c.Hex, c.Name, material) }})
			}
			label := s.Name
			if label == "" {
				label = material
			}
			out = append(out, menuItem{label: label, sub: colors})
		}
		return out
	}
	list = append(list, bambu("PLA")...)
	var others []menuItem
	for _, m := range materials {
		if m != "PLA" {
			others = append(others, bambu(m)...)
		}
	}
	list = append(list, menuItem{label: "Andere Materialien", sub: others}, menuItem{},
		menuItem{label: "Farbe selbst wählen …", action: func() { pickOwnColor(i) }})
	popupAt(mixWindow, list)
	if mixWindow != 0 {
		invalidate.Call(mixWindow, 0, 0)
	}
}

func pickOwnColor(i int) {
	slots := mixer.slots
	current := uint32(0x808080)
	if slots[i].Hex != "" {
		current, _ = parseHex(slots[i].Hex)
	}
	owner := mixWindow
	v, ok := pickColor(owner, current, func(c uint32) {
		pickSlot(i, hexText(c), "", "")
		invalidate.Call(owner, 0, 0)
	}, func() {})
	if ok {
		pickSlot(i, hexText(v), "", "")
	} else {
		mixer.slots = slots
		fillMixer()
	}
	invalidate.Call(owner, 0, 0)
}

func mixName() string { return strings.TrimSpace(editText(mixer.edits[mName])) }

func mixRecipe() (Recipe, bool) {
	share, ok := mixShares()
	r := Recipe{Name: mixName()}
	for i, s := range mixer.slots {
		if s.Hex != "" {
			s.Percent = share[i]
			r.Parts = append(r.Parts, s)
		}
	}
	return r, ok
}

func storeRecipes() {
	if err := saveRecipes(recipesPath(), mixer.recipes); err != nil {
		alert("Die Rezepte konnten nicht gespeichert werden: " + err.Error())
	}
}

func saveMix() {
	r, ok := mixRecipe()
	switch {
	case !ok:
	case r.Name == "":
		setFocus.Call(mixer.edits[mName])
	default:
		mixer.recipes, mixer.armed = putRecipe(mixer.recipes, r), -1
		mixer.scroll = min(mixer.scroll, recipeIndex(mixer.recipes, r.Name))
		storeRecipes()
	}
	invalidate.Call(mixWindow, 0, 0)
}

func loadMix(r Recipe) {
	mixer.slots = [3]RecipePart{{Percent: 50}, {}, {}}
	for i, p := range r.Parts[:min(3, len(r.Parts))] {
		mixer.slots[i] = p
	}
	setMixField(mName, r.Name)
	fillMixer()
}

func nextMixField(from uintptr) {
	start := slices.Index(mixer.edits[:], from)
	for step := 1; step <= mFields; step++ {
		f := (start + step + mFields) % mFields
		if f >= mPercent && f < mName && !percentTyped(f-mPercent) {
			continue
		}
		setFocus.Call(mixer.edits[f])
		sendMessage.Call(mixer.edits[f], 0xB1, 0, ^uintptr(0))
		return
	}
}

// ownedText sagt, ob die Mischfarbe schon im Regal liegt.
func ownedText(hex string) (string, uintptr) {
	switch m := matchNeed(stock.Spools, Need{Hex: hex}); m.State {
	case matchHave:
		return "Hab ich schon: " + m.Name + " (" + rolls(m.Rolls) + ")", ref(mix(theme[cAccent], theme[cText], 20))
	case matchSimilar:
		return "Ähnlich im Bestand: " + m.Name + " (" + rolls(m.Rolls) + ")", on(theme[cBack])
	}
	return "Nicht im Bestand", muted()
}

func drawMixer(dc uintptr) {
	mixHover.begin()
	box(dc, rc(0, 0, px(2000), px(2000)), col(cBack))
	frame := func(f int) {
		r := mixBox(f)
		roundBox(dc, r, col(cCard), smallRadius())
		roundFrame(dc, r, int32(max(1, px(1))), ref(mix(theme[cCard], theme[cText], 18)), smallRadius())
	}
	share, ok := mixShares()
	for i, s := range mixer.slots {
		y := mixRow(i)
		sw := rc(px(20), y, px(56), y+px(36))
		if s.Hex != "" {
			v, _ := parseHex(s.Hex)
			drawSwatch(dc, sw, v)
		} else {
			roundFrame(dc, sw, int32(max(1, px(1))), muted(), px(6))
		}
		label := s.Name
		switch {
		case s.Hex == "" && i == 2:
			label = "3. Farbe (optional)"
		case s.Hex == "":
			label = "Farbe wählen"
		case label == "":
			label = "Eigene Farbe"
		}
		dropButton(dc, mixPick(i), label)
		frame(mCode + i)
		switch {
		case percentTyped(i):
			frame(mPercent + i)
			text(dc, "%", rc(px(500), y, px(520), y+px(36)), font, on(theme[cBack]), leftLine)
		case s.Hex != "":
			text(dc, fmt.Sprintf("%d %%", share[i]), rc(px(434), y, px(520), y+px(36)), fontBold, muted(), leftLine)
		}
	}
	if mixer.slots[2].Hex != "" {
		c := mixClear()
		hoverFill(dc, c, theme[cBack])
		text(dc, "\uE711", c, iconFont, on(theme[cBack]), centered)
	}

	// Ergebnis
	sw := rc(px(20), px(156), px(150), px(240))
	recipe, _ := mixRecipe()
	hex, valid := recipe.color()
	info := rc(px(166), px(156), px(mixWidth-20), px(240))
	line := func(n int, s string, f, color uintptr) {
		text(dc, s, rc(int(info.L), int(info.T)+px(n*26), int(info.R), int(info.T)+px(n*26+26)), f, color, leftLine)
	}
	if ok && valid {
		v, _ := parseHex(hex)
		drawSwatch(dc, sw, v)
		line(0, "Ergebnis (ungefähr)", font, muted())
		line(1, hex, fontBold, on(theme[cBack]))
		s, color := ownedText(hex)
		line(2, s, fontBold, color)
	} else {
		roundFrame(dc, sw, int32(max(1, px(1))), muted(), px(6))
		hint := "Wähle mindestens zwei Farben."
		if mixer.slots[0].Hex != "" && mixer.slots[1].Hex != "" {
			hint = "Die Prozente müssen zusammen unter 100 bleiben."
		}
		line(1, hint, font, muted())
	}

	text(dc, "Name", rc(px(20), px(256), px(94), px(292)), fontBold, on(theme[cBack]), leftLine)
	frame(mName)
	saveLabel := "Speichern"
	if recipeIndex(mixer.recipes, mixName()) >= 0 {
		saveLabel = "Aktualisieren"
	}
	if ok && mixName() != "" {
		button(dc, mixSave(), saveLabel)
	} else {
		greyButton(dc, mixSave(), saveLabel, fontBold)
	}

	text(dc, "Meine Rezepte", rc(px(20), px(308), px(mixWidth-20), px(336)), fontBold, col(cAccent), leftLine)
	if len(mixer.recipes) == 0 {
		text(dc, "Noch keine Rezepte gespeichert.", recipeRow(0), font, muted(), leftLine)
	}
	for n := range mixList {
		i := mixer.scroll + n
		if i >= len(mixer.recipes) {
			break
		}
		recipe, r := mixer.recipes[i], recipeRow(n)
		hoverFill(dc, r, theme[cCard])
		if hex, ok := recipe.color(); ok {
			v, _ := parseHex(hex)
			drawSwatch(dc, rc(int(r.L)+px(8), int(r.T)+px(7), int(r.L)+px(34), int(r.T)+px(33)), v)
		}
		text(dc, recipe.Name, rc(int(r.L)+px(44), int(r.T), int(r.L)+px(160), int(r.B)), fontBold, on(theme[cCard]), leftLine|0x8000)
		x := int(r.L) + px(168)
		for _, p := range recipe.Parts {
			v, _ := parseHex(p.Hex)
			drawSwatch(dc, rc(x, int(r.T)+px(13), x+px(14), int(r.T)+px(27)), v)
			label, color := fmt.Sprintf("%d %%", p.Percent), muted()
			if matchNeed(stock.Spools, Need{Material: p.Material, Hex: p.Hex}).State != matchHave {
				label, color = label+" fehlt", ref(mix(theme[cDelete], theme[cText], 35))
			}
			text(dc, label, rc(x+px(18), int(r.T), x+px(86), int(r.B)), font, color, leftLine)
			x += px(86)
		}
		del := recipeDelete(r)
		if mixer.armed == i {
			hoverFill(dc, del, theme[cDelete])
			text(dc, "Löschen?", del, fontBold, on(theme[cDelete]), centered)
		} else {
			greyButton(dc, del, "\uE74D", iconFont)
		}
	}
	if len(mixer.recipes) > mixList {
		y := int(recipeRow(mixList).T)
		text(dc, fmt.Sprintf("%d–%d von %d · Mausrad", mixer.scroll+1, mixer.scroll+mixList, len(mixer.recipes)),
			rc(px(20), y, px(mixWidth-20), y+px(24)), font, muted(), leftLine)
	}
}

func clickMixer(x, y int) {
	armed := mixer.armed
	mixer.armed = -1
	defer func() {
		if mixWindow != 0 {
			invalidate.Call(mixWindow, 0, 0)
		}
	}()
	for i := range mixer.slots {
		if inside(x, y, mixPick(i)) || inside(x, y, rc(px(20), mixRow(i), px(56), mixRow(i)+px(36))) {
			mixColorMenu(i)
			return
		}
	}
	switch {
	case mixer.slots[2].Hex != "" && inside(x, y, mixClear()):
		mixer.slots[2] = RecipePart{}
		setMixField(mCode+2, "")
		showPercentFields()
		return
	case inside(x, y, mixSave()):
		saveMix()
		return
	}
	for n := range mixList {
		i, r := mixer.scroll+n, recipeRow(n)
		if i >= len(mixer.recipes) || !inside(x, y, r) {
			continue
		}
		switch {
		case !inside(x, y, recipeDelete(r)):
			loadMix(mixer.recipes[i])
		case armed != i:
			mixer.armed = i
		default:
			mixer.recipes = slices.Delete(mixer.recipes, i, i+1)
			mixer.scroll = max(0, min(mixer.scroll, len(mixer.recipes)-mixList))
			storeRecipes()
		}
		return
	}
}

func mixerProc(hwnd, msg, w, l uintptr) uintptr {
	if r, ok := quiet(msg, l); ok {
		return r
	}
	switch msg {
	case wmPaint:
		paintBuffered(hwnd, drawMixer)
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
		mixHover.move(hwnd, x, y)
		return 0
	case 0x2A3:
		mixHover.move(hwnd, -1, -1)
		return 0
	case wmMouseWheel:
		step := 1
		if int16(w>>16) > 0 {
			step = -1
		}
		mixer.scroll = max(0, min(mixer.scroll+step, len(mixer.recipes)-mixList))
		mixer.armed = -1
		invalidate.Call(hwnd, 0, 0)
		return 0
	case wmLButtonUp:
		clickMixer(xy(l))
		return 0
	case wmCommand:
		if mixer.filling || w>>16 != 0x300 {
			return 0
		}
		f := slices.Index(mixer.edits[:], l)
		switch {
		case f < 0:
			return 0
		case f < mPercent: // Farbcode getippt
			hex, ok := cleanHex(editText(l))
			s := &mixer.slots[f]
			if ok && hex != s.Hex {
				third := f == 2 && s.Hex == ""
				s.Hex, s.Name, s.Material = hex, "", ""
				if third {
					mixer.slots[1].Percent = (max(2, 100-mixer.slots[0].Percent) + 1) / 2
					setMixField(mPercent+1, strconv.Itoa(mixer.slots[1].Percent))
				}
				showPercentFields()
			}
		case f < mName: // nur Zahlen, ohne Ton
			t := editText(l)
			clean := digitsOnly(t)
			if len(clean) > 2 {
				clean = clean[:2]
			}
			if clean != t {
				setMixField(f, clean)
				sendMessage.Call(l, 0xB1, uintptr(len(clean)), uintptr(len(clean)))
			}
			mixer.slots[f-mPercent].Percent, _ = strconv.Atoi(clean)
		}
		invalidate.Call(hwnd, 0, 0)
		return 0
	case wmCtlColorEdit:
		setTextColor.Call(w, on(theme[cCard]))
		setBkColor.Call(w, col(cCard))
		return editBrush
	case wmClose:
		closeMixer()
		return 0
	case wmDestroy:
		mixWindow = 0
		return 0
	}
	r, _, _ := defWindowProc.Call(hwnd, msg, w, l)
	return r
}
