// Lagerorte verlegen und bearbeiten.
package main

import "fmt"

func placeText(p string) string {
	if p == "" {
		return "Kein Ort"
	}
	return p
}

// movedSpools speichert und meldet, wohin verlegt wurde.
func movedSpools(n, id int, place string) {
	stockMarked, stockMessage = id, "✓ "+rolls(n)+" → "+placeText(place)
	revealSpool(id)
	storeSpools()
	refreshSpools()
}

func placeItems(pick func(place string)) (list []menuItem) {
	for _, p := range append(stock.places(), "") {
		list = append(list, menuItem{label: placeText(p), action: func() { pick(p) }})
	}
	return list
}

// moveItems: das Untermenü „Verlegen“ eines Eintrags.
func moveItems(e Spool) []menuItem {
	to := func(n int) []menuItem {
		return placeItems(func(p string) { movedSpools(n, stock.move(e.ID, n, p), p) })
	}
	if e.Count > 1 {
		return []menuItem{{label: "Eine Rolle", sub: to(1)}, {label: fmt.Sprintf("Alle %d Rollen", e.Count), sub: to(e.Count)}}
	}
	return to(1)
}

func moveChecked() {
	list := checkedShown()
	if len(list) == 0 {
		return
	}
	popup(placeItems(func(p string) {
		total, last := 0, 0
		for _, e := range list {
			if stock.index(e.ID) >= 0 {
				last = stock.move(e.ID, max(1, e.Count), p)
				total += e.Count
			}
		}
		setStockSelecting(false)
		movedSpools(total, last, p)
	}))
}

func editPlaces() {
	saved := func() {
		if stockView.Place != noPlace && !containsFold(stock.places(), stockView.Place) {
			stockView.Place = ""
		}
		storeSpools()
		refreshSpools()
	}
	list := []menuItem{{label: "Neuer Ort …", action: func() {
		if name, ok := promptText("Neuer Lagerort", "Name des Ortes:", ""); ok {
			if stock.addPlace(name) {
				saved()
			} else {
				notice("Lagerort", "Bitte einen Namen eingeben, den es noch nicht gibt.")
			}
		}
	}}, {}}
	for _, p := range stock.places() {
		list = append(list, menuItem{label: p, sub: []menuItem{
			{label: "Umbenennen …", action: func() {
				if name, ok := promptText("Lagerort umbenennen", "Neuer Name für „"+p+"“:", p); ok && name != p {
					if stock.renamePlace(p, name) {
						if stockView.Place == p {
							stockView.Place = name
						}
						saved()
					} else {
						notice("Lagerort", "Diesen Namen gibt es schon oder er ist leer.")
					}
				}
			}},
			{label: "Löschen …", action: func() {
				if openDialog("Lagerort löschen", "„"+p+"“ löschen? Die Rollen dort bleiben im Bestand und haben dann keinen Ort.",
					"Löschen", "Abbrechen", "", true, true) == 1 && stock.deletePlace(p) {
					saved()
				}
			}},
		}})
	}
	popup(list)
}
