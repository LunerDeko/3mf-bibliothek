// STL-Dateien ankreuzen und daraus eine 3MF erstellen; Seite "Drucker".
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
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
	picking  bool // Auswahlmodus: erst dann gibt es Kreuzchen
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

// missingIn: Name des Standard-Slicers, falls er diesen Drucker nicht kennt.
func missingIn(printer string) string {
	s, _ := defaultSlicer(config)
	return unsupportedIn(s.Path, printer)
}

// currentPrinter: der gewählte Drucker, sonst der erste, den der Slicer kennt.
// Die Wahl selbst bleibt gespeichert und gilt wieder, sobald der Slicer passt.
func currentPrinter() (Printer, bool) {
	var first *Printer
	for i, p := range config.Printers {
		if missingIn(p.Name) != "" {
			continue
		}
		if p.Name == config.Printer {
			return p, true
		}
		if first == nil {
			first = &config.Printers[i]
		}
	}
	if first == nil {
		return Printer{}, false
	}
	return *first, true
}

func pickRect(x, y int) rect {
	r := x + px(8) + imageSize - px(6)
	t := y + px(14)
	return rc(r-px(28), t, r, t+px(28))
}

func previewRect(x, y int) rect { return rc(x+px(8), y+px(8), x+px(8)+imageSize, y+px(8)+imageSize) }

func drawPick(dc uintptr, f File, x, y int) {
	if picking && isSTL(f.Name) {
		drawCheck(dc, picked[f.Path], x, y)
	}
}

// drawCheck zeichnet das Kästchen, angekreuzt mit Rahmen um die Vorschau.
func drawCheck(dc uintptr, checked bool, x, y int) {
	r := pickRect(x, y)
	if checked {
		roundFrame(dc, previewRect(x, y), int32(px(3)), col(cAccent), smallRadius())
		roundBox(dc, r, col(cAccent), smallRadius())
		text(dc, "\uE73E", r, iconFont, on(theme[cAccent]), centered)
		return
	}
	roundBox(dc, r, col(cCard), smallRadius())
	roundFrame(dc, r, int32(max(1, px(2))), muted(), px(5))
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

// setPicking schaltet den Auswahlmodus um. Die Kacheln ändern dabei ihre Höhe,
// die oberste sichtbare Reihe bleibt stehen.
func setPicking(on bool) {
	row := scroll / (cardHeight() + px(16))
	picking = on
	scroll = row * (cardHeight() + px(16))
	updateScroll()
	repaint()
}

func stopPicking() {
	clear(picked)
	setPicking(false)
}

// startButton: Knopf oben neben dem Umschalter für die Dateiarten.
func startButton() rect {
	l := typeEnd() + px(10)
	return rc(l, toolTop(), l+px(170), toolBottom())
}

func startVisible() bool {
	return !shop && !checking() && !config.NoSTL && config.TypeFilter != typeSTEP && config.Folder != "" && !scanning &&
		slices.ContainsFunc(all, func(f File) bool { return isSTL(f.Name) })
}

// Leiste im Auswahlmodus: 0 eine Platte, 1 eigene Platten, 2 Drucker, 3 erstellen, 4 abbrechen.
func barRect(i int) rect {
	widths := []int{120, 130, 210, 120, 100}
	l := gridLeft() + px(144)
	for _, w := range widths[:i] {
		l += px(w + 8)
	}
	return rc(l, px(58), l+px(widths[i]), px(88))
}

func barVisible() bool { return !shop && picking }

func drawPlateBar(dc uintptr) {
	if startVisible() {
		button(dc, startButton(), "3MF Datei erstellen")
	}
	if !barVisible() {
		return
	}
	box(dc, rc(sideWidth(), px(56), int(barRect(4).R)+px(2000), headerHeight()), col(cBack))
	n := len(pickedFiles())
	label := fmt.Sprintf("%d STL gewählt", n)
	switch {
	case building:
		label = "Wird erstellt …"
	case n == 0:
		label = "STLs anklicken"
	}
	text(dc, label, rc(gridLeft(), px(58), gridLeft()+px(140), px(88)), fontBold, on(theme[cBack]), leftLine)
	toggle := func(i int, name string, active bool) {
		if active {
			button(dc, barRect(i), name)
		} else {
			greyButton(dc, barRect(i), name, fontBold)
		}
	}
	toggle(0, "Eine Platte", !separate || currentLimit() < 2)
	if currentLimit() < 2 { // ausgegraut
		roundBox(dc, barRect(1), col(cCard), smallRadius())
		text(dc, "Eigene Platten", barRect(1), font, muted(), centered)
	} else {
		toggle(1, "Eigene Platten", separate)
	}
	name := "Drucker anlegen …"
	if len(config.Printers) > 0 {
		name = "Drucker wählen  ▾"
	}
	if p, ok := currentPrinter(); ok {
		name = p.Name + "  ▾"
	}
	greyButton(dc, barRect(2), name, fontBold)
	if n > 0 {
		button(dc, barRect(3), "Erstellen")
	} else {
		roundBox(dc, barRect(3), col(cCard), smallRadius())
		text(dc, "Erstellen", barRect(3), font, muted(), centered)
	}
	greyButton(dc, barRect(4), "Abbrechen", fontBold)
}

// clickPlates behandelt Startknopf, Auswahl und Leiste; true: verarbeitet.
func clickPlates(x, y int, double bool) bool {
	if shop {
		return false
	}
	if startVisible() && inside(x, y, startButton()) {
		if !double {
			setPicking(true)
		}
		return true
	}
	if !picking {
		return false
	}
	// Ein Klick irgendwo auf die Vorschau kreuzt an.
	if f, cx, cy, ok := fileAt(x, y); ok && isSTL(f.Name) && inside(x, y, previewRect(cx, cy)) {
		if !double {
			togglePick(f.Path)
		}
		return true
	}
	if y < px(56) || y >= headerHeight() || x < sideWidth() {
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
			item := menuItem{label: p.Name, detail: fmt.Sprintf("%g × %g × %g mm", p.X, p.Y, p.Z),
				action: func() { config.Printer = p.Name; store() }}
			if slicer := missingIn(p.Name); slicer != "" {
				item.label += "\tnicht in " + slicer
				item.disable = true
			}
			list = append(list, item)
		}
		popup(list)
	case inside(x, y, barRect(3)):
		if len(pickedFiles()) > 0 {
			createPlates()
		}
	case inside(x, y, barRect(4)):
		stopPicking()
	}
	repaint()
	return true
}

