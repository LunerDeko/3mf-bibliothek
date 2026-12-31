package main

import "testing"

func TestColorGroups(t *testing.T) {
	seen := map[int]int{}
	for _, g := range colorCategories {
		for _, c := range g.colors {
			seen[c]++
		}
	}
	for i := range colorCount {
		if seen[i] != 1 {
			t.Errorf("%s: %d mal eingeordnet", colorInfo[i].label, seen[i])
		}
	}
	open := make([]bool, len(colorCategories))
	if n := len(colorItems(-1, open, []int{0})); n != len(colorCategories) {
		t.Error("zugeklappt nur Überschriften", n)
	}
	open[slicerGroup] = true
	if n := len(colorItems(-1, open, []int{0, 2})); n != len(colorCategories)+2 {
		t.Error("Slicer aufgeklappt", n)
	}
	d := themeColors(map[string]string{"knopf": "#123456"})
	if d[cBadge3MF] != 0x123456 || d[cBadgeSTL] != d[cExternal] {
		t.Error("neue Kennzeichen folgen den bisherigen Farben")
	}
}
