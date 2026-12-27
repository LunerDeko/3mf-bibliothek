package main

import (
	"path/filepath"
	"testing"
)

func TestMoveRows(t *testing.T) {
	deep := filepath.Join("ONYX", "Upgrade", "Kallax")
	dirs := []string{"ZIP", "ONYX", filepath.Join("ONYX", "Upgrade"), deep}
	names := func(rows []Row) (s string) {
		for _, r := range rows {
			s += r.Name + ";"
		}
		return
	}
	rows, _ := moveRows(dirs, map[string]bool{}, "")
	if names(rows) != "Hauptordner;ONYX;ZIP;" {
		t.Fatal("zugeklappt:", names(rows))
	}
	rows, _ = moveRows(dirs, map[string]bool{"ONYX": true}, "")
	if names(rows) != "Hauptordner;ONYX;Upgrade;ZIP;" {
		t.Fatal("aufgeklappt:", names(rows))
	}
	rows, hit := moveRows(dirs, map[string]bool{}, "  KALL ")
	if names(rows) != "ONYX;Upgrade;Kallax;" || !hit[deep] || hit["ONYX"] {
		t.Fatal("Suche:", names(rows), hit)
	}
	if rows, hit = moveRows(dirs, nil, "haupt"); names(rows) != "Hauptordner;" || !hit[""] {
		t.Fatal("Hauptordner:", names(rows))
	}
}
