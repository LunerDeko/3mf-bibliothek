// Beta: STL-Dateien ankreuzen und daraus eine 3MF erstellen; Seite "Drucker".
package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var (
	saveFileName = comdlg32.NewProc("GetSaveFileNameW")

	picked   = map[string]bool{} // angekreuzte STL-Dateien (Pfad)
	separate bool                // jede STL auf eine eigene Platte
	building bool
)

// pickedFiles: in der Reihenfolge der Bibliothek; Verschwundenes zählt nicht.
func pickedFiles() []File {
	var list []File
	for _, f := range all {
		if picked[f.Path] {
			list = append(list, f)
		}
	}
	return list
}

func currentLimit() int {
	s, ok := defaultSlicer(config)
	if !ok {
		return 1
	}
	return plateLimit(slicerFamily(s.Path))
}

func currentPrinter() (Printer, bool) {
	for _, p := range config.Printers {
		if p.Name == config.Printer {
			return p, true
		}
	}
	if len(config.Printers) > 0 {
		return config.Printers[0], true
	}
	return Printer{}, false
}

func pickRect(x, y int) rect {
	r := x + px(8) + imageSize - px(6)
	t := y + px(14)
	return rc(r-px(28), t, r, t+px(28))
}

func drawPick(dc uintptr, f File, x, y int) {
	if !isSTL(f.Name) {
		return
	}
	r := pickRect(x, y)
	if picked[f.Path] {
		hoverFill(dc, r, theme[cAccent])
		text(dc, "\uE73E", r, iconFont, on(theme[cAccent]), centered)
		return
	}
	hoverFill(dc, r, theme[cCard])
	frame(dc, r, int32(max(1, px(2))), muted())
}

func togglePick(path string) {
	if picked[path] {
		delete(picked, path)
	} else if limit := currentLimit(); separate && len(pickedFiles()) >= limit {
		alert(fmt.Sprintf("Bei „eigene Platten“ kannst du mit deinem Standard-Slicer höchstens %d STL-Dateien auswählen.", limit))
	} else {
		picked[path] = true
	}
	repaint()
}

// Leiste in der zweiten Kopfzeile: 0 eine Platte, 1 eigene Platten, 2 Drucker, 3 erstellen, 4 aufheben.
func barRect(i int) rect {
	widths := []int{120, 130, 250, 140, 90}
	l := sideWidth() + px(150)
	for _, w := range widths[:i] {
		l += px(w + 8)
	}
	return rc(l, px(58), l+px(widths[i]), px(88))
}

func barVisible() bool { return !shop && len(pickedFiles()) > 0 }

func drawPlateBar(dc uintptr) {
	if !barVisible() {
		return
	}
	box(dc, rc(sideWidth(), px(56), int(barRect(4).R)+px(2000), headerHeight()), col(cBack))
	label := fmt.Sprintf("%d STL gewählt", len(pickedFiles()))
	if building {
		label = "Wird erstellt …"
	}
	text(dc, label, rc(sideWidth()+px(16), px(58), sideWidth()+px(146), px(88)), fontBold, on(theme[cBack]), leftLine)
	toggle := func(i int, name string, active bool) {
		if active {
			button(dc, barRect(i), name)
		} else {
			greyButton(dc, barRect(i), name, fontBold)
		}
	}
	toggle(0, "Eine Platte", !separate || currentLimit() < 2)
	if currentLimit() < 2 { // ausgegraut
		box(dc, barRect(1), col(cCard))
		text(dc, "Eigene Platten", barRect(1), font, muted(), centered)
	} else {
		toggle(1, "Eigene Platten", separate)
	}
	name := "Drucker anlegen …"
	if p, ok := currentPrinter(); ok {
		name = p.Name + "  ▾"
	}
	greyButton(dc, barRect(2), name, fontBold)
	button(dc, barRect(3), "3MF erstellen")
	greyButton(dc, barRect(4), "Aufheben", fontBold)
}

// clickPlates behandelt Kreuzchen und Leiste; true: verarbeitet.
func clickPlates(x, y int, double bool) bool {
	if shop {
		return false
	}
	if f, cx, cy, ok := fileAt(x, y); ok && isSTL(f.Name) && inside(x, y, pickRect(cx, cy)) {
		if !double {
			togglePick(f.Path)
		}
		return true
	}
	if !barVisible() || y < px(56) || y >= headerHeight() || x < sideWidth() {
		return false
	}
	switch {
	case double || building:
	case inside(x, y, barRect(0)):
		separate = false
	case inside(x, y, barRect(1)):
		limit := currentLimit()
		switch {
		case limit < 2:
			alert("Eigene Platten gehen mit diesem Standard-Slicer nicht. Wähle in den Einstellungen Bambu Studio, OrcaSlicer oder PrusaSlicer.")
		case len(pickedFiles()) > limit:
			alert(fmt.Sprintf("Mit deinem Standard-Slicer gehen höchstens %d eigene Platten. Gewählt sind %d Dateien.", limit, len(pickedFiles())))
		default:
			separate = true
		}
	case inside(x, y, barRect(2)):
		if len(config.Printers) == 0 {
			openSettings(pagePrinters)
			break
		}
		var list []menuItem
		for _, p := range config.Printers {
			list = append(list, menuItem{label: p.label(), action: func() { config.Printer = p.Name; store() }})
		}
		popup(list)
	case inside(x, y, barRect(3)):
		createPlates()
	case inside(x, y, barRect(4)):
		clear(picked)
	}
	repaint()
	return true
}

