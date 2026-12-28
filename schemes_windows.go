// Einstellungen → Farben: Schema wechseln und speichern.
package main

func schemeButton() rect {
	r := prefRow(0)
	return rect{r.L + int32(px(180)), r.T + int32(px(5)), r.R - int32(px(6)), r.B - int32(px(5))}
}

func drawSchemeRows(dc uintptr, card func(rect, string)) {
	card(prefRow(0), "Farbschema")
	label := activeScheme(config).Name
	if schemeChanged(config) {
		label += " (geändert)"
	}
	greyButton(dc, schemeButton(), label+"  ▾", fontBold)
	if prefsEdit != 0 && !prefsSecret { // Eingabefeld für den Namen
		card(prefRow(1), "")
		return
	}
	button(dc, prefRow(1), "Farbschema speichern")
}

func clickSchemeRows(x, y int) bool {
	switch {
	case inside(x, y, schemeButton()):
		var list []menuItem
		for _, s := range allSchemes(config) {
			list = append(list, menuItem{label: s.Name, action: func() { chooseScheme(s.Name) }})
		}
		if active := activeScheme(config).Name; !isPreset(active) {
			list = append(list, menuItem{}, menuItem{label: "„" + active + "“ löschen", action: func() {
				if confirm("Farbschema löschen", "„"+active+"“ wirklich löschen?", "Löschen", "Abbrechen") {
					deleteScheme(&config, active)
					forgetImport()
					colorsChanged()
				}
			}})
		}
		popup(list)
	case inside(x, y, prefRow(1)):
		name := activeScheme(config).Name
		if isPreset(name) {
			name = nextSchemeName(config)
		}
		r := prefRow(1)
		startPrefsEdit(name, rc(int(r.L)+px(8), int(r.T)+px(7), int(r.R)-px(8), int(r.B)-px(7)), false, func(v string) {
			saveScheme(&config, v)
			forgetImport() // gespeichert heißt behalten
			colorsChanged()
		})
		invalidate.Call(prefsWindow, 0, 0)
	default:
		return false
	}
	return true
}

func chooseScheme(name string) {
	if schemeChanged(config) && !confirm("Farbschema wechseln", "Die nicht gespeicherten Farbänderungen gehen verloren.", "Wechseln", "Abbrechen") {
		return
	}
	switchScheme(name)
}

func switchScheme(name string) {
	useScheme(&config, name)
	forgetImport()
	colorsChanged()
}

func colorsChanged() {
	loadTheme()
	store()
	applyTheme()
	repaint()
	syncPrefs()
}
