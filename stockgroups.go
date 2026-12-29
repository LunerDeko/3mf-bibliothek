// Filament-Liste nach Material und Sorte gliedern, wie in der Handy-App.
package main

import (
	"cmp"
	"slices"
)

// stockRow ist eine Überschrift (spool < 0) oder eine Zeile der Liste.
type stockRow struct {
	title       string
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

// groupSpools sortiert nach Material und Sorte (die gewählte Sortierung gilt
// innerhalb der Gruppen) und setzt die Überschriften dazwischen.
func groupSpools(list []Spool) ([]Spool, []stockRow) {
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
		if material < 0 || rows[material].title != e.Material {
			material, sub = add(stockRow{title: e.Material, main: true, spool: -1, height: rowMain}), -1
		}
		name := e.Series
		if name == "" {
			name = "Ohne Sorte"
		}
		// Gibt es beim Material gar keine Sorten, reicht seine Überschrift.
		if (sub < 0 && e.Series != "") || (sub >= 0 && rows[sub].title != name) {
			sub = add(stockRow{title: name, spool: -1, height: rowSub})
		}
		for _, head := range []int{material, sub} {
			if head >= 0 {
				rows[head].rolls += e.Count
				rows[head].grams += e.grams()
			}
		}
		add(stockRow{spool: i, height: rowSpool})
	}
	return sorted, rows
}

func rowsHeight(rows []stockRow) int {
	if len(rows) == 0 {
		return 0
	}
	last := rows[len(rows)-1]
	return last.top + last.height
}
