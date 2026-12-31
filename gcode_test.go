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
	if pairs := pairGcode(files); len(pairs) != 1 || len(pairs[p]) != 1 || pairs[p][0].Path != g {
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

func TestPlattenNamen(t *testing.T) {
	d := t.TempDir()
	names := []string{"Cable Holder.3mf", "Cable Holder_plate_13.gcode.3mf", "Cable Holder_Straight Cable Mounts - Large.gcode.3mf",
		"Cable Holder_v2.3mf", "Cable Holder_v2_plate_1.gcode.3mf", "Cable Holders.gcode.3mf"}
	for _, n := range names {
		os.WriteFile(filepath.Join(d, n), nil, 0o644)
	}
	pairs := pairGcode(scan(d))
	main, v2 := filepath.Join(d, names[0]), filepath.Join(d, names[3])
	if len(pairs[main]) != 2 || len(pairs[v2]) != 1 {
		t.Fatal(pairs)
	}
	got, err := renameGroup([]string{main, filepath.Join(d, names[1])}, "Halter")
	if err != nil || filepath.Base(got[1]) != "Halter_plate_13.gcode.3mf" {
		t.Fatal(got, err)
	}
	if f := freeGroup(d, got); filepath.Base(f[1]) != "Halter (2)_plate_13.gcode.3mf" {
		t.Fatal(f)
	}
	use := mergeUse([]plateUse{{Plate: 2}, {Plate: 1}}, []plateUse{{Plate: 2}})
	if len(use) != 2 || use[0].Plate != 1 {
		t.Fatal(use)
	}
}
