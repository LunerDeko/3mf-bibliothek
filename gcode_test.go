package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGcodePairs(t *testing.T) {
	d := t.TempDir()
	p, g := filepath.Join(d, "Box v1.2.3mf"), filepath.Join(d, "Box v1.2.gcode.3mf")
	os.WriteFile(p, nil, 0o644)
	os.WriteFile(g, nil, 0o644)
	files := scan(d)
	if pairs := pairGcode(files); len(pairs) != 1 || pairs[p].Path != g {
		t.Fatal(pairs)
	}
	if stem("A.gcode.3mf") != "A" || fullExt("A.GCODE.3MF") != ".GCODE.3MF" || fullExt("a.stl") != ".stl" {
		t.Fatal("Endung")
	}
	got, err := renameGroup([]string{p, g}, "Neu.gcode.3mf")
	if err != nil || filepath.Base(got[0]) != "Neu.3mf" || filepath.Base(got[1]) != "Neu.gcode.3mf" {
		t.Fatal(got, err)
	}
	one, err := renameFile(got[1], "Allein.gcode")
	if err != nil || filepath.Base(one) != "Allein.gcode.3mf" {
		t.Fatal(one, err)
	}
	// Ist ein Ziel belegt, bleibt alles wie es war.
	os.WriteFile(filepath.Join(d, "Belegt.gcode.3mf"), nil, 0o644)
	if _, err := renameGroup([]string{got[0], one}, "Belegt"); err == nil {
		t.Fatal("überschrieben")
	}
	if _, err := os.Stat(got[0]); err != nil {
		t.Fatal(err)
	}
	if f := freeGroup(d, []string{got[0], one}); filepath.Base(f[1]) != "Allein (2).gcode.3mf" || filepath.Base(f[0]) != "Neu (2).3mf" {
		t.Fatal(f)
	}
}
