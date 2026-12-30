// "Mehrere auswählen" in der Filament-Bibliothek: ankreuzen und gemeinsam löschen.
package main

import (
	"fmt"
	"strings"
)

var (
	stockSelecting bool
	stockChecked   = map[int]bool{} // Nummern der angekreuzten Einträge
)

func setStockSelecting(on bool) {
	stockSelecting = on
	clear(stockChecked)
	if on {
		setFocus.Call(window) // damit Entf und Esc hier ankommen
	} else {
		focusBarcode()
	}
	repaint()
}

// stockPickButton: Startknopf unter der Sortierung; im Auswahlmodus die Leiste.
func stockPickButton() rect {
	l := sideWidth() + px(16)
	return rc(l, px(58), l+px(170), px(88))
}

// stockBar: 0 alle bzw. keine, 1 löschen, 2 abbrechen, 3 verlegen.
func stockBar(i int) rect {
	widths := []int{150, 110, 100, 110}
	l := sideWidth() + px(16) + px(144)
	for _, w := range widths[:i] {
		l += px(w + 8)
	}
	return rc(l, px(58), l+px(widths[i]), px(88))
}

// checkedShown: nur was angekreuzt UND gerade zu sehen ist, wird gelöscht.
func checkedShown() (out []Spool) {
	for _, e := range spoolList {
		if stockChecked[e.ID] {
			out = append(out, e)
		}
	}
	return out
}

func drawStockBar(dc uintptr) {
	n := len(checkedShown())
	label := fmt.Sprintf("%d ausgewählt", n)
	if n == 0 {
		label = "Anklicken"
	}
	l := sideWidth() + px(16)
	text(dc, label, rc(l, px(58), l+px(140), px(88)), fontBold, on(theme[cBack]), leftLine)
	all := "Alle auswählen"
	if n > 0 && n == len(spoolList) {
		all = "Keine auswählen"
	}
	greyButton(dc, stockBar(0), all, fontBold)
	if n > 0 {
		hoverFill(dc, stockBar(1), theme[cDelete])
		text(dc, "Löschen", stockBar(1), fontBold, on(theme[cDelete]), centered)
	} else {
		roundBox(dc, stockBar(1), col(cCard), smallRadius())
		text(dc, "Löschen", stockBar(1), font, muted(), centered)
	}
	greyButton(dc, stockBar(2), "Abbrechen", fontBold)
	if n > 0 {
		greyButton(dc, stockBar(3), "Verlegen ▾", fontBold)
	} else {
		roundBox(dc, stockBar(3), col(cCard), smallRadius())
		text(dc, "Verlegen ▾", stockBar(3), font, muted(), centered)
	}
}

// groupIDs: die Einträge unter einer Überschrift, auch wenn sie eingeklappt ist.
func groupIDs(key string) (ids []int) {
	for _, e := range spoolList {
		if main, sub := groupKeys(e); key == main || key == sub {
			ids = append(ids, e.ID)
		}
	}
	return ids
}

// clickStockSelect: Klicks rechts der Seitenleiste im Auswahlmodus.
func clickStockSelect(x, y int) {
	switch {
	case inside(x, y, stockBar(0)):
		on := len(checkedShown()) < len(spoolList)
		clear(stockChecked)
		for _, e := range spoolList {
			stockChecked[e.ID] = on
		}
	case inside(x, y, stockBar(1)):
		deleteChecked()
	case inside(x, y, stockBar(2)):
		setStockSelecting(false)
		return
	case inside(x, y, stockBar(3)):
		moveChecked()
		return
	case y >= px(stockHeader):
		for _, row := range listRows {
			if !inside(x, y, listRect(row.top, row.height)) {
				continue
			}
			if row.spool >= 0 {
				id := spoolList[row.spool].ID
				stockChecked[id] = !stockChecked[id]
				break
			}
			if inside(x, y, foldArea(listRect(row.top, row.height))) {
				toggleGroup(row.key)
				return
			}
			// Überschrift: die ganze Gruppe an- oder abwählen.
			ids, on := groupIDs(row.key), false
			for _, id := range ids {
				on = on || !stockChecked[id]
			}
			for _, id := range ids {
				stockChecked[id] = on
			}
			break
		}
	}
	repaint()
}

func deleteChecked() {
	list := checkedShown()
	if len(list) == 0 {
		return
	}
	var names []string
	total := 0
	for i, e := range list {
		total += e.Count
		if i < 8 {
			names = append(names, "• "+e.label())
		}
	}
	if len(list) > 8 {
		names = append(names, fmt.Sprintf("… und %d weitere", len(list)-8))
	}
	entries := fmt.Sprintf("%d Einträge", len(list))
	if len(list) == 1 {
		entries = "1 Eintrag"
	}
	if openDialog("Filamente löschen", entries+" ("+rolls(total)+") aus der Liste löschen?\n\n"+strings.Join(names, "\n"),
		"Löschen", "Abbrechen", "", true, true) != 1 {
		return
	}
	if err := saveStock(stockPath()+".vor-loeschen", stock); err != nil {
		alert("Der Bestand konnte vorher nicht gesichert werden: " + err.Error())
		return
	}
	for _, e := range list {
		stock.delete(e.ID)
	}
	storeSpools()
	setStockSelecting(false)
	stockMarked, stockMessage = 0, "✓ "+entries+" gelöscht"
	refreshSpools()
}
