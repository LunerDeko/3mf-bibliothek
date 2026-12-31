// Einstellungen → Farben: die Kategorien und ihre Farben.
package main

var colorCategories = []struct {
	name   string
	colors []int
}{
	{"Oberfläche", []int{cBack, cSide, cHidden, cCard, cPreview, cText}},
	{"Bedienung", []int{cAccent, cSelect, cHover, cDelete}},
	{"Dateien", []int{cBadge3MF, cGcode, cBadgeSTL, cStep, cSTL}},
	{"Filament-Hinweise", []int{cOk, cSimilar, cLow, cMissing, cOpen, cRestLow}},
	{"API", []int{cExternal, cForeign}},
	{"Slicer", nil}, // die Farben der gewählten Slicer
}

const slicerGroup = 5

// appColors: alles außer den Farben der API-Bereiche.
var appColors = func() (list []int) {
	for _, g := range colorCategories[:4] {
		list = append(list, g.colors...)
	}
	return
}()

// colorItem ist eine Zeile der Farbliste: Überschrift, Farbe oder Slicer.
type colorItem struct{ head, color, slicer int }

// colorItems: die Zeilen einer Kategorie; group -1 zeigt alle mit Überschriften,
// die nur aufgeklappt ihre Farben haben.
func colorItems(group int, open []bool, slicers []int) (list []colorItem) {
	for g := range colorCategories {
		if group >= 0 && g != group {
			continue
		}
		if group < 0 {
			list = append(list, colorItem{g, -1, -1})
			if !open[g] {
				continue
			}
		}
		for _, c := range colorCategories[g].colors {
			list = append(list, colorItem{-1, c, -1})
		}
		if g == slicerGroup {
			for _, s := range slicers {
				list = append(list, colorItem{-1, -1, s})
			}
		}
	}
	return
}
