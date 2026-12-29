package main

import (
	"path/filepath"
	"testing"
)

func TestMixer(t *testing.T) {
	// Werte aus Bambu Studio 2.9 (PeggyPalette).
	if c, ok := mixColor([]string{"#56B7E6", "#DE4343", "#61C680"}, []int{33, 33, 34}); !ok || c != "#8E867B" {
		t.Fatal(c)
	}
	if s, ok := shares([3]bool{true, true, false}, [3]int{75, 0, 0}); !ok || s != [3]int{75, 25, 0} {
		t.Fatal(s)
	}
	if s, ok := shares([3]bool{true, true, true}, [3]int{50, 30, 0}); !ok || s != [3]int{50, 30, 20} {
		t.Fatal(s)
	}
	if _, ok := shares([3]bool{true, true, true}, [3]int{70, 30, 0}); ok {
		t.Fatal("kein Rest für die letzte Farbe")
	}
	if _, ok := shares([3]bool{true}, [3]int{50}); ok {
		t.Fatal("eine Farbe ist keine Mischung")
	}

	path := filepath.Join(t.TempDir(), "mischungen.json")
	list := putRecipe(nil, Recipe{Name: "Wiese", Parts: []RecipePart{{Hex: "#000000", Percent: 100}}})
	list = putRecipe(list, Recipe{Name: "Abend"})
	list = putRecipe(list, Recipe{Name: "wiese"})
	if len(list) != 2 || list[0].Name != "Abend" || list[1].Name != "wiese" {
		t.Fatal(list)
	}
	if err := saveRecipes(path, list); err != nil {
		t.Fatal(err)
	}
	if got, err := loadRecipes(path); err != nil || len(got) != 2 {
		t.Fatal(got, err)
	}
}