// chooseTemplate lässt ein im Slicer gespeichertes Projekt wählen und merkt sich
// dessen Einstellungen beim Drucker.
func chooseTemplate(printer Printer, slicerName string) (projectSettings, bool) {
	none := projectSettings{}
	if !confirm("Vorlage nötig", slicerName+" zeigt mehrere Druckplatten nur, wenn die 3MF deine Druckereinstellungen enthält.\n\n"+
		"Einmalig: Öffne "+slicerName+", stelle „"+printer.Name+"“ ein, lege irgendein Modell auf die Platte und speichere das Projekt (Strg+S).\n\n"+
		"Jetzt diese Projektdatei auswählen?", "OK", "Abbrechen") {
		return none, false
	}
	buf := make([]uint16, 32768)
	pattern := utf16.Encode([]rune("3MF-Projekte (*.3mf)\x00*.3mf\x00\x00"))
	o := openName{Owner: window, Filter: &pattern[0], File: &buf[0], MaxFile: uint32(len(buf)),
		Title: u("Gespeichertes Projekt wählen"), Flags: 0x1000 | 0x800 | 0x8}
	o.Size = uint32(unsafe.Sizeof(o))
	if ok, _, _ := openFileName.Call(uintptr(unsafe.Pointer(&o))); ok == 0 {
		return none, false
	}
	s, ok := readSettings(syscall.UTF16ToString(buf))
	if !ok {
		alert("In dieser Datei stehen keine Druckereinstellungen. Bitte ein in " + slicerName + " gespeichertes Projekt wählen.")
		return none, false
	}
	if !s.sameBed(printer) && openDialog("Anderes Druckbett", fmt.Sprintf("Das Projekt ist für %s (%.0f × %.0f mm), dein Drucker hat %.0f × %.0f mm.\n\nTrotzdem verwenden?", s.model, s.x, s.y, printer.X, printer.Y), "Verwenden", "Abbrechen", "", false, true) != 1 {
		return none, false
	}
	sum := sha256.Sum256([]byte(printer.Name))
	file := filepath.Join(dataDir(), "vorlagen", hex.EncodeToString(sum[:8])+".config")
	if os.MkdirAll(filepath.Dir(file), 0o755) == nil && os.WriteFile(file, s.data, 0o600) == nil {
		for i := range config.Printers {
			if config.Printers[i].Name == printer.Name {
				config.Printers[i].Template = file
			}
		}
		store()
	}
	return s, true
}

