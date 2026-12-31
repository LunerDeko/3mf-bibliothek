// "Mehrere auswählen": Dateien ankreuzen und gemeinsam löschen.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

var (
	selecting bool
	marked    = map[string]bool{}
)

// selectMode: Ankreuzen zum Löschen läuft.
func selectMode() bool { return selecting && !shop }

// checking: eine der beiden Auswahlarten läuft, die Kacheln haben keine Slicer-Knöpfe.
func checking() bool { return picking || selecting }

// selectButton steht hinter "3MF Datei erstellen" (ohne STL hinter den Filtern).
func selectButton() rect {
	l := int(startButton().R) + px(10)
	if config.NoSTL {
		l = typeEnd() + px(10) // bündig unter dem Reiter "Filament"
	}
	return rc(l, toolTop(), l+px(170), toolBottom())
}

func selectVisible() bool {
	return !shop && !checking() && config.Folder != "" && !scanning && len(all) > 0
}

func setSelecting(on bool) {
	row := scroll / (cardHeight() + px(16))
	selecting, armed = on, ""
	clear(marked)
	scroll = row * (cardHeight() + px(16))
	updateScroll()
	repaint()
}

// markedShown: nur was angekreuzt UND gerade zu sehen ist, wird gelöscht.
func markedShown() (files []File) {
	for _, f := range shown {
		if marked[f.Path] {
			files = append(files, f)
		}
	}
	return
}

func allMarked() bool { return len(shown) > 0 && len(markedShown()) == len(shown) }

// selectBar: 0 alle bzw. keine, 1 löschen, 2 abbrechen.
func selectBar(i int) rect {
	widths := []int{150, 110, 100}
	l := gridLeft() + px(144)
	for _, w := range widths[:i] {
		l += px(w + 8)
	}
	return rc(l, px(58), l+px(widths[i]), px(88))
}

func drawSelectBar(dc uintptr) {
	if selectVisible() {
		greyButton(dc, selectButton(), "Mehrere auswählen", fontBold)
	}
	if !selectMode() {
		return
	}
	w, _ := clientSize()
	w -= panelReserve()
	box(dc, rc(sideWidth(), px(56), w, headerHeight()), col(cBack))
	n := len(markedShown())
	label := fmt.Sprintf("%d ausgewählt", n)
	if n == 0 {
		label = "Dateien anklicken"
	}
	text(dc, label, rc(gridLeft(), px(58), gridLeft()+px(140), px(88)), fontBold, on(theme[cBack]), leftLine)
	all := "Alle auswählen"
	if allMarked() {
		all = "Keine auswählen"
	}
	greyButton(dc, selectBar(0), all, fontBold)
	if n > 0 {
		hoverFill(dc, selectBar(1), theme[cDelete])
		text(dc, "Löschen", selectBar(1), fontBold, on(theme[cDelete]), centered)
	} else {
		roundBox(dc, selectBar(1), col(cCard), smallRadius())
		text(dc, "Löschen", selectBar(1), font, muted(), centered)
	}
	greyButton(dc, selectBar(2), "Abbrechen", fontBold)
}

// drawMark: Haken oben links auf der Vorschau.
func drawMark(dc uintptr, f File, x, y int) {
	if selectMode() {
		drawCheck(dc, marked[f.Path], x, y)
	}
}

// clickSelect behandelt Startknopf, Ankreuzen und Leiste; true: verarbeitet.
func clickSelect(x, y int, double bool) bool {
	if shop {
		return false
	}
	if selectVisible() && inside(x, y, selectButton()) {
		if !double {
			selPath = ""
			setSelecting(true)
		}
		return true
	}
	if !selecting {
		return false
	}
	if f, _, _, ok := fileAt(x, y); ok { // ein Klick irgendwo auf die Kachel kreuzt an
		if !double {
			marked[f.Path] = !marked[f.Path]
			repaint()
		}
		return true
	}
	if y < px(56) || y >= headerHeight() || x < sideWidth() {
		return false
	}
	switch {
	case double:
	case inside(x, y, selectBar(0)):
		on := !allMarked()
		clear(marked)
		for _, f := range shown {
			marked[f.Path] = on
		}
	case inside(x, y, selectBar(1)):
		deleteMarked()
	case inside(x, y, selectBar(2)):
		setSelecting(false)
	}
	repaint()
	return true
}

func deleteMarked() {
	files := markedShown()
	if len(files) == 0 {
		return
	}
	var paths, names []string
	for _, tile := range files {
		for _, f := range group(tile) {
			paths, names = append(paths, f.Path), append(names, f.Name)
		}
	}
	title := "Dateien löschen"
	if len(paths) == 1 {
		title = "Datei löschen"
	}
	if openDialog(title, deleteQuestion(names, noBin(paths[0])), "Löschen", "Abbrechen", "", true, true) != 1 {
		return
	}
	// Was inzwischen schon weg ist, gilt als gelöscht.
	paths = slices.DeleteFunc(paths, func(p string) bool {
		_, err := os.Stat(p)
		if err != nil {
			dropFromList(p)
		}
		return err != nil
	})
	gone := remove(paths)
	for _, p := range gone {
		dropFromList(p)
		delete(marked, p)
	}
	selPath = ""
	if len(gone) == len(paths) {
		setSelecting(false)
	}
	refreshView()
	if scanning {
		rescan()
	}
}

// deleteFolder löscht einen Ordner der Seitenleiste samt Inhalt.
func deleteFolder(rel string) {
	if rel == "" || config.Folder == "" { // den Hauptordner nie
		return
	}
	path := filepath.Join(config.Folder, rel)
	if _, err := os.Stat(path); err != nil {
		alert("Den Ordner gibt es nicht mehr. Bitte auf „Aktualisieren“ klicken.")
		return
	}
	if openDialog("Ordner löschen", folderQuestion(path, noBin(path)), "Löschen", "Abbrechen", "", true, true) != 1 {
		return
	}
	if len(remove([]string{path})) == 1 {
		within := func(sub string) bool { return inFolder(sub, rel) }
		all = slices.DeleteFunc(all, func(f File) bool { return within(f.Sub) })
		dirs = slices.DeleteFunc(dirs, within)
		config.Hidden = slices.DeleteFunc(config.Hidden, within)
		if selected != "" && within(selected) {
			selected, scroll = parentOf(rel), 0
		}
		selPath = ""
		store()
		refreshView()
	}
	rescan() // auch wenn nur ein Teil gelöscht wurde
}
