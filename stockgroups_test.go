package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestGroupSpools(t *testing.T) {
	s := func(m, series, color string) Spool {
		return Spool{Material: m, Series: series, Color: color, Count: 1, Weight: 1000, Rest: 1000}
	}
	list, rows := groupSpools([]Spool{s("ABS", "", "Red"), s("PLA", "Matte", "B"), s("PLA", "", "X"), s("PLA", "Basic", "Z"), s("PLA", "Basic", "A")}, nil)
	var b strings.Builder
	for _, r := range rows {
		switch {
		case r.spool >= 0:
			b.WriteString(list[r.spool].Color + " ")
		case r.main:
			fmt.Fprintf(&b, "#%s:%d ", r.title, r.rolls)
		default:
			fmt.Fprintf(&b, "-%s:%d ", r.title, r.rolls)
		}
	}
	if want := "#PLA:4 -Basic:2 Z A -Matte:1 B -Ohne Sorte:1 X #ABS:1 Red "; b.String() != want {
		t.Fatal(b.String())
	}
	if rowsHeight(rows) != 2*rowMain+3*rowSub+5*rowSpool {
		t.Fatal(rowsHeight(rows))
	}
}

func TestCollapsedGroups(t *testing.T) {
	s := func(m, series string) Spool {
		return Spool{Material: m, Series: series, Count: 1, Weight: 1000, Rest: 1000}
	}
	spools := []Spool{s("PLA", "Basic"), s("PLA", "Matte"), s("PETG", "")}
	_, rows := groupSpools(spools, []string{"PLA/Basic"})
	// PLA, Basic (zu), Matte, Eintrag, PETG, Eintrag
	if len(rows) != 6 || !rows[1].closed || rows[1].rolls != 1 || rows[0].rolls != 2 {
		t.Fatal(rows)
	}
	list, rows := groupSpools(spools, []string{"PLA"})
	if len(list) != 3 || len(rows) != 3 || !rows[0].closed || rows[0].rolls != 2 || rows[1].title != "PETG" {
		t.Fatal(rows)
	}
}
