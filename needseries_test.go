package main

import "testing"

func TestSeriesOfPreset(t *testing.T) {
	for _, c := range [][3]string{
		{"Bambu PLA Matte @BBL H3C", "PLA", "Matte"}, {"Bambu PLA Basic @BBL A1", "PLA", "Basic"},
		{"Bambu PLA Silk+ @BBL X1C", "PLA", "Silk+"}, {"Bambu PETG HF @BBL P1S", "PETG", "HF"},
		{"Bambu TPU 95A HF @BBL H2D", "TPU", "95A HF"}, {"Generic TPU 75A", "TPU", "75A"},
		{"Bambu TPU for AMS @BBL A1", "TPU", "for AMS"}, {"Generic PLA @BBL A1", "PLA", ""},
		{"Bambu PLA-CF @BBL X1C", "PLA-CF", ""}, {"SUNLU PLA Matte - Kopie", "PLA", "Matte"},
	} {
		if got := seriesOfPreset(c[0], c[1]); got != c[2] {
			t.Error(c[0], "->", got, "statt", c[2])
		}
	}
}

func TestMatchSeries(t *testing.T) {
	list := []Spool{
		{Material: "PLA", Series: "Basic", Color: "Light Gray", Hex: "#D1D3D5", Count: 1, Weight: 1000, Rest: 1000, Diameter: 1.75},
		{Material: "PLA", Series: "Matte", Color: "Ash Gray", Hex: "#9B9EA0", Count: 1, Weight: 1000, Rest: 1000, Diameter: 1.75},
	}
	n := Need{Material: "PLA", Hex: "#D1D3D5", Series: "Matte", Diameter: 1.75}
	if m := matchNeed(list, n); m.State != matchSimilar || m.Other != "Basic" || m.Name != "Light Gray" {
		t.Fatal("andere Sorte", m)
	}
	n.Series = "Basic"
	if m := matchNeed(list, n); m.State != matchHave || m.Other != "" {
		t.Fatal("gleiche Sorte", m)
	}
	n.Diameter = 2.85
	if m := matchNeed(list, n); m.State != matchMissing {
		t.Fatal("Durchmesser", m)
	}
}
