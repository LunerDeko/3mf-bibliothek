// Lagerorte verlegen und bearbeiten.
package main

import (
	"fmt"
	"strings"
)

func placeText(p string) string {
	if p == "" {
		return "Kein Ort"
	}
	return p
}

// fullHint warnt, wenn mehr Rollen an einem Ort liegen, als er Plätze hat.
func fullHint(place string) string {
	if !stock.overfull(place) {
		return ""
	}
	return fmt.Sprintf("   ⚠ %d Rollen auf %d Plätzen", stock.held(place), stock.info(place).Slots)
}

// placeCount: "3" oder mit Plätzen "3/4".
func placeCount(place string) string {
	if slots := stock.info(place).Slots; slots > 0 {
		return fmt.Sprintf("%d/%d", stock.held(place), slots)
	}
	return fmt.Sprint(stock.held(place))
}

var prioNames = []string{"1 – wird zuerst verbraucht", "2", "3", "4", "5 – wird zuletzt verbraucht"}

func placesChanged() {
	if stockView.Place != noPlace && !containsFold(stock.places(), stockView.Place) {
		stockView.Place = ""
	}
	storeSpools()
	refreshSpools()
}

func prioItems(p string) (list []menuItem) {
	for i, name := range prioNames {
		label := "Priorität " + name
		if stock.info(p).Prio == i+1 {
			label += "  ✓"
		}
		list = append(list, menuItem{label: label, action: func() {
			info := stock.info(p)
			info.Prio = i + 1
			stock.setInfo(p, info)
			placesChanged()
		}})
	}
	return list
}

func slotItems(p string) (list []menuItem) {
	for _, n := range []int{0, 1, 2, 3, 4, 5, 6, 8, 12, 16} {
		label := fmt.Sprint(n)
		if n == 0 {
			label = "Ohne Grenze"
		}
		if stock.info(p).Slots == n {
			label += "  ✓"
		}
		list = append(list, menuItem{label: label, action: func() {
			info := stock.info(p)
			info.Slots = n
			stock.setInfo(p, info)
			placesChanged()
		}})
	}
	return list
}

// placeMenu: alles zu einem Lagerort.
func placeMenu(p string) []menuItem {
	list := prioItems(p)
	return append(list, menuItem{},
		menuItem{label: "Plätze für Rollen", sub: slotItems(p)},
		menuItem{},
		menuItem{label: "Umbenennen …", action: func() { renamePlaceDialog(p) }},
		menuItem{label: "Löschen …", action: func() { deletePlaceDialog(p) }})
}

func renamePlaceDialog(p string) {
	name, ok := promptText("Lagerort umbenennen", "Neuer Name für „"+p+"“:", p)
	if !ok || name == p {
		return
	}
	if !stock.renamePlace(p, name) {
		notice("Lagerort", "Diesen Namen gibt es schon oder er ist leer.")
		return
	}
	if stockView.Place == p {
		stockView.Place = strings.TrimSpace(name)
	}
	placesChanged()
}

func deletePlaceDialog(p string) {
	if openDialog("Lagerort löschen", "„"+p+"“ löschen? Die Rollen dort bleiben im Bestand und haben dann keinen Ort.",
		"Löschen", "Abbrechen", "", true, true) == 1 && stock.deletePlace(p) {
		placesChanged()
	}
}

// movedSpools speichert und meldet, wohin verlegt wurde.
func movedSpools(n, id int, place string) {
	stockMarked, stockMessage = id, "✓ "+rolls(n)+" → "+placeText(place)+fullHint(place)
	revealSpool(id)
	storeSpools()
	refreshSpools()
}

func placeItems(pick func(place string)) (list []menuItem) {
	for _, p := range append(stock.places(), "") {
		label := placeText(p)
		if p != "" && stock.info(p).Slots > 0 {
			label += "\t" + placeCount(p)
		}
		list = append(list, menuItem{label: label, action: func() { pick(p) }})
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
	list := []menuItem{{label: "Neuer Ort (Kiste, Drucker, AMS) …", action: newPlaceDialog}, {}}
	for _, p := range stock.places() {
		list = append(list, menuItem{label: p, sub: placeMenu(p)})
	}
	popup(list)
}

func newPlaceDialog() {
	name, ok := promptText("Neuer Lagerort", "Name, z. B. „Snapmaker U1“ oder „Kiste 6“:", "")
	if !ok {
		return
	}
	if !stock.addPlace(name) {
		notice("Lagerort", "Bitte einen Namen eingeben, den es noch nicht gibt.")
		return
	}
	name = strings.TrimSpace(name)
	placesChanged()
	popup(prioItems(name)) // gleich nach der Priorität fragen
}
