package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"slices"
	"testing"
)

func spool(color string, count, rest int) Spool {
	return Spool{Brand: "Bambu Lab", Material: "PLA", Series: "Basic", Color: color, Hex: "#" + color, Diameter: 1.75, Weight: 1000, Rest: rest, Count: count}
}

func shared() Stock {
	var s Stock
	s.put(spool("Black", 2, 1000))
	s.put(spool("White", 1, 800))
	s.put(spool("Red", 1, 1000))
	ensureUIDs(&s)
	return s
}

func clone(s Stock) Stock {
	out := Stock{Brands: slices.Clone(s.Brands), Spools: slices.Clone(s.Spools)}
	for i := range out.Spools {
		out.Spools[i].Barcodes = slices.Clone(out.Spools[i].Barcodes)
	}
	return out
}

func find(s Stock, color string) []Spool {
	var out []Spool
	for _, e := range s.Spools {
		if e.Color == color {
			out = append(out, e)
		}
	}
	return out
}

func TestMergeBothSides(t *testing.T) {
	base := shared()
	pc, phone := clone(base), clone(base)
	pc.add(1, 1)                                // Black am PC +1
	phone.add(1, 2)                             // Black am Handy +2
	phone.Spools[1].Rest = 500                  // White verbraucht
	phone.Spools[2].Barcodes = []string{"4711"} // Red bekommt einen Barcode
	pc.delete(3)                                // ... wird aber am PC gelöscht: Änderung gewinnt
	phone.put(spool("Blue", 1, 1000))           // neu am Handy
	pc.put(spool("Green", 1, 1000))             // neu am PC
	got := mergeStock(base, pc, phone)
	if b := find(got, "Black"); len(b) != 1 || b[0].Count != 5 {
		t.Fatal("Black", b)
	}
	if w := find(got, "White"); len(w) != 1 || w[0].Rest != 500 {
		t.Fatal("White", w)
	}
	if r := find(got, "Red"); len(r) != 1 || len(r[0].Barcodes) != 1 {
		t.Fatal("Red", r)
	}
	if len(find(got, "Blue")) != 1 || len(find(got, "Green")) != 1 || len(got.Spools) != 5 {
		t.Fatal(got.Spools)
	}
}

func TestMergeDeleteAndSameNew(t *testing.T) {
	base := shared()
	pc, phone := clone(base), clone(base)
	phone.delete(3)
	pc.put(spool("Blue", 1, 1000))
	phone.put(spool("Blue", 2, 1000))
	got := mergeStock(base, pc, phone)
	if len(find(got, "Red")) != 0 {
		t.Fatal("Red sollte weg sein", got.Spools)
	}
	if b := find(got, "Blue"); len(b) != 1 || b[0].Count != 3 {
		t.Fatal("Blue", b)
	}
}

func TestSyncRetry(t *testing.T) {
	base := shared()
	phone := clone(base)
	phone.add(1, 1)
	added := spool("Blue", 1, 1000)
	added.UID, added.ID = "neu1", 9
	phone.Spools = append(phone.Spools, added)
	var memory syncMemory
	req := func(p Stock) syncRequest {
		b := clone(base)
		return syncRequest{Mode: "merge", Base: &b, Stock: clone(p)}
	}
	pc, err := applySync(clone(base), req(phone), &memory)
	if err != nil {
		t.Fatal(err)
	}
	// Antwort verloren, am Handy kommt noch eine Rolle dazu.
	phone.add(1, 1)
	pc, err = applySync(pc, req(phone), &memory)
	if err != nil {
		t.Fatal(err)
	}
	if b := find(pc, "Black"); b[0].Count != 4 {
		t.Fatal("Black", b)
	}
	if b := find(pc, "Blue"); len(b) != 1 || b[0].Count != 1 {
		t.Fatal("Blue", b)
	}
}

func TestSyncFirstTime(t *testing.T) {
	pc := shared()
	var phone Stock
	phone.put(spool("Blue", 1, 1000))
	var memory syncMemory
	got, _ := applySync(clone(pc), syncRequest{Mode: "phone", Stock: phone}, &memory)
	if len(got.Spools) != 1 || got.Spools[0].UID == "" {
		t.Fatal(got)
	}
	got, _ = applySync(clone(pc), syncRequest{Mode: "pc", Stock: phone}, &memory)
	if len(got.Spools) != 3 {
		t.Fatal(got)
	}
	if _, err := applySync(pc, syncRequest{Mode: "merge", Stock: phone}, &memory); err == nil {
		t.Fatal("merge ohne Vergleich")
	}
}

func TestSeal(t *testing.T) {
	key := syncKey("ABCDEFGHJK")
	// Derselbe Wert steht im Java-Test der Handy-App.
	t.Log(hex.EncodeToString(key))
	data, err := seal(key, []byte("hallo"), []byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := unseal(key, data, []byte("x"))
	if err != nil || !bytes.Equal(plain, []byte("hallo")) {
		t.Fatal(err)
	}
	if _, err := unseal(syncKey("ABCDEFGHJL"), data, []byte("x")); err == nil {
		t.Fatal("falscher Code ging durch")
	}
	if len(newCode()) != 10 {
		t.Fatal("Code")
	}
}

func TestNewSpools(t *testing.T) {
	base := shared()
	pc, phone := clone(base), clone(base)
	pc.put(spool("Blue", 1, 1000))
	ensureUIDs(&pc)
	phone.put(spool("Blue", 2, 1000)) // dieselbe Farbe auf beiden Seiten neu
	phone.put(spool("Green", 1, 1000))
	phone.add(1, 1) // Black +1
	phone.Spools[2].Color = "Rot"
	ensureUIDs(&phone)
	names := func(list []Spool) (s string) {
		for _, e := range list {
			s += fmt.Sprintf("%s:%d ", e.Color, e.Count)
		}
		return s
	}
	if got := names(newSpools(pc, mergeStock(base, pc, phone))); got != "Black:1 Blue:2 Green:1 " {
		t.Fatal(got)
	}
	// Eine von zwei vollen Rollen anbrechen ist nichts Neues.
	opened := clone(base)
	one := opened.Spools[0]
	one.Rest = 400
	opened.put(one)
	ensureUIDs(&opened)
	if got := newSpools(base, opened); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestAddedSurvivesSync(t *testing.T) {
	base := shared()
	pc, phone := clone(base), clone(base)
	phone.Spools[0].Added = 50
	blue := spool("Blue", 1, 1000)
	blue.Added = 100
	phone.put(blue)
	got := mergeStock(base, pc, phone)
	if find(got, "Black")[0].Added != 50 || find(got, "Blue")[0].Added != 100 {
		t.Fatal(got.Spools)
	}
	list := filterSpools(got.Spools, spoolFilter{}, 0)
	if list[0].Color != "Blue" || list[1].Color != "Black" || list[2].Color != "Red" {
		t.Fatal(list)
	}
	if rows := flatRows(list); len(rows) != 4 || rowsHeight(rows) != 4*rowSpool {
		t.Fatal(rows)
	}
}
