package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestStockPutMergesAndMovesBarcodes(t *testing.T) {
	var s Stock
	a := Spool{Brand: "Sunlu", Material: "PLA", Color: "Black", Hex: "#000000", Diameter: 1.75, Weight: 1000, Count: 2, Barcodes: []string{"111"}}
	id := s.put(a)
	a.Count, a.Barcodes = 3, []string{"222"}
	if got := s.put(a); got != id || len(s.Spools) != 1 || s.Spools[0].Count != 5 || len(s.Spools[0].Barcodes) != 2 {
		t.Fatalf("nicht zusammengefasst: %+v", s.Spools)
	}
	other := s.put(Spool{Brand: "Eigene", Material: "TPU", Hex: "#FF0000", Barcodes: []string{"111"}})
	if s.byBarcode("111") != s.index(other) || len(s.brands()) != 4 {
		t.Fatalf("Barcode oder Marke falsch: %+v", s)
	}
	s.add(id, -100)
	if s.Spools[0].Count != 0 {
		t.Fatal("Anzahl darf nicht negativ werden")
	}
}

func TestStockSaveLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "filament.json")
	if s, err := loadStock(path); err != nil || len(s.Spools) != 0 {
		t.Fatal("fehlende Datei ist ein leerer Bestand", err)
	}
	var s Stock
	s.put(Spool{Brand: "Sunlu", Material: "PLA", Count: 1})
	for range 2 { // auch über eine vorhandene Datei
		if err := saveStock(path, s); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := loadStock(path); err != nil || len(got.Spools) != 1 {
		t.Fatal(got, err)
	}
	os.WriteFile(path, []byte("{kaputt"), 0o600)
	if _, err := loadStock(path); err == nil {
		t.Fatal("defekte Datei muss gemeldet werden")
	}
}

func TestFilterSpools(t *testing.T) {
	list := []Spool{{ID: 1, Brand: "Sunlu", Material: "PLA", Count: 0}, {ID: 2, Brand: "Bambu Lab", Material: "PETG", Count: 1}, {ID: 3, Brand: "Bambu Lab", Material: "PLA", Count: 5, Note: "Schublade"}}
	check := func(f spoolFilter, want ...int) {
		t.Helper()
		var got []int
		for _, e := range filterSpools(list, f, 1) {
			got = append(got, e.ID)
		}
		if len(got) != len(want) {
			t.Fatalf("%+v: %v statt %v", f, got, want)
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("%+v: %v statt %v", f, got, want)
			}
		}
	}
	check(spoolFilter{}, 2, 3, 1)
	check(spoolFilter{Material: "PLA", Order: orderCount}, 1, 3)
	check(spoolFilter{State: stockLow}, 2)
	check(spoolFilter{State: stockEmpty}, 1)
	check(spoolFilter{Term: "schub"}, 3)
}

func TestReadNeedsAndMatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.3mf")
	write := func(files map[string]string) {
		f, _ := os.Create(path)
		z := zip.NewWriter(f)
		for name, content := range files {
			w, _ := z.Create(name)
			w.Write([]byte(content))
		}
		z.Close()
		f.Close()
	}
	project := `{"filament_colour":["#FFFFFF","#000000FF","#FFFFFF"],"filament_type":["PLA","PETG","PLA"]}`
	write(map[string]string{"Metadata/project_settings.config": project})
	if n := readNeeds(path); len(n) != 2 || n[1].Hex != "#000000" || n[1].Material != "PETG" {
		t.Fatalf("%+v", n)
	}
	write(map[string]string{"Metadata/project_settings.config": project,
		"Metadata/slice_info.config": `<config><plate><filament id="1" type="PLA" color="#C12E1F" used_g="3.5"/></plate><plate><filament id="1" type="PLA" color="#C12E1F" used_g="1"/></plate></config>`})
	n := readNeeds(path)
	if len(n) != 1 || n[0].Grams != 4.5 {
		t.Fatalf("%+v", n)
	}
	spools := []Spool{{Material: "PLA", Color: "Rot", Hex: "#BC2726", Count: 2}, {Material: "PETG", Color: "Rot", Hex: "#C12E1F", Count: 9}}
	if m := matchNeed(spools, n[0]); m.State != matchHave || m.Rolls != 2 {
		t.Fatalf("%+v", m)
	}
	spools[0].Count = 0
	if m := matchNeed(spools, n[0]); m.State != matchEmpty {
		t.Fatalf("%+v", m)
	}
	if m := matchNeed(spools, Need{Material: "PLA", Hex: "#0000FF"}); m.State != matchMissing {
		t.Fatalf("%+v", m)
	}
}

func TestManufacturerColors(t *testing.T) {
	for brand, byMaterial := range manufacturerColors {
		for material, list := range byMaterial {
			for _, s := range list {
				for _, c := range s.Colors {
					if _, ok := cleanHex(c.Hex); !ok || c.Name == "" {
						t.Fatal(brand, material, s.Name, c)
					}
				}
			}
		}
	}
}

func TestPanelKeepsCardInPlace(t *testing.T) {
	for n := 1; n <= 5; n++ {
		for p := range 12 {
			used := map[int]bool{slotOfPanel(p, n): true}
			for i := range 12 {
				s := slotOfCard(i, p, n)
				if used[s] || s < 0 || s > 12 {
					t.Fatal("Platz doppelt", n, p, i, s)
				}
				used[s] = true
			}
			if slotOfCard(p, p, n) != p {
				t.Fatal("angeklickte Kachel verrückt", n, p)
			}
			if n > 1 && slotOfPanel(p, n)/n != p/n {
				t.Fatal("Anzeige nicht in derselben Zeile", n, p)
			}
		}
	}
}
