// Zurück und Vor im Hauptfenster.
package main

import (
	"slices"
)

var (
	history    navHistory
	navigating bool
	ancestor   = user32.NewProc("GetAncestor")
)

func currentPlace() navPlace {
	switch {
	case filamentView:
		return navPlace{Filament: true}
	case shop:
		return navPlace{Shop: true, API: apiView}
	}
	return navPlace{Folder: selected}
}

// navTrack läuft nach jeder Änderung der Ansicht und beim Scrollen.
func navTrack() {
	if !navigating && !switching {
		history.visit(currentPlace(), scroll)
	}
}

func placeExists(p navPlace) bool {
	switch {
	case p.Filament:
		return true
	case p.Shop:
		return slices.ContainsFunc(config.APIs, func(a APIEntry) bool { return a.ID == p.API })
	case p.Folder == "":
		return true
	}
	_, hidden := hiddenBy(p.Folder, config.Hidden)
	return !hidden && slices.Contains(dirsWithFiles(all), p.Folder)
}

// closeFirst schließt, was offen ist; true: damit ist der Druck verbraucht.
func closeFirst() bool {
	switch {
	case filamentView && stockSelecting:
		setStockSelecting(false)
	case !filamentView && selecting && !shop:
		setSelecting(false)
	case panelFile() >= 0:
		i, path := panelFile(), selPath
		_, wasY := slotPos(cardSlot(i))
		selPath = ""
		updateScroll()
		keepInView(path, wasY)
		repaint()
	default:
		return false
	}
	return true
}

func goHistory(dir int) {
	if building || dragFile != nil {
		return
	}
	finishRename(true)
	if dir < 0 && config.BackCloses && closeFirst() {
		return
	}
	e, ok := history.step(dir, placeExists)
	if !ok {
		return
	}
	navigating = true
	defer func() { navigating = false }()
	armed, selPath = "", ""
	switchView(e.Filament)
	if !e.Filament {
		shop = e.Shop
		if e.Shop {
			apiView = e.API
		} else {
			selected = e.Folder
			if e.Folder != "" {
				expanded = accordion(e.Folder, true) // im Ordnerbaum zeigen
			}
		}
		clampSide()
		filter()
	}
	scroll = e.Scroll
	updateScroll()
	repaint()
}

// navMessage fängt Daumentasten und Alt+Pfeile ab; true: verarbeitet.
func navMessage(m *msgT) bool {
	var dir int
	switch {
	case m.Message == 0x20C: // WM_XBUTTONUP: 1 hintere, 2 vordere Taste
		switch m.W >> 16 & 0xFFFF {
		case 1:
			dir = -1
		case 2:
			dir = 1
		}
	case m.Message == 0x104 && (m.W == 0x25 || m.W == 0x27): // Alt+← / Alt+→
		dir = int(m.W) - 0x26
	case m.Message == wmKeyDown && (m.W == 0xA6 || m.W == 0xA7): // manche Maustreiber
		dir = 1
		if m.W == 0xA6 {
			dir = -1
		}
	}
	if dir == 0 {
		return false
	}
	// Nur im Hauptfenster, nicht in Einstellungen und anderen Fenstern.
	if root, _, _ := ancestor.Call(m.Hwnd, 2); root != window {
		return false
	}
	goHistory(dir)
	return true
}
