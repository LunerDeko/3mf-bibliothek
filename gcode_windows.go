package main

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
)

// gcodeOf: 3MF-Pfad → geslicte Dateien derselben Kachel.
var gcodeOf = map[string][]File{}

// group: die Datei samt ihrer geslicten; die 3MF steht vorn.
func group(f File) []File { return append([]File{f}, gcodeOf[f.Path]...) }

func paths(files []File) (list []string) {
	for _, f := range files {
		list = append(list, f.Path)
	}
	return
}

func combined(path string) bool { return len(gcodeOf[path]) > 0 }

// printUse: alle Platten aus der 3MF und ihren GCODE-Dateien, je Platte die neueste.
func printUse(f File) []plateUse {
	files := group(f)
	slices.SortStableFunc(files, func(a, b File) int { return cmp.Compare(a.Modified, b.Modified) })
	var lists [][]plateUse
	for _, g := range files {
		use := slices.Clone(useFor(g))
		// Ohne Namen in der Datei hilft der Dateiname ("Projekt_Plattenname").
		if len(use) == 1 && use[0].Name == "" {
			use[0].Name = suffixName(plateSuffix(f.Path, g.Path))
		}
		lists = append(lists, use)
	}
	return mergeUse(lists...)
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
			"Ersetzen", "Alle behalten", "Abbrechen", false, true) {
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

// deleteGroup: alle Dateien der Kachel auf einmal in den Papierkorb.
func deleteGroup(files []File) {
	list := paths(files)
	if noBin(list[0]) && openDialog("Endgültig löschen", "Auf diesem Laufwerk gibt es keinen Papierkorb. Die 3MF und ihre GCODE-Dateien werden endgültig gelöscht.",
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
