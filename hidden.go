// Ausgeblendete Ordner: fehlen in der Gesamtansicht, bleiben in der Seitenleiste.
package main

import "slices"

// hiddenBy liefert den ausgeblendeten Ordner, der sub verdeckt.
func hiddenBy(sub string, hidden []string) (string, bool) {
	for _, h := range hidden {
		if h != "" && inFolder(sub, h) {
			return h, true
		}
	}
	return "", false
}

// visibleIn: Wird eine Datei aus sub angezeigt, wenn selected gewählt ist?
// Einen ausgeblendeten Ordner sieht man nur, wenn man ihn direkt anklickt.
func visibleIn(sub, selected string, hidden []string) bool {
	if !inFolder(sub, selected) {
		return false
	}
	for _, h := range hidden {
		if h != "" && inFolder(sub, h) && (selected == "" || !inFolder(selected, h)) {
			return false
		}
	}
	return true
}

func toggleHidden(hidden []string, rel string) []string {
	if i := slices.Index(hidden, rel); i >= 0 {
		return slices.Delete(hidden, i, i+1)
	}
	return append(hidden, rel)
}
