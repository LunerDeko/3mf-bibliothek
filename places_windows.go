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
	return fmt.Sprintf("   ⚠ %d Rollen auf %d Plätzen", stock.held(place), stock.capacity(place))
}

// placeCount: "3" oder mit Plätzen "3/4".
func placeCount(place string) string {
	if slots := stock.capacity(place); slots > 0 {
		return fmt.Sprintf("%d/%d", stock.held(place), slots)
	}
	return fmt.Sprint(stock.held(place))
}

func placesChanged() {
	stock.tidy()
	if p := stockView.Place; p != noPlace && p != filterPrinters && p != filterStores && !containsFold(stock.places(), p) {
		stockView.Place = ""
	}
	storeSpools()
	refreshSpools()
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

// sizeItems: die Zahl der Plätze einer Einheit.
func sizeItems(current int, pick func(n int)) (list []menuItem) {
	for _, n := range []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 16} {
		label := fmt.Sprintf("%d Plätze", n)
		if n == 1 {
			label = "1 Platz"
		}
		if n == current {
			label += "  ✓"
		}
		list = append(list, menuItem{label: label, action: func() { pick(n) }})
	}
	return list
}

func unitItems(p string) []menuItem {
	return sizeItems(0, func(n int) {
		stock.addUnit(p, n)
		placesChanged()
	})
}

// unitMenu: Plätze und Anordnung der Einheit k.
func unitMenu(p string, k int) []menuItem {
	u := stock.info(p).Units[k]
	list := []menuItem{{label: "Plätze", sub: sizeItems(u.Slots, func(n int) {
		stock.setUnit(p, k, n)
		stock.fillSlots(p)
		placesChanged()
	})}}
	if u.Slots != 7 && u.Slots != 9 {
		for i, name := range []string{"Vierer nebeneinander (1×4)", "Vierer im Quadrat (2×2)"} {
			if u.Square == (i == 1) {
				name += "  ✓"
			}
			list = append(list, menuItem{label: name, action: func() {
				info := stock.info(p)
				info.Units[k].Square = i == 1
				stock.setInfo(p, info)
				placesChanged()
			}})
		}
	}
	var targets []menuItem
	for _, o := range stock.printers() {
		if o != p {
			targets = append(targets, menuItem{label: o, action: func() {
				stock.moveUnit(p, k, o)
				placesChanged()
			}})
		}
	}
	if len(targets) > 0 {
		list = append(list, menuItem{label: "Verschieben nach", sub: targets})
	}
	return append(list, menuItem{}, menuItem{label: "Einheit entfernen", action: func() {
		stock.setUnit(p, k, 0)
		placesChanged()
	}})
}

// placeMenu: alles zu einem Drucker oder Lagerort.
func placeMenu(p string) (list []menuItem) {
	if stock.isPrinter(p) {
		list = append(list, menuItem{label: "Einheit hinzufügen", sub: unitItems(p)})
		for k, u := range stock.info(p).Units {
			list = append(list, menuItem{label: fmt.Sprintf("Einheit %c (%d)", 'A'+k%26, u.Slots), sub: unitMenu(p, k)})
		}
		var others []menuItem
		for _, o := range stock.places() {
			if o != p {
				others = append(others, menuItem{label: o, action: func() {
					stock.adoptUnit(p, o)
					placesChanged()
				}})
			}
		}
		list = append(list, menuItem{label: "Ort als Einheit übernehmen", sub: others}, menuItem{},
			menuItem{label: "Ins Lager (kein Drucker)", action: func() {
				stock.setInfo(p, PlaceInfo{Kind: kindStore})
				placesChanged()
			}})
	} else {
		list = append(list, menuItem{label: "Als Drucker führen", action: func() {
			n := stock.capacity(p)
			if n <= 0 {
				n = 4
			}
			stock.setInfo(p, PlaceInfo{Kind: kindPrinter, Units: []Unit{{Slots: n}}})
			stock.fillSlots(p)
			placesChanged()
		}}, menuItem{label: "Plätze für Rollen", sub: slotItems(p)})
	}
	return append(list, menuItem{},
		menuItem{label: "QR-Code drucken …", action: func() { printPlaceCodes(p) }},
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
	stock.fillSlots(place)
	stockMarked, stockMessage = id, "✓ "+rolls(n)+" → "+placeText(place)+fullHint(place)
	revealSpool(id)
	storeSpools()
	refreshSpools()
}

func placeItems(pick func(place string)) (list []menuItem) {
	for _, p := range append(stock.places(), "") {
		label := placeText(p)
		if p != "" && stock.capacity(p) > 0 {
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
	list := []menuItem{{label: "Neuer Drucker …", action: func() { newPlaceDialog(true) }},
		{label: "Neuer Lagerplatz …", action: func() { newPlaceDialog(false) }},
		{label: "Alle QR-Codes drucken …", action: func() { printPlaceCodes(stock.places()...) }}, {}}
	for _, p := range append(stock.printers(), stock.stores()...) {
		list = append(list, menuItem{label: p, sub: placeMenu(p)})
	}
	popup(list)
}

func newPlaceDialog(printer bool) {
	title, hint := "Neuer Lagerplatz", "Name, z. B. „Kiste 6“:"
	if printer {
		title, hint = "Neuer Drucker", "Name, z. B. „H3C“ oder „Snapmaker U1“:"
	}
	name, ok := promptText(title, hint, "")
	if !ok {
		return
	}
	if !stock.addPlace(name) {
		notice("Lagerort", "Bitte einen Namen eingeben, den es noch nicht gibt.")
		return
	}
	name = strings.TrimSpace(name)
	kind := kindStore
	if printer {
		kind = kindPrinter
		sidePlaces = "drucker"
	}
	stock.setInfo(name, PlaceInfo{Kind: kind})
	placesChanged()
	if printer {
		popup(unitItems(name)) // gleich nach den Plätzen fragen
	}
}