func askTarget(dir string) (string, bool) {
	buf := make([]uint16, 32768)
	copy(buf, utf16.Encode([]rune("Platten.3mf")))
	pattern := utf16.Encode([]rune("3MF-Dateien (*.3mf)\x00*.3mf\x00\x00"))
	o := openName{Owner: window, Filter: &pattern[0], File: &buf[0], MaxFile: uint32(len(buf)), InitialDir: u(dir),
		Title: u("3MF speichern unter"), DefExt: u("3mf"), Flags: 0x2 | 0x8 | 0x800}
	o.Size = uint32(unsafe.Sizeof(o))
	if ok, _, _ := saveFileName.Call(uintptr(unsafe.Pointer(&o))); ok == 0 {
		return "", false
	}
	target := syscall.UTF16ToString(buf)
	if !strings.EqualFold(filepath.Ext(target), ".3mf") {
		target += ".3mf"
		if isFile(target) {
			alert("Diese Datei gibt es schon. Bitte einen anderen Namen wählen.")
			return "", false
		}
	}
	return target, true
}

// createPlates läuft im Hintergrund, damit das Fenster bedienbar bleibt.
func createPlates() {
	files := pickedFiles()
	printer, ok := currentPrinter()
	if !ok {
		alert("Lege zuerst unter Einstellungen → Drucker deinen Drucker an.")
		openSettings(pagePrinters)
		return
	}
	slicer, hasSlicer := defaultSlicer(config)
	family := familyPlain
	if hasSlicer {
		family = slicerFamily(slicer.Path)
	}
	own := separate && plateLimit(family) > 1
	if own && len(files) > plateLimit(family) {
		alert(fmt.Sprintf("Höchstens %d eigene Platten sind möglich.", plateLimit(family)))
		return
	}
	tint := theme[cSTL]
	building = true
	repaint()
	fail := func(err error) {
		run(func() {
			building = false
			repaint()
			alert(err.Error())
		})
	}
	go func() {
		defer func() { // eine defekte Datei darf das Programm nicht beenden
			if recover() != nil {
				fail(errors.New("Die 3MF konnte nicht erstellt werden."))
			}
		}()
		var models []*model
		budget := maxTriangles
		for _, f := range files {
			m, err := loadModel(f.Path, budget)
			if err != nil {
				fail(err)
				return
			}
			budget -= len(m.tris)
			models = append(models, m)
		}
		warnings := arrange(models, printer, own)
		thumbnail := thumbnailPNG(files[0].Path, tint)
		run(func() {
			building = false
			repaint()
			if len(warnings) > 0 {
				if len(warnings) > 10 {
					warnings = append(slices.Clip(warnings[:10]), "…")
				}
				if ask("Passt nicht ganz", strings.Join(warnings, "\n")+"\n\nTrotzdem erstellen?", 0x4|0x100) != 6 {
					return
				}
			}
			target, ok := askTarget(filepath.Dir(files[0].Path))
			if !ok {
				return
			}
			building = true
			repaint()
			go func() {
				if err := write3MF(target, models, printer, family, thumbnail); err != nil {
					fail(err)
					return
				}
				run(func() {
					building = false
					clear(picked)
					rescan()
					if !hasSlicer {
						alert("Die 3MF wurde erstellt.")
					} else if ask("3MF erstellt", "Die 3MF wurde erstellt.\n\nJetzt in "+slicer.Name+" öffnen?\nStelle dort den Drucker „"+printer.Name+"“ ein.", 0x4) == 6 {
						openWith(slicer, File{Path: target})
					}
				})
			}()
		})
	}()
}

// ---- Seite "Drucker": eigene Drucker, darunter Hinzufügen.

func printerRows() int { return len(config.Printers) + 3 }

func drawPrinterPage(dc uintptr) {
	for n, p := range config.Printers {
		r := prefRow(n)
		box(dc, r, col(cCard))
		text(dc, p.label(), rect{r.L + int32(px(12)), r.T, r.R - int32(px(144)), r.B}, font, on(theme[cCard]), leftLine)
		del := rightButton(r, 0)
		hoverFill(dc, del, theme[cDelete])
		text(dc, "Entfernen", del, fontBold, on(theme[cDelete]), centered)
	}
	n := len(config.Printers)
	button(dc, prefRow(n), "+  Drucker aus Liste hinzufügen")
	greyButton(dc, prefRow(n+1), "+  Eigenen Drucker eintragen", fontBold)
	if prefsEdit != 0 {
		text(dc, "Name Breite x Tiefe x Höhe, z. B. „Mein Drucker 250x210x220“, dann Enter.", prefRow(n+2), font, muted(), leftLine)
	}
}

func addPrinter(p Printer) {
	i := slices.IndexFunc(config.Printers, func(o Printer) bool { return o.Name == p.Name })
	if i >= 0 {
		config.Printers[i] = p
	} else {
		config.Printers = append(config.Printers, p)
	}
	store()
	syncPrefs()
	repaint()
}

func clickPrinterPage(x, y int) {
	for n := range config.Printers {
		if inside(x, y, rightButton(prefRow(n), 0)) {
			config.Printers = slices.Delete(config.Printers, n, n+1)
			store()
			syncPrefs()
			repaint()
			return
		}
	}
	n := len(config.Printers)
	switch {
	case inside(x, y, prefRow(n)):
		var list []menuItem
		for _, group := range printerPresets {
			var sub []menuItem
			for _, p := range group.models {
				sub = append(sub, menuItem{label: p.label(), action: func() { addPrinter(p) }})
			}
			list = append(list, menuItem{label: group.brand, sub: sub})
		}
		popupFor(prefsWindow, list)
	case inside(x, y, prefRow(n+1)):
		startPrefsEdit("", prefRow(n+1), false, func(input string) {
			if strings.TrimSpace(input) == "" {
				return
			}
			p, err := parsePrinter(input)
			if err != nil {
				alert(err.Error())
				return
			}
			addPrinter(p)
		})
		invalidate.Call(prefsWindow, 0, 0)
	}
}
