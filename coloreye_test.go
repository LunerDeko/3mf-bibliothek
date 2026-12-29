package main

import "testing"

func TestEyeColors(t *testing.T) {
	eyeColors = true
	defer func() { eyeColors = false }()
	list := []Spool{{Material: "PLA", Series: "Basic", Color: "Indigo Purple", Hex: "#482960", Count: 1}}
	need := Need{Material: "PLA", Hex: "#43403D"}
	if m := matchColor(list, need); m.State != matchMissing {
		t.Fatalf("Lila für Grau: %+v", m)
	}
	list = append(list, Spool{Material: "PLA", Series: "Basic", Color: "Dark Gray", Hex: "#545454", Count: 1})
	if m := matchColor(list, need); m.Name != "Dark Gray" || m.Series != "Basic" {
		t.Fatalf("%+v", m)
	}
	// Braun nicht für Grau, das hellere Nardo Gray schon.
	list = []Spool{{Material: "PLA", Series: "Matte", Color: "Dark Brown", Hex: "#7D6556", Count: 1},
		{Material: "PLA", Series: "Matte", Color: "Nardo Gray", Hex: "#757575", Count: 1}}
	if m := matchColor(list, need); m.Name != "Nardo Gray" {
		t.Fatalf("%+v", m)
	}
	// Hellblau nicht durch Hellgrau, Silber aber durch Grau.
	if d := eyeDistance("#B8CDE9", "#D1D3D5"); d <= eyeSimilar {
		t.Fatal(d)
	}
	if d := eyeDistance("#A6A9AA", "#8E9089"); d > eyeSimilar {
		t.Fatal(d)
	}
}
