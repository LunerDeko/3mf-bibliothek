// Einstellungen → Filament.
package main

import (
	"fmt"
	"slices"
)

func limitButton(i int) rect { // 0 "−", 1 "+"
	r := prefRow(4)
	l := int(r.R) - px(84) + i*px(40)
	return rc(l, int(r.T)+px(5), l+px(34), int(r.B)-px(5))
}

func panelModeRect() rect {
	r := prefRow(0)
	return rc(int(r.R)-px(220), int(r.T)+px(5), int(r.R)-px(6), int(r.B)-px(5))
}

var panelModes = []string{"Unten links", "Seitenleiste rechts", "Neben der Kachel"}

var panelPlaces = []string{"", "right", "tile"} // passend zu panelModes

func drawFilamentPage(dc uintptr, card func(rect, string)) {
	card(prefRow(0), "Farben bei 3MF-Dateien")
	mode := panelModes[0]
	if i := slices.Index(panelPlaces, config.PanelPlace); i >= 0 {
		mode = panelModes[i]
	}
	greyButton(dc, panelModeRect(), mode+"  ▾", fontBold)
	toggle := func(i int, on_ bool, label string) {
		r := prefRow(i)
		hoverFill(dc, r, theme[cCard])
		check := rc(int(r.L)+px(12), int(r.T)+px(9), int(r.L)+px(32), int(r.T)+px(29))
		if on_ {
			roundBox(dc, check, col(cAccent), px(5))
			text(dc, "\uE73E", check, iconFont, on(theme[cAccent]), centered)
		} else {
			roundFrame(dc, check, int32(max(1, px(2))), muted(), px(5))
		}
		text(dc, label, rc(int(r.L)+px(44), int(r.T), int(r.R), int(r.B)), fontBold, on(theme[cCard]), leftLine)
	}
	toggle(1, !config.NoPanelPreview, "Vorschaubild beim Farbabgleich anzeigen")
	toggle(2, config.EyeColors, "Farbvergleich wie das Auge")
	toggle(3, config.LowWarn, "Warnen, wenn der Bestand knapp wird")
	if config.LowWarn {
		card(prefRow(4), fmt.Sprintf("Knapp ab höchstens %d g je Farbe", max(1, config.LowLimit)*1000))
		greyButton(dc, limitButton(0), "−", fontBold)
		greyButton(dc, limitButton(1), "+", fontBold)
	}
	s := config.steps()
	for n, i := range []int{2, 1, 0} {
		r := prefRow(barRow + n)
		card(r, fmt.Sprintf("Restbalken %s ab %d g", []string{"Orange", "Gelb", "Grün"}[i], s[i]))
		greyButton(dc, stepButton(n, 0), "−", fontBold)
		greyButton(dc, stepButton(n, 1), "+", fontBold)
	}
	below := prefRow(barRow + 3)
	text(dc, fmt.Sprintf("Unter %d g ist der Balken rot.", s[0]), below, font, muted(), leftLine)
	card(prefRow(qrRow), "QR-Codes aller Lagerorte")
	greyButton(dc, qrButton(), "Drucken …", fontBold)
}

const barRow = 5 // erste Zeile der Balkengrenzen

// qrRow: die Zeile zum Drucken der Lagerort-Codes.
const qrRow = barRow + 4

func qrButton() rect {
	r := prefRow(qrRow)
	return rc(int(r.R)-px(126), int(r.T)+px(5), int(r.R)-px(6), int(r.B)-px(5))
}

// stepButton: n = Zeile (Grün, Gelb, Orange), side 0: weniger, 1: mehr.
func stepButton(n, side int) rect {
	return rightButtonSmall(prefRow(barRow+n), side)
}

func rightButtonSmall(r rect, side int) rect {
	right := int(r.R) - px(6) - (1-side)*px(48)
	return rc(right-px(42), int(r.T)+px(5), right, int(r.B)-px(5))
}

func clickFilamentPage(x, y int) {
	switch {
	case inside(x, y, qrButton()):
		printPlaceCodes(stock.places()...)
	case inside(x, y, panelModeRect()):
		var list []menuItem
		for i, name := range panelModes {
			list = append(list, menuItem{label: name, action: func() {
				config.PanelPlace = panelPlaces[i]
				applyFilamentPrefs()
			}})
		}
		popupAt(prefsWindow, list)
	case inside(x, y, prefRow(1)):
		config.NoPanelPreview = !config.NoPanelPreview
		applyFilamentPrefs()
	case inside(x, y, prefRow(2)):
		config.EyeColors = !config.EyeColors
		applyFilamentPrefs()
	case inside(x, y, prefRow(3)):
		config.LowWarn = !config.LowWarn
		applyFilamentPrefs()
	case config.LowWarn && inside(x, y, limitButton(0)):
		config.LowLimit = max(1, config.LowLimit-1)
		applyFilamentPrefs()
	case config.LowWarn && inside(x, y, limitButton(1)):
		config.LowLimit = min(99, max(1, config.LowLimit)+1)
		applyFilamentPrefs()
	default:
		for n, i := range []int{2, 1, 0} {
			for side, by := range []int{-barStep, barStep} {
				if inside(x, y, stepButton(n, side)) {
					s := moveStep(config.steps(), i, by)
					config.BarOrange, config.BarYellow, config.BarGreen = s[0], s[1], s[2]
					applyFilamentPrefs()
					return
				}
			}
		}
	}
}

func applyFilamentPrefs() {
	eyeColors = config.EyeColors
	shareBars(config)
	store()
	syncPrefs()
	if filamentView {
		refreshSpools()
		return
	}
	filter()
}
