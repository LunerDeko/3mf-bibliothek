// Gespeicherte Mischrezepte des Mischers (mischungen.json).
package main

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
)

type RecipePart struct {
	Hex      string `json:"hex"`
	Name     string `json:"name,omitempty"`
	Material string `json:"material,omitempty"`
	Percent  int    `json:"percent"`
}

type Recipe struct {
	Name  string       `json:"name"`
	Parts []RecipePart `json:"parts"`
}

func (r Recipe) color() (string, bool) {
	var hexes []string
	var shares []int
	for _, p := range r.Parts {
		hexes, shares = append(hexes, p.Hex), append(shares, p.Percent)
	}
	return mixColor(hexes, shares)
}

func recipeIndex(list []Recipe, name string) int {
	return slices.IndexFunc(list, func(r Recipe) bool { return strings.EqualFold(r.Name, name) })
}

// putRecipe ersetzt das Rezept gleichen Namens oder stellt es vorn an.
func putRecipe(list []Recipe, r Recipe) []Recipe {
	if i := recipeIndex(list, r.Name); i >= 0 {
		list[i] = r
		return list
	}
	return slices.Insert(list, 0, r)
}

// shares rechnet die Prozente: used = belegte Plätze, typed = Eingaben. Der
// letzte belegte Platz bekommt den Rest. ok: alle Anteile größer als 0.
func shares(used [3]bool, typed [3]int) (out [3]int, ok bool) {
	last := -1
	for i, u := range used {
		if u {
			last = i
		}
	}
	rest, n := 100, 0
	ok = true
	for i, u := range used {
		if !u {
			continue
		}
		n++
		if i != last {
			out[i] = typed[i]
			rest -= typed[i]
			ok = ok && typed[i] > 0
		}
	}
	if last >= 0 {
		out[last] = max(0, rest)
	}
	return out, ok && n >= 2 && rest > 0
}

func loadRecipes(path string) ([]Recipe, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var list []Recipe
	err = json.Unmarshal(data, &list)
	return list, err
}

func saveRecipes(path string, list []Recipe) error {
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".neu", data, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".neu", path)
}
