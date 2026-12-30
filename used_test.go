package main

import "testing"

func TestSliceUseAndDeduct(t *testing.T) {
	data := []byte(`<config><plate><metadata key="index" value="2"/><filament id="1" type="PLA" color="#000000" used_g="100.4"/></plate>
<plate><metadata key="index" value="3"/><filament id="1" type="PLA" color="#000000" used_g="20"/></plate></config>`)
	p := sliceUse(data, nil, nil)
	if len(p) != 2 || p[0].Plate != 2 || grams(useOf(p, 0)[0].Grams) != 120 || grams(useOf(p, 3)[0].Grams) != 20 {
		t.Fatalf("%+v", p)
	}
	var s Stock
	id := s.put(Spool{Brand: "Sunlu", Material: "PLA", Color: "Black", Hex: "#000000", Diameter: 1.75, Weight: 1000, Count: 3, Location: "Kiste 1", Barcodes: []string{"1"}})
	open, short := s.deduct(id, 100)
	if short != 0 || open == id || s.Spools[0].Count != 2 || s.Spools[s.index(open)].Rest != 900 || s.Spools[s.index(open)].Location != "Kiste 1" {
		t.Fatalf("%d %+v", short, s.Spools)
	}
	if list, best := s.spoolChoices(useOf(p, 0)[0]); best != 0 || list[0].ID != open {
		t.Fatalf("angebrochene zuerst: %+v", list)
	}
	if _, short := s.deduct(open, 950); short != 50 || s.Spools[s.index(open)].Count != 0 {
		t.Fatalf("leer: %d %+v", short, s.Spools)
	}
}

func TestPlaces(t *testing.T) {
	var s Stock
	id := s.put(Spool{Brand: "Sunlu", Material: "PLA", Color: "Black", Hex: "#000000", Diameter: 1.75, Weight: 1000, Count: 3})
	one := s.move(id, 1, "AMS3C")
	if one == id || s.Spools[0].Count != 2 || s.Spools[s.index(one)].Location != "AMS3C" {
		t.Fatalf("%+v", s.Spools)
	}
	if got := s.move(id, 2, "AMS3C"); got != one || len(s.Spools) != 1 || s.Spools[0].Count != 3 {
		t.Fatalf("zusammen: %+v", s.Spools)
	}
	if !s.renamePlace("AMS3C", "AMS C") || s.Spools[0].Location != "AMS C" || s.addPlace("ams c") {
		t.Fatalf("%+v", s)
	}
	if !s.deletePlace("AMS C") || s.Spools[0].Location != "" || len(s.places()) != 8 {
		t.Fatalf("%+v", s)
	}
}

func TestSyncKeepsLocation(t *testing.T) {
	base := Stock{Spools: []Spool{{ID: 1, UID: "a", Weight: 1000, Rest: 1000, Count: 1}}}
	pc := Stock{Places: []string{"X"}, Spools: []Spool{{ID: 1, UID: "a", Weight: 1000, Rest: 1000, Count: 1, Location: "X"}}}
	out := mergeStock(base, pc, base)
	if out.Spools[0].Location != "X" || len(out.Places) != 1 {
		t.Fatalf("%+v", out)
	}
	phone := Stock{Spools: []Spool{{ID: 1, UID: "a", Weight: 1000, Rest: 1000, Count: 1, Location: "Y"}}}
	if got := mergeStock(out, out, phone); got.Spools[0].Location != "Y" {
		t.Fatalf("%+v", got)
	}
}

func TestConsumeOrder(t *testing.T) {
	spool := func(rest int, place string) Spool {
		return Spool{Brand: "Sunlu", Material: "PLA", Color: "Black", Hex: "#000000", Diameter: 1.75, Weight: 1000, Rest: rest, Count: 1, Location: place}
	}
	var s Stock
	full := s.put(spool(1000, "Kiste 1"))
	open := s.put(spool(300, "Kiste 1"))
	ams := s.put(spool(1000, "AMS 2 Pro 1"))
	list, best := s.spoolChoices(Need{Material: "PLA", Hex: "#000000"})
	if best != 0 || list[0].ID != ams || list[1].ID != open || list[2].ID != full {
		t.Fatalf("%+v", list)
	}
	used, short := s.consume(ams, 1400)
	if short != 0 || len(used) != 3 || used[0].rest != 0 || used[1].grams != 300 || used[2].grams != 100 || used[2].rest != 900 {
		t.Fatalf("%d %+v", short, used)
	}
}

func TestPlacePriority(t *testing.T) {
	var s Stock
	s.addPlace("Snapmaker U1")
	spool := func(place string) int {
		return s.put(Spool{Brand: "Sunlu", Material: "PLA", Color: "Black", Hex: "#000000", Diameter: 1.75, Weight: 1000, Count: 1, Location: place})
	}
	box, printer := spool("Kiste 1"), spool("Snapmaker U1")
	s.setInfo("Snapmaker U1", PlaceInfo{Prio: 1, Slots: 4})
	if list, _ := s.spoolChoices(Need{Material: "PLA", Hex: "#000000"}); list[0].ID != printer || list[1].ID != box {
		t.Fatalf("%+v", list)
	}
	if !s.renamePlace("Snapmaker U1", "U1") || s.info("U1").Slots != 4 || s.info("U1").Prio != 1 {
		t.Fatalf("%+v", s.PlaceInfo)
	}
	s.setInfo("Kiste 1", PlaceInfo{Prio: 5, Slots: 1})
	if s.overfull("Kiste 1") {
		t.Fatal("eine Rolle auf einem Platz")
	}
	s.move(printer, 1, "Kiste 1")
	if !s.overfull("Kiste 1") || s.held("Kiste 1") != 2 {
		t.Fatal(s.held("Kiste 1"))
	}
}
