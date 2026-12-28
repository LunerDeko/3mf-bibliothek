// Fenster "Drucker hinzufügen": alle Drucker der Liste, nach Marken getrennt.
package main

import (
	"fmt"
	"slices"
	"strings"
	"unsafe"
)

const (
	pickerColumns = 4
	pickerLabel   = 110 // Spalte mit dem Markennamen
	pickerCell    = 248
)

var (
	pickerWindow uintptr
	pickerHover  = hoverArea{at: point{-1, -1}}
)

// pickerLayout liefert Kacheln (in Reihenfolge der Liste), Trennlinien,
// Marken-Beschriftungen, den Fertig-Knopf und die Höhe des Inhalts.
func pickerLayout() (cells, lines, labels []rect, done rect, height int) {
	width := px(pickerLabel + pickerColumns*pickerCell + 20)
	y := px(12)
	for g, group := range printerPresets {
		if g > 0 {
			lines = append(lines, rc(px(12), y+px(6), width-px(12), y+px(6)+max(1, px(1))))
			y += px(15)
		}
		labels = append(labels, rc(px(14), y, px(pickerLabel+8), y+px(34)))
		for i := range group.models {
			l := px(pickerLabel+12) + i%pickerColumns*px(pickerCell)
			t := y + i/pickerColumns*px(38)
			cells = append(cells, rc(l, t, l+px(pickerCell-6), t+px(34)))
		}
		y += (len(group.models) + pickerColumns - 1) / pickerColumns * px(38)
	}
	done = rc(width-px(152), y+px(10), width-px(12), y+px(46))
	return cells, lines, labels, done, y + px(58)
}

// Feste Größe (nur Titelleiste und Schließen), damit keine Drucker verschwinden.
const pickerStyle = 0x00C80000

func openPrinterPicker() {
	if pickerWindow != 0 {
		showWindow.Call(pickerWindow, 9)
		setForeground.Call(pickerWindow)
		return
	}
	_, _, _, _, height := pickerLayout()
	r := rc(0, 0, px(pickerLabel+pickerColumns*pickerCell+20), height)
	adjustRect.Call(uintptr(unsafe.Pointer(&r)), pickerStyle, 0)
	pickerWindow, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u("ThreeMFDrucker"))), uintptr(unsafe.Pointer(u("Drucker hinzufügen"))),
		pickerStyle|0x10000000|0x02000000, 0x80000000, 0x80000000, uintptr(r.R-r.L), uintptr(r.B-r.T), window, 0, appInstance, 0)
	applyTheme()
}

func hasPrinter(name string) int {
	return slices.IndexFunc(config.Printers, func(p Printer) bool { return p.Name == name })
}

func drawPicker(dc uintptr) {
	pickerHover.begin()
	box(dc, rc(0, 0, px(2000), px(4000)), col(cBack))
	cells, lines, labels, done, _ := pickerLayout()
	for _, r := range lines {
		box(dc, r, ref(mix(theme[cCard], theme[cText], 40)))
	}
	n, missing := 0, ""
	for g, group := range printerPresets {
		text(dc, group.brand, labels[g], fontBold, on(theme[cBack]), leftLine)
		for _, p := range group.models {
			r := cells[n]
			n++
			fill, textColor, sizeColor := theme[cCard], on(theme[cCard]), muted()
			added := hasPrinter(p.Name) >= 0
			if added {
				fill, textColor = theme[cAccent], on(theme[cAccent])
				sizeColor = textColor
			}
			if slicer := missingIn(p.Name); slicer != "" {
				// Dunkel: nicht wählbar. Schon hinzugefügte lassen sich noch entfernen.
				missing = slicer
				fill = mix(theme[cBack], fill, 45)
				textColor = ref(mix(theme[cText], theme[cBack], 60))
				sizeColor = textColor
				if added {
					hoverFill(dc, r, fill)
				} else {
					roundBox(dc, r, ref(fill), smallRadius())
				}
			} else {
				hoverFill(dc, r, fill)
			}
			name := strings.TrimPrefix(p.Name, group.brand+" ")
			// Die Maße bekommen genau ihre Breite, der Name den Rest.
			size := fmt.Sprintf("%g×%g×%g", p.X, p.Y, p.Z)
			left := r.R - int32(textWidth(dc, size, font)+px(10))
			text(dc, name, rect{r.L + int32(px(8)), r.T, left - int32(px(6)), r.B}, fontBold, textColor, leftLine)
			text(dc, size, rect{left, r.T, r.R - int32(px(2)), r.B}, font, sizeColor, leftLine)
		}
	}
	hint := "Anklicken zum Hinzufügen, erneut klicken zum Entfernen."
	if missing != "" {
		hint += " Dunkle Drucker gibt es in " + missing + " nicht."
	}
	text(dc, hint, rc(px(14), int(done.T), int(done.L)-px(8), int(done.B)), font, muted(), leftLine)
	button(dc, done, "Fertig")
}

func clickPicker(x, y int) {
	cells, _, _, done, _ := pickerLayout()
	if inside(x, y, done) {
		destroyWindow.Call(pickerWindow)
		return
	}
	n := 0
	for _, group := range printerPresets {
		for _, p := range group.models {
			if inside(x, y, cells[n]) {
				if i := hasPrinter(p.Name); i >= 0 {
					removePrinter(i)
				} else if missingIn(p.Name) == "" {
					addPrinter(p)
				}
				return
			}
			n++
		}
	}
}

func pickerProc(hwnd, msg, w, l uintptr) uintptr {
	switch msg {
	case wmPaint:
		paintBuffered(hwnd, drawPicker)
		return 0
	case wmEraseBkgnd:
		return 1
	case wmMouseMove:
		trackLeave(hwnd)
		x, y := xy(l)
		pickerHover.move(hwnd, x, y)
		return 0
	case 0x2A3: // Maus hat das Fenster verlassen
		pickerHover.move(hwnd, -1, -1)
		return 0
	case wmLButtonUp:
		clickPicker(xy(l))
		return 0
	case 0x100: // Taste
		if w == 0x1B {
			destroyWindow.Call(hwnd)
		}
		return 0
	case wmDestroy:
		pickerWindow = 0
		return 0
	}
	r, _, _ := defWindowProc.Call(hwnd, msg, w, l)
	return r
}
