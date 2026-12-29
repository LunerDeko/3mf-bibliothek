// Verlauf für Zurück und Vor (Daumentasten der Maus, Alt+Pfeile).
package main

// navPlace ist eine Ansicht: Filament, ein API-Bereich oder ein Ordner.
type navPlace struct {
	Filament, Shop bool
	API, Folder    string
}

type navEntry struct {
	navPlace
	Scroll int // wie weit dort gescrollt war
}

type navHistory struct {
	list []navEntry
	at   int
}

const navLimit = 100

// visit merkt sich die aktuelle Ansicht. Eine neue Ansicht verwirft, was "Vor"
// noch erreicht hätte.
func (h *navHistory) visit(p navPlace, scroll int) {
	if len(h.list) > 0 && h.list[h.at].navPlace == p {
		h.list[h.at].Scroll = scroll
		return
	}
	if len(h.list) > 0 {
		h.list = h.list[:h.at+1]
	}
	h.list = append(h.list, navEntry{p, scroll})
	if len(h.list) > navLimit {
		h.list = h.list[len(h.list)-navLimit:]
	}
	h.at = len(h.list) - 1
}

// step geht zurück (-1) oder vor (+1) und überspringt, was es nicht mehr gibt.
func (h *navHistory) step(dir int, exists func(navPlace) bool) (navEntry, bool) {
	for i := h.at + dir; i >= 0 && i < len(h.list); i += dir {
		if h.list[i].navPlace != h.list[h.at].navPlace && exists(h.list[i].navPlace) {
			h.at = i
			return h.list[i], true
		}
	}
	return navEntry{}, false
}
