package main

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestSTL(t *testing.T) {
	dir := t.TempDir()
	ascii := filepath.Join(dir, "a.stl")
	os.WriteFile(ascii, []byte("solid x\nfacet normal 0 0 1\nouter loop\nvertex 0 0 0\nvertex 10 0 0\nvertex 0 10 0\nendloop\nendfacet\nendsolid x\n"), 0o644)
	bin := make([]byte, 134)
	binary.LittleEndian.PutUint32(bin[80:], 1)
	for i, v := range []float32{0, 0, 0, 10, 0, 0, 0, 0, 10} {
		binary.LittleEndian.PutUint32(bin[96+i*4:], math.Float32bits(v))
	}
	binFile := filepath.Join(dir, "b.STL")
	os.WriteFile(binFile, bin, 0o644)
	for _, f := range []string{ascii, binFile} {
		img := stlImage(f, 100, 0xD0D3D8)
		if img == nil {
			t.Fatal("kein Bild", f)
		}
		filled := 0
		for y := 0; y < 100; y++ {
			for x := 0; x < 100; x++ {
				if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
					filled++
				}
			}
		}
		if filled < 500 {
			t.Fatal("leer", f, filled)
		}
	}
	bad := filepath.Join(dir, "c.stl")
	os.WriteFile(bad, []byte("kaputt"), 0o644)
	if stlImage(bad, 100, 0) != nil {
		t.Fatal("kaputte Datei")
	}
	if len(scan(dir)) != 3 {
		t.Fatal("scan")
	}
	if got, err := renameFile(binFile, "neu.stl"); err != nil || filepath.Base(got) != "neu.STL" {
		t.Fatal(got, err)
	}
	if !typeMatches("x.stl", typeSTL) || typeMatches("x.stl", type3MF) || !typeMatches("x.3mf", typeAll) {
		t.Fatal("Filter")
	}
}

func TestDateitypen(t *testing.T) {
	for name, want := range map[string]int{"a.3MF": type3MF, "a.stl": typeSTL, "a.STEP": typeSTEP, "a.stp": typeSTEP, "a.obj": typeAll} {
		if got := fileType(name); got != want {
			t.Errorf("%s: %d statt %d", name, got, want)
		}
	}
	check := func(c Config, want ...int) {
		t.Helper()
		if got := typeChoices(c); !slices.Equal(got, want) {
			t.Errorf("%+v: %v statt %v", c, got, want)
		}
	}
	check(Config{}, typeAll, type3MF, typeGcode, typeSTL) // STEP ist ab Werk aus
	check(Config{ShowSTEP: true}, typeAll, type3MF, typeGcode, typeSTL, typeSTEP)
	check(Config{No3MF: true, NoSTL: true})
	c := Config{TypeFilter: typeSTEP}
	cleanTypes(&c)
	if c.TypeFilter != typeAll {
		t.Error("ausgeblendete Art bleibt gewählt")
	}
	c = Config{No3MF: true, NoSTL: true}
	cleanTypes(&c)
	if c.No3MF || c.NoSTL || c.ShowSTEP {
		t.Error("alles abgewählt muss alles einblenden")
	}
}

func TestLeereOrdner(t *testing.T) {
	files := []File{{Name: "a.stl", Sub: filepath.Join("A", "B")}, {Name: "b.3mf", Sub: "C"}}
	if filledFolders(files, typeAll) != nil {
		t.Error("bei Alle wird nichts ausgegraut")
	}
	got := filledFolders(files, typeSTL)
	if !got[""] || !got["A"] || !got[filepath.Join("A", "B")] || got["C"] {
		t.Errorf("%v", got)
	}
}

func TestStepVorschau(t *testing.T) {
	file := func(sub, name string) File {
		return File{Path: filepath.Join(sub, name), Sub: filepath.FromSlash(sub), Name: name}
	}
	files := []File{
		file("ONYX/STEP Files/Kallax", "Handle.step"),
		file("ONYX/STL Files/Kallax", "handle.stl"),
		file("ONYX/STL Files/Pegboard", "Handle.stl"),
		file("Tool/Wall", "Mount.STEP"),
		file("Tool/Wall", "Mount.3mf"),
		file("Tool/Wall", "Mount.STL"),
		file("Tool/Wall", "Drawer.STEP"),
		file("Fremd", "Drawer.stl"),
	}
	got := stepTwins(files)
	want := map[string]string{files[0].Path: files[1].Path, files[3].Path: files[5].Path}
	if len(got) != len(want) {
		t.Errorf("%v", got)
	}
	for step, twin := range want {
		if got[step].Path != twin {
			t.Errorf("%s: %q statt %q", step, got[step].Path, twin)
		}
	}
}
