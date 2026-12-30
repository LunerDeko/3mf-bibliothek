package main

import (
	"slices"
	"testing"
)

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

func TestPrinterSlots(t *testing.T) {
	var s Stock
	s.addPlace("U1")
	s.setInfo("U1", PlaceInfo{Kind: kindPrinter, Units: []Unit{{Slots: 4, Square: true}}})
	spool := func(color, place string, count int) int {
		return s.put(Spool{Brand: "Sunlu", Material: "PLA", Color: color, Hex: "#000000", Diameter: 1.75, Weight: 1000, Count: count, Location: place})
	}
	box, loaded := spool("Box", "Kiste 1", 2), spool("Alt", "U1", 1)
	s.fillSlots("U1")
	if s.Spools[s.index(loaded)].Slot != 1 {
		t.Fatalf("%+v", s.Spools)
	}
	// Neue auf Platz 1: die alte wandert dorthin, wo die neue herkommt.
	in := s.assign(box, "U1", 1)
	old := s.Spools[s.index(loaded)]
	if s.Spools[s.index(in)].Slot != 1 || s.Spools[s.index(in)].Location != "U1" || old.Location != "Kiste 1" || old.Slot != 0 || s.Spools[s.index(box)].Count != 1 {
		t.Fatalf("%+v", s.Spools)
	}
	if list, _ := s.spoolChoices(Need{Material: "PLA", Hex: "#000000"}); list[0].ID != in {
		t.Fatalf("Drucker zuerst: %+v", list)
	}
	s.add(in, 1)
	s.tidy()
	if s.Spools[s.index(in)].Count != 1 || s.slotName("U1", 1) != "A1" {
		t.Fatalf("%+v", s.Spools)
	}
	s.adoptUnit("U1", "AMS3C")
	if s.capacity("U1") != 8 || s.slotName("U1", 5) != "B1" {
		t.Fatal(s.capacity("U1"))
	}
	s.setUnit("U1", 0, 0)
	if s.capacity("U1") != 4 || s.Spools[s.index(in)].Slot != 0 {
		t.Fatalf("%+v", s.Spools)
	}
}

func TestBlocks(t *testing.T) {
	for n, want := range map[int][]int{1: {1}, 3: {3}, 4: {4}, 6: {4, 2}, 8: {4, 4}, 9: {9}, 7: {7}, 12: {4, 4, 4}} {
		if !slices.Equal(blocksFor(n), want) {
			t.Fatal(n, blocksFor(n))
		}
	}
	b, _, _ := layoutUnits([]Unit{{Slots: 3}, {Slots: 4, Square: true}, {Slots: 9}}, 2000)
	if b[0].W != blockW || b[1].H <= b[0].H || len(b[2].Slots) != 9 || b[2].Slots[0].Slot != 8 {
		t.Fatalf("%+v", b)
	}
	for _, x := range b {
		for i, p := range x.Slots {
			for _, q := range x.Slots[i+1:] {
				if p.X < q.X+q.W && q.X < p.X+p.W && p.Y < q.Y+q.H && q.Y < p.Y+p.H {
					t.Fatal("Plätze überlappen", p, q)
				}
			}
		}
	}
}

func TestStacking(t *testing.T) {
	b, w, _ := layoutUnits([]Unit{{Slots: 4}, {Slots: 4}, {Slots: 4}, {Slots: 4}}, 2000)
	if b[1].X != b[0].X || b[1].Y <= b[0].Y || b[2].X <= b[0].X || b[2].Y != b[0].Y || b[3].X != b[2].X || w != 2*blockW+14 {
		t.Fatalf("%+v", b)
	}
	if b, _, _ = layoutUnits([]Unit{{Slots: 4}, {Slots: 4}, {Slots: 4}}, blockW); b[2].Y <= b[1].Y || b[2].X != 0 {
		t.Fatalf("Umbruch: %+v", b)
	}
	c, h := flowCards([]int{456, 456, 544, 320}, []int{200, 180, 400, 100}, 1500, 14)
	if c[2].Y != 0 || c[0].H != 400 || c[1].H != 400 || c[3].Y != 414 || c[3].H != 100 || h != 528 {
		t.Fatalf("%+v %d", c, h)
	}
}

func TestMoveUnit(t *testing.T) {
	s := &Stock{Places: []string{"A", "B"}, PlaceInfo: map[string]PlaceInfo{
		"A": {Kind: kindPrinter, Units: []Unit{{Slots: 4}, {Slots: 9, Square: true}, {Slots: 4}}},
		"B": {Kind: kindPrinter, Units: []Unit{{Slots: 4}}},
	}, Spools: []Spool{
		{ID: 1, Count: 1, Location: "A", Slot: 2}, {ID: 2, Count: 1, Location: "A", Slot: 6},
		{ID: 3, Count: 1, Location: "A", Slot: 14},
	}}
	s.moveUnit("A", 1, "B")
	want := []struct {
		at   string
		slot int
	}{{"A", 2}, {"B", 6}, {"A", 5}}
	for i, w := range want {
		if e := s.Spools[i]; e.Location != w.at || e.Slot != w.slot {
			t.Fatal(i, e.Location, e.Slot)
		}
	}
	if s.capacity("A") != 8 || s.capacity("B") != 13 {
		t.Fatal(s.capacity("A"), s.capacity("B"))
	}
}

func TestSyncSwapSlots(t *testing.T) {
	info := map[string]PlaceInfo{"P": {Kind: kindPrinter, Units: []Unit{{Slots: 4}}}}
	base := Stock{PlaceInfo: info, Spools: []Spool{
		{ID: 1, UID: "a", Count: 1, Location: "P", Slot: 1, Weight: 1000, Rest: 1000},
		{ID: 2, UID: "b", Count: 1, Location: "P", Slot: 2, Weight: 1000, Rest: 900},
	}}
	phone := base
	phone.Spools = slices.Clone(base.Spools)
	phone.Spools[0].Slot, phone.Spools[1].Slot = 2, 1
	got := mergeStock(base, base, phone)
	if got.Spools[0].Slot != 2 || got.Spools[1].Slot != 1 {
		t.Fatalf("%+v", got.Spools)
	}
}
