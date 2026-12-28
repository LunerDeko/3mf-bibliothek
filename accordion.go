// Seitenleiste: Es ist immer nur ein Zweig des Ordnerbaums aufgeklappt.
package main

// accordion klappt rel auf oder zu. Offen bleiben nur die Ordner darüber (und rel selbst).
func accordion(rel string, open bool) map[string]bool {
	next := map[string]bool{}
	if rel == "" { // "Alle Dateien"
		return next
	}
	for p := parentOf(rel); p != ""; p = parentOf(p) {
		next[p] = true
	}
	if open {
		next[rel] = true
	}
	return next
}
