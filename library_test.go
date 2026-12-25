package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestTree(t *testing.T) {
	j := filepath.Join
	files := []File{{Sub: j("b", "x", "y")}, {Sub: "A"}, {Sub: ""}}
	dirs := dirsWithFiles(files)
	rows := buildTree(dirs, map[string]bool{})
	if len(rows) != 2 || rows[0].Rel != "A" || !rows[1].HasKids || rows[1].Open {
		t.Fatal(rows)
	}
	rows = buildTree(dirs, nil)
	if len(rows) != 4 || rows[3].Rel != j("b", "x", "y") || rows[3].Depth != 2 {
		t.Fatal(rows)
	}
	root := t.TempDir()
	os.MkdirAll(j(root, "leer", "tief"), 0o755)
	os.MkdirAll(j(root, ".git"), 0o755)
	if got := allDirs(root); !reflect.DeepEqual(got, []string{"leer", j("leer", "tief")}) {
		t.Fatal(got)
	}
}

func TestSortAndNames(t *testing.T) {
	f := []File{{Name: "a"}, {Name: "C"}, {Name: "b"}}
	sortFiles(f, true)
	if f[0].Name != "C" || f[2].Name != "a" {
		t.Fatal(f)
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a (2).3mf"), nil, 0o644)
	if got := freeName(filepath.Join(dir, "a.3mf")); filepath.Base(got) != "a (3).3mf" {
		t.Fatal(got)
	}
}

func TestSlicers(t *testing.T) {
	j := filepath.Join
	bambu, orca, fork := j("p", "Bambu Studio", "bambu-studio.exe"), j("p", "OrcaSlicer", "orca-slicer.exe"), j("p", "Elegoo", "orca-slicer.exe")
	yes := func(string) bool { return true }
	list, added := mergeSlicers(nil, []string{bambu, orca, fork, bambu}, yes)
	if len(list) != 3 || len(added) != 3 || list[1].Name != "OrcaSlicer" || list[2].Name != "Elegoo" {
		t.Fatal(list)
	}
	list[0].Selected, list[1].Selected = true, true
	again, added := mergeSlicers(list, []string{bambu}, func(p string) bool { return p != fork })
	if len(again) != 2 || len(added) != 0 || !again[0].Selected {
		t.Fatal(again)
	}
	c := Config{Slicers: list, Default: orca, Threshold: 1}
	single, grouped := cardSlicers(c)
	if len(single) != 2 || single[0].Path != orca || grouped != nil {
		t.Fatal("unter 3 keine Zusammenfassung", single, grouped)
	}
	c.Slicers[2].Selected = true
	single, grouped = cardSlicers(c)
	if len(single) != 1 || single[0].Path != orca || len(grouped) != 2 {
		t.Fatal(single, grouped)
	}
	c.Threshold = 4
	if single, grouped = cardSlicers(c); len(single) != 3 || grouped != nil {
		t.Fatal(single, grouped)
	}
	if clampThreshold(0) != 3 || clampThreshold(5) != 5 {
		t.Fatal("Mindestanzahl")
	}
}

func TestDominantColor(t *testing.T) {
	var px []byte
	for i := 0; i < 100; i++ {
		if i < 40 {
			px = append(px, 0x30, 0x60, 0xF0, 255) // orange
		} else {
			px = append(px, 255, 255, 255, 255)
		}
	}
	if c, ok := dominantColor(px); !ok || c != 0xF06030 {
		t.Fatalf("%x %v", c, ok)
	}
	if _, ok := dominantColor([]byte{10, 10, 10, 255, 200, 200, 200, 255}); ok {
		t.Fatal("grau")
	}
}
