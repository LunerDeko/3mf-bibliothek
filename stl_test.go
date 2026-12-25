package main

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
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
