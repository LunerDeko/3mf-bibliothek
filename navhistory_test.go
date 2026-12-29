package main

import "testing"

func TestNavHistory(t *testing.T) {
	var h navHistory
	f := func(s string) navPlace { return navPlace{Folder: s} }
	all := func(navPlace) bool { return true }
	h.visit(f("Pokemon"), 0)
	h.visit(f("Pokemon"), 500) // gescrollt
	h.visit(f("Jigs"), 0)
	h.visit(f("IKEA"), 20)
	if e, ok := h.step(-1, all); !ok || e.Folder != "Jigs" {
		t.Fatal(e)
	}
	if e, ok := h.step(-1, all); !ok || e.Folder != "Pokemon" || e.Scroll != 500 {
		t.Fatal(e)
	}
	if _, ok := h.step(-1, all); ok {
		t.Fatal("vor dem Anfang")
	}
	if e, ok := h.step(1, all); !ok || e.Folder != "Jigs" {
		t.Fatal(e)
	}
	if e, ok := h.step(1, all); !ok || e.Folder != "IKEA" || e.Scroll != 20 {
		t.Fatal(e)
	}
	// Ein gelöschter Ordner wird übersprungen.
	if e, ok := h.step(-1, func(p navPlace) bool { return p.Folder != "Jigs" }); !ok || e.Folder != "Pokemon" {
		t.Fatal(e)
	}
	// Ein neuer Weg verwirft "Vor".
	h.visit(f("Kerze"), 0)
	if _, ok := h.step(1, all); ok {
		t.Fatal("Vor nach neuem Ordner")
	}
}
