// Einstellungen → Farben: die Kategorien und ihre Farben.
package main

var colorCategories = []struct {
	name   string
	colors []int
}{
	{"Oberfläche", []int{cBack, cSide, cHidden, cCard, cPreview, cText}},
	{"Bedienung", []int{cAccent, cSelect, cHover, cDelete}},
	{"Dateien", []int{cBadge3MF, cGcode, cBadgeSTL, cStep, cSTL}},
	{"Filament-Hinweise", []int{cOk, cSimilar, cLow, cMissing, cOpen, cBarGreen, cBarYellow, cBarOrange, cRestLow}},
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

// colorItems: die Farben einer Kategorie.
func colorItems(group int, slicers []int) (list []colorItem) {
	for _, c := range colorCategories[group].colors {
		list = append(list, colorItem{-1, c, -1})
	}
	if group == slicerGroup {
		for _, s := range slicers {
			list = append(list, colorItem{-1, -1, s})
		}
	}
	return
}
