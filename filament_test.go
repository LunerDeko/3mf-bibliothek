package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"slices"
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
	list := []Spool{{ID: 1, Brand: "Sunlu", Material: "PLA", Count: 0}, {ID: 2, Brand: "Bambu Lab", Material: "PETG", Count: 1, Weight: 1000, Rest: 1000}, {ID: 3, Brand: "Bambu Lab", Material: "PLA", Count: 5, Note: "Schublade", Weight: 1000, Rest: 1000}}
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
	check(spoolFilter{Order: orderBrand}, 2, 3, 1)
	check(spoolFilter{}, 3, 2, 1)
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

func TestOpenSpoolsStaySeparate(t *testing.T) {
	var s Stock
	full := Spool{Brand: "Bambu Lab", Material: "PLA", Series: "Matte", Color: "Charcoal", Hex: "#000000", Diameter: 1.75, Weight: 1000, Count: 1}
	open := full
	open.Rest = 88
	s.merge(Stock{Spools: []Spool{open, open, full, full}})
	if len(s.Spools) != 3 || rollsOf(s.Spools, full) != 4 {
		t.Fatalf("%+v", s.Spools)
	}
	id := s.Spools[0].ID
	if got := s.add(id, 1); got != s.Spools[2].ID || s.Spools[2].Count != 3 || s.Spools[0].Count != 1 {
		t.Fatalf("volle Rolle gehört zum Stapel: %+v", s.Spools)
	}
	s.add(id, -1)
	s.add(id, 1) // leer und wieder aufgefüllt
	if e := s.Spools[0]; e.Count != 1 || e.open() {
		t.Fatalf("%+v", e)
	}
}

func TestEditOneOfSeveralOpensOnlyIt(t *testing.T) {
	var s Stock
	id := s.put(Spool{Brand: "Sunlu", Material: "PLA", Hex: "#FFFFFF", Weight: 1000, Count: 3, Barcodes: []string{"7"}})
	e := s.Spools[0]
	e.Rest = 400
	if s.put(e) != id || len(s.Spools) != 2 || s.Spools[0].Count != 1 || s.Spools[1].Count != 2 || s.Spools[1].open() {
		t.Fatalf("%+v", s.Spools)
	}
	if s.byBarcode("7") != 0 || s.Spools[0].grams()+s.Spools[1].grams() != 2400 {
		t.Fatalf("%+v", s.Spools)
	}
}

func TestSeriesFilter(t *testing.T) {
	list := []Spool{{ID: 1, Material: "PLA", Series: "Basic"}, {ID: 2, Material: "PLA", Series: "Matte"}, {ID: 3, Material: "PLA", Series: "Silk"}, {ID: 4, Material: "PETG", Series: "Matte"}}
	got := filterSpools(list, spoolFilter{Material: "PLA", Series: "Matte"}, 0)
	if len(got) != 1 || got[0].ID != 2 {
		t.Fatalf("%+v", got)
	}
	if s := seriesOf(list, "PLA"); len(s) != 3 || s[2] != "Silk" {
		t.Fatal(s)
	}
}

func TestLowByGrams(t *testing.T) {
	spool := func(hex string, rest, count int) Spool {
		return Spool{Brand: "Bambu Lab", Material: "PLA", Hex: hex, Weight: 1000, Rest: rest, Count: count}
	}
	list := []Spool{
		spool("#FFFFFF", 883, 1), spool("#FFFFFF", 910, 1),
		spool("#999999", 167, 1), spool("#999999", 10, 1),
		spool("#000000", 1000, 1),
		spool("#FF0000", 1000, 1), spool("#FF0000", 50, 1),
	}
	for i, want := range map[int]bool{0: false, 2: true, 4: true, 5: false} {
		if got := low(gramsOf(list, list[i]), 1); got != want {
			t.Errorf("%s: knapp = %v", list[i].Hex, got)
		}
	}
	if hasFull(list, list[0]) || !hasFull(list, list[6]) {
		t.Error("volle Rolle falsch erkannt")
	}
}

func TestBambuSeries(t *testing.T) {
	for material, want := range map[string][]string{"PLA": {"Basic", "Matte", "Glow", "CF"}, "PETG": {"Basic", "Matte", "HF"}, "TPU": {"75A"}, "PA": {"PA6-CF"}} {
		var got []string
		for _, s := range colorsFor("Bambu Lab", material) {
			got = append(got, seriesName(material, s.Name))
			for _, c := range s.Colors {
				if hex, ok := cleanHex(c.Hex); !ok || hex != c.Hex || c.Name == "" {
					t.Errorf("%s: %+v", s.Name, c)
				}
			}
		}
		for _, w := range want {
			if !slices.Contains(got, w) {
				t.Errorf("%s: %s fehlt in %v", material, w, got)
			}
		}
	}
	cf := Spool{Material: "PETG", Series: "CF"}
	if !sameMaterial(cf, "PETG-CF") || sameMaterial(Spool{Material: "PETG", Series: "HF"}, "PETG-CF") || !sameMaterial(cf, "PETG") {
		t.Error("CF falsch zugeordnet")
	}
}
