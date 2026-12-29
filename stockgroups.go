// Filament-Liste nach Material und Sorte gliedern, wie in der Handy-App.
package main

import (
	"cmp"
	"slices"
)

// stockRow ist eine Überschrift (spool < 0) oder eine Zeile der Liste.
type stockRow struct {
	title       string
	key         string // zum Einklappen: "PLA" oder "PLA/Basic"
	closed      bool
	main        bool // Material-Überschrift, sonst Sorte
	rolls       int
	grams       int
	spool       int // Platz in der sortierten Liste
	top, height int // Lage in der Liste, unskaliert
}

const (
	rowMain  = 40
	rowSub   = 30
	rowSpool = 56
)

// groupKeys: unter welchen Überschriften ein Eintrag steht.
func groupKeys(e Spool) (main, sub string) {
	name := e.Series
	if name == "" {
		name = "Ohne Sorte"
	}
	return e.Material, e.Material + "/" + name
}

// groupSpools sortiert nach Material und Sorte (die gewählte Sortierung gilt
// innerhalb der Gruppen) und setzt die Überschriften dazwischen. Was unter einer
// eingeklappten Überschrift steht, bekommt keine Zeile, zählt aber mit.
func groupSpools(list []Spool, closed []string) ([]Spool, []stockRow) {
	rank := func(order []string, s string) int {
		if i := slices.Index(order, s); i >= 0 {
			return i
		}
		return len(order)
	}
	series := func(e Spool) int {
		if e.Series == "" {
			return 1000 // ohne Sorte zuletzt
		}
		return rank(presetSeries[e.Material], e.Series)
	}
	sorted := slices.Clone(list)
	slices.SortStableFunc(sorted, func(a, b Spool) int {
		return cmp.Or(cmp.Compare(rank(materials, a.Material), rank(materials, b.Material)), cmp.Compare(a.Material, b.Material),
			cmp.Compare(series(a), series(b)), cmp.Compare(a.Series, b.Series))
	})

	var rows []stockRow
	y, material, sub := 0, -1, -1
	add := func(r stockRow) int {
		r.top = y
		y += r.height
		rows = append(rows, r)
		return len(rows) - 1
	}
	for i, e := range sorted {
		mainKey, subKey := groupKeys(e)
		if material < 0 || rows[material].title != e.Material {
			material, sub = add(stockRow{title: e.Material, key: mainKey, closed: slices.Contains(closed, mainKey),
				main: true, spool: -1, height: rowMain}), -1
		}
		folded := rows[material].closed
		name := e.Series
		if name == "" {
			name = "Ohne Sorte"
		}
		// Gibt es beim Material gar keine Sorten, reicht seine Überschrift.
		if !folded && ((sub < 0 && e.Series != "") || (sub >= 0 && rows[sub].title != name)) {
			sub = add(stockRow{title: name, key: subKey, closed: slices.Contains(closed, subKey), spool: -1, height: rowSub})
		}
		for _, head := range []int{material, sub} {
			if head >= 0 && (rows[head].main || !folded) {
				rows[head].rolls += e.Count
				rows[head].grams += e.grams()
			}
		}
		if !folded && (sub < 0 || !rows[sub].closed) {
			add(stockRow{spool: i, height: rowSpool})
		}
	}
	return sorted, rows
}

// flatRows: eine Zeile je Eintrag ohne Überschriften, für „Zuletzt hinzugefügt“.
func flatRows(list []Spool) []stockRow {
	rows := make([]stockRow, len(list))
	for i := range list {
		rows[i] = stockRow{spool: i, top: i * rowSpool, height: rowSpool}
	}
	return rows
}

func rowsHeight(rows []stockRow) int {
	if len(rows) == 0 {
		return 0
	}
	last := rows[len(rows)-1]
	return last.top + last.height
}
