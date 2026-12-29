// Kopfleiste: Name, die beiden Bibliotheken und rechts die Einstellungen.
package main

import "unsafe"

const appName = "3D-Druck Bibliothek"

var (
	setViewport = gdi32.NewProc("SetViewportOrgEx")

	titleFont    uintptr
	filamentView bool // Filament- statt Modell-Bibliothek
	switching    bool // das Suchfeld wird gerade umgestellt

	// Suche und Rollposition bleiben je Bibliothek erhalten.
	librarySearch, stockSearch string
	libraryScroll, stockScroll int
)

func topBar() int { return px(64) }

// Alle Flächen der Kopfleiste liegen oberhalb von y = 0. Die Bibliotheken
// beginnen bündig mit dem Bereich neben der Seitenleiste.
func tabRect(i int) rect {
	l := sideWidth() + px(16) + i*px(150)
	return rc(l, -topBar()+px(12), l+px(140), -px(12))
}
func settingsButton() rect {
	w, _ := clientSize()
	return rc(w-px(164), -topBar()+px(13), w-px(14), -px(13))
}

// In der Kopfleiste steht nur Allgemeines; was zu einer Bibliothek gehört,
// liegt in deren Bereich darunter.
func drawTopBar(dc uintptr) {
	w, _ := clientSize()
	hoverOff = dragging
	box(dc, rc(0, -topBar(), w, 0), col(cSide))
	box(dc, rc(0, -max(1, px(1)), w, 0), ref(mix(theme[cSide], theme[cText], 22)))
	text(dc, appName, rc(px(20), -topBar(), sideWidth(), 0), titleFont, on(theme[cSide]), leftLine)
	for i, label := range []string{"Modelle", "Filament"} {
		r := tabRect(i)
		active := filamentView == (i == 1)
		fill, border := mix(theme[cSide], theme[cText], 5), mix(theme[cSide], theme[cText], 18)
		if active {
			fill = mix(theme[cSide], theme[cText], 10)
		}
		hoverFill(dc, r, fill)
		roundFrame(dc, r, int32(max(1, px(1))), ref(border), smallRadius())
		color := muted()
		if active {
			color = on(fill)
			box(dc, rc(int(r.L)+px(14), int(r.B)-px(3), int(r.R)-px(14), int(r.B)), col(cAccent))
		}
		text(dc, label, r, fontBold, color, centered)
	}
	greyButton(dc, settingsButton(), "Einstellungen", fontBold)
}

func topClick(x, y int) {
	switch {
	case inside(x, y, tabRect(0)):
		switchView(false)
	case inside(x, y, tabRect(1)):
		switchView(true)
	case inside(x, y, settingsButton()):
		openSettings(prefsPage)
	}
}

// "Aktualisieren" gehört zur Modell-Bibliothek: rechts neben der Suche.
func refreshButton() rect {
	l := max(gridRight()-px(140), int(searchBox().R)+px(10))
	return rc(l, toolTop(), l+px(140), toolBottom())
}

func setText(h uintptr, s string) { setWindowText.Call(h, uintptr(unsafe.Pointer(u(s)))) }

func switchView(filament bool) {
	if filament == filamentView || building {
		return
	}
	finishRename(true)
	armed = ""
	if picking {
		stopPicking()
	}
	if selecting {
		setSelecting(false)
	}
	switching = true
	if filament {
		librarySearch, libraryScroll, scroll = editText(search), scroll, stockScroll
		filamentView = true
		setText(search, stockSearch)
		showBarcodeField()
		refreshSpools()
		setFocus.Call(barcodeEdit)
	} else {
		stockSearch, stockScroll, scroll = editText(search), scroll, libraryScroll
		filamentView = false
		stockSelecting = false
		setText(search, librarySearch)
		hideBarcodeField()
		filter()
		setFocus.Call(window)
	}
	switching = false
	navTrack()
	repaint()
}
