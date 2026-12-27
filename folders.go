// Ordnerbaum für das Fenster "Verschieben nach".
package main

import (
	"path/filepath"
	"strings"
)

const mainFolder = "Hauptordner"

// openOnly klappt nur den Weg zu open auf, dazu den Weg zum jetzigen Ordner
// der Datei (current). Alles andere ist zu.
func openOnly(current, open string) map[string]bool {
	expanded := map[string]bool{}
	for _, path := range []string{current, open} {
		for p := path; p != ""; p = parentOf(p) {
			expanded[p] = true
		}
	}
	return expanded
}

// moveRows liefert die Zeilen des Fensters. Ohne Suchbegriff: Hauptordner und
// die aufgeklappten Ordner. Mit Suchbegriff: die Treffer samt ihren
// übergeordneten Ordnern; hit nennt die Treffer selbst.
func moveRows(dirs []string, expanded map[string]bool, term string) (rows []Row, hit map[string]bool) {
	term = strings.ToLower(strings.TrimSpace(term))
	hit = map[string]bool{}
	if term == "" {
		return append([]Row{{Name: mainFolder}}, buildTree(dirs, expanded)...), hit
	}
	keep := map[string]bool{}
	for _, d := range dirs {
		if !strings.Contains(strings.ToLower(filepath.Base(d)), term) {
			continue
		}
		hit[d] = true
		for p := d; p != ""; p = parentOf(p) {
			keep[p] = true
		}
	}
	var list []string
	for _, d := range dirs {
		if keep[d] {
			list = append(list, d)
		}
	}
	if strings.Contains(strings.ToLower(mainFolder), term) {
		rows, hit[""] = []Row{{Name: mainFolder}}, true
	}
	return append(rows, buildTree(list, nil)...), hit
}
