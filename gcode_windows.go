package main

import (
	"os"
	"path/filepath"
	"slices"
)

// gcodeOf: 3MF-Pfad → geslicte Datei derselben Kachel.
var gcodeOf = map[string]File{}

// group: die Datei samt ihrer geslicten.
func group(f File) []File {
	if g, ok := gcodeOf[f.Path]; ok {
		return []File{f, g}
	}
	return []File{f}
}

func paths(files []File) (list []string) {
	for _, f := range files {
		list = append(list, f.Path)
	}
	return
}

func combined(path string) bool { _, ok := gcodeOf[path]; return ok }

// printUse: Verbrauch aus der neueren der beiden Dateien, die Angaben hat.
func printUse(f File) []plateUse {
	own := useFor(f)
	if g, ok := gcodeOf[f.Path]; ok {
		if use := useFor(g); len(use) > 0 && (len(own) == 0 || g.Modified >= f.Modified) {
			return use
		}
	}
	return own
}

func setRenamed(old, target []string) {
	for i := range all {
		if n := slices.Index(old, all[i].Path); n >= 0 {
			all[i].Path, all[i].Name = target[n], filepath.Base(target[n])
		}
	}
}

// moveGroup verschiebt eine zusammengefasste Kachel; beide Dateien bleiben beisammen.
func moveGroup(files []File, rel string) {
	old := paths(files)
	dir := filepath.Join(config.Folder, rel)
	var targets, taken []string
	for _, p := range old {
		if _, err := os.Stat(p); err != nil {
			alert("Die Datei gibt es nicht mehr. Bitte auf „Aktualisieren“ klicken.")
			return
		}
		target := filepath.Join(dir, filepath.Base(p))
		targets = append(targets, target)
		if _, err := os.Lstat(target); err == nil {
			taken = append(taken, target)
		}
	}
	if len(taken) > 0 {
		switch openDialog("Datei schon vorhanden", "Im Zielordner gibt es „"+filepath.Base(taken[0])+"“ schon.\n\n"+
			"Beim Ersetzen kommen die vorhandenen Dateien in den Papierkorb. Beim Behalten bekommen die neuen eine Nummer.",
			"Ersetzen", "Beide behalten", "Abbrechen", false, true) {
		case 1:
			for _, t := range taken {
				if !recycle(t) {
					return
				}
				dropFromList(t)
			}
		case 2:
			targets = freeGroup(dir, old)
		default:
			return
		}
	}
	for i := range old {
		if _, err := moveTo(old[i], targets[i]); err != nil {
			for j := range i {
				_, _ = moveTo(targets[j], old[j])
			}
			alert("Verschieben nicht möglich.\n\n" + err.Error())
			return
		}
	}
	for i := range all {
		if n := slices.Index(old, all[i].Path); n >= 0 {
			all[i].Path, all[i].Name, all[i].Sub = targets[n], filepath.Base(targets[n]), rel
		}
	}
	selPath = targets[0]
	refreshView()
	rescan()
}

// deleteGroup: beide Dateien auf einmal in den Papierkorb.
func deleteGroup(files []File) {
	list := paths(files)
	if noBin(list[0]) && openDialog("Endgültig löschen", "Auf diesem Laufwerk gibt es keinen Papierkorb. Die 3MF und ihre GCODE-Datei werden endgültig gelöscht.",
		"Löschen", "Abbrechen", "", true, true) != 1 {
		return
	}
	gone := remove(list)
	for _, p := range gone {
		dropFromList(p)
	}
	if len(gone) > 0 {
		selPath = ""
		refreshView()
		if scanning {
			rescan()
		}
	}
}