// savedSettings: die früher gewählte Vorlage dieses Druckers.
func savedSettings(p Printer) (projectSettings, bool) {
	if p.Template == "" {
		return projectSettings{}, false
	}
	data, err := os.ReadFile(p.Template)
	if err != nil {
		return projectSettings{}, false
	}
	return parseSettings(data)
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
	if !ok && len(config.Printers) > 0 {
		alert("Keiner deiner Drucker ist im Standard-Slicer enthalten. Lege einen passenden an oder wähle in den Einstellungen einen anderen Slicer.")
		openSettings(pagePrinters)
		return
	}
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
	// Bambu/Orca: ohne Projekteinstellungen gäbe es nur eine Platte.
	var settings *projectSettings
	if family == familyBambu && own && separate && len(files) > 1 {
		s, ok := savedSettings(printer)
		if !ok {
			if s, ok = chooseTemplate(printer, slicer.Name); !ok {
				return
			}
		}
		settings = &s
		// Das Raster richtet sich nach dem Bett in den Einstellungen.
		printer.X, printer.Y = s.x, s.y
		if s.z > 0 {
			printer.Z = s.z
		}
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
				if openDialog("Passt nicht ganz", strings.Join(warnings, "\n")+"\n\nTrotzdem erstellen?", "Erstellen", "Abbrechen", "", false, true) != 1 {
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
				if err := write3MF(target, models, printer, family, thumbnail, settings); err != nil {
					fail(err)
					return
				}
				run(func() {
					building = false
					stopPicking()
					rescan()
					if !hasSlicer {
						alert("Die 3MF wurde erstellt.")
						return
					}
					note := "Stelle dort den Drucker „" + printer.Name + "“ ein."
					if settings != nil {
						note = "Drucker und Druckprofil stammen aus deiner Vorlage, bitte vor dem Drucken prüfen."
					}
					if confirm("3MF erstellt", "Die 3MF wurde erstellt.\n\nJetzt in "+slicer.Name+" öffnen?\n\n"+note, "Öffnen", "Nicht jetzt") {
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
	// Namensspalte: so breit wie der längste Name der Liste, damit die Maße untereinander stehen.
	column := 0
	for _, group := range printerPresets {
		for _, p := range group.models {
			column = max(column, textWidth(dc, p.Name, font))
		}
	}
	for n, p := range config.Printers {
		r := prefRow(n)
		roundBox(dc, r, col(cCard), smallRadius())
		size := fmt.Sprintf("%g × %g × %g mm", p.X, p.Y, p.Z)
		left, right := int(r.L)+px(12), int(r.R)-px(144)
		// In schmalen Fenstern weicht der Name, die Maße bleiben ganz sichtbar.
		line := left + max(0, min(column+px(12), right-left-textWidth(dc, size, font)-px(28)))
		text(dc, p.Name, rc(left, int(r.T), line, int(r.B)), font, on(theme[cCard]), leftLine)
		box(dc, rc(line+px(12), int(r.T)+px(9), line+px(12)+max(1, px(1)), int(r.B)-px(9)), ref(mix(theme[cCard], theme[cText], 30)))
		text(dc, size, rc(line+px(26), int(r.T), right, int(r.B)), font, on(theme[cCard]), leftLine)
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

func removePrinter(n int) {
	config.Printers = slices.Delete(config.Printers, n, n+1)
	store()
	syncPrefs()
	repaint()
}

func clickPrinterPage(x, y int) {
	for n := range config.Printers {
		if inside(x, y, rightButton(prefRow(n), 0)) {
			removePrinter(n)
			return
		}
	}
	n := len(config.Printers)
	switch {
	case inside(x, y, prefRow(n)):
		openPrinterPicker()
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
