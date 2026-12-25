package main

import (
	"archive/zip"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestCore(t *testing.T) {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, "sub"), 0o755)
	img := image.NewNRGBA(image.Rect(0, 0, 100, 50))
	for i := 0; i < 100; i++ {
		for j := 0; j < 50; j++ {
			img.Set(i, j, color.NRGBA{255, 0, 0, 255})
		}
	}
	for _, n := range []string{"b.3mf", "sub/A.3MF"} {
		f, _ := os.Create(filepath.Join(dir, n))
		z := zip.NewWriter(f)
		w, _ := z.Create("Metadata/plate_1.png")
		png.Encode(w, img)
		z.Close()
		f.Close()
	}
	os.WriteFile(filepath.Join(dir, "kaputt.3mf"), []byte("x"), 0o644)
	files := scan(dir)
	if len(files) != 3 || files[0].Name != "A.3MF" || files[0].Sub != "sub" {
		t.Fatal(files)
	}
	if preview(filepath.Join(dir, "kaputt.3mf")) != nil {
		t.Fatal("kaputt")
	}
	p := render(preview(files[0].Path), 10, 0x102030)
	mid := (5*10 + 5) * 4
	b := filepath.Join(dir, "b.3mf")
	for _, bad := range []string{"", "a/b", "..", "CON", "x?", "kaputt"} {
		if got, err := renameFile(b, bad); err == nil || got != b {
			t.Fatal("erlaubt:", bad)
		}
	}
	got, err := renameFile(b, " neu.3mf ")
	if err != nil || filepath.Base(got) != "neu.3mf" {
		t.Fatal(got, err)
	}
	if got, err = renameFile(files[0].Path, "x.stl"); err != nil || filepath.Base(got) != "x.stl.3MF" {
		t.Fatal(got, err)
	}
	if p[0] != 0x30 || p[1] != 0x20 || p[2] != 0x10 || p[mid] != 0 || p[mid+2] != 255 {
		t.Fatal(p[:4], p[mid:mid+4])
	}
}

func TestFolders(t *testing.T) {
	sep := string(filepath.Separator)
	if !inFolder("b"+sep+"tief", "b") || !inFolder("b", "b") || inFolder("Ab", "A") || inFolder("", "A") || !inFolder("x", "") {
		t.Fatal("Filter")
	}
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, "alt"), 0o755)
	os.Mkdir(filepath.Join(dir, "voll"), 0o755)
	old := filepath.Join(dir, "alt")
	for _, bad := range []string{"", "a/b", "..", "voll"} {
		if _, err := renameFolder(old, bad); err == nil {
			t.Fatal("erlaubt:", bad)
		}
	}
	if p, err := renameFolder(old, "Version 1.2"); err != nil || filepath.Base(p) != "Version 1.2" {
		t.Fatal(p, err)
	}
}
