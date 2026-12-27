package main

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func box3(t *testing.T, dir, name string, w, d, h float64) string {
	var b strings.Builder
	b.WriteString("solid q\n")
	p := [8][3]float64{{0, 0, 0}, {w, 0, 0}, {w, d, 0}, {0, d, 0}, {0, 0, h}, {w, 0, h}, {w, d, h}, {0, d, h}}
	for _, f := range [][3]int{{0, 2, 1}, {0, 3, 2}, {4, 5, 6}, {4, 6, 7}, {0, 1, 5}, {0, 5, 4}, {1, 2, 6}, {1, 6, 5}, {2, 3, 7}, {2, 7, 6}, {3, 0, 4}, {3, 4, 7}} {
		b.WriteString("facet normal 0 0 0\nouter loop\n")
		for _, i := range f {
			fmt.Fprintf(&b, "vertex %g %g %g\n", p[i][0]+7, p[i][1]-3, p[i][2]+2)
		}
		b.WriteString("endloop\nendfacet\n")
	}
	b.WriteString("endsolid q\n")
	file := filepath.Join(dir, name)
	if err := os.WriteFile(file, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestPlates(t *testing.T) {
	dir := t.TempDir()
	p := Printer{"T", 250, 210, 220}
	var models []*model
	var files []string
	for i := range 5 {
		f := box3(t, dir, fmt.Sprintf("a&%d.stl", i), 100, 80, 20)
		m, err := loadModel(f, maxTriangles)
		if err != nil {
			t.Fatal(err)
		}
		if len(m.points) != 8 || len(m.tris) != 12 || m.w != 100 || m.d != 80 || m.h != 20 {
			t.Fatalf("%+v", m)
		}
		models, files = append(models, m), append(files, f)
	}
	// 2 × 2 passen, das fünfte nicht.
	if w := arrange(models, p, false); len(w) != 1 {
		t.Fatal(w)
	}
	for i, a := range models {
		if a.offTheBed {
			continue
		}
		if a.x-50 < 0 || a.x+50 > p.X || a.y-40 < 0 || a.y+40 > p.Y {
			t.Fatal("außerhalb", a.x, a.y)
		}
		for _, b := range models[i+1:] {
			if !b.offTheBed && abs(a.x-b.x) < 100 && abs(a.y-b.y) < 80 {
				t.Fatal("Überlappung")
			}
		}
	}
	for _, family := range []int{familyPlain, familyBambu, familyPrusa} {
		if w := arrange(models, p, family != familyPlain); family != familyPlain && len(w) != 0 {
			t.Fatal(w)
		}
		out := filepath.Join(dir, fmt.Sprintf("o%d.3mf", family))
		if err := write3MF(out, models, p, family, thumbnailPNG(files[0], 0xCCCCCC)); err != nil {
			t.Fatal(err)
		}
		if preview(out) == nil {
			t.Fatal("keine Vorschau")
		}
		z, err := zip.OpenReader(out)
		if err != nil {
			t.Fatal(err)
		}
		hasSettings := false
		for _, f := range z.File {
			hasSettings = hasSettings || f.Name == "Metadata/model_settings.config"
			if strings.HasSuffix(f.Name, ".png") {
				continue
			}
			r, _ := f.Open()
			d := xml.NewDecoder(r)
			for {
				if _, err := d.Token(); err == io.EOF {
					break
				} else if err != nil {
					t.Fatal(f.Name, err)
				}
			}
			r.Close()
		}
		z.Close()
		if hasSettings != (family == familyBambu) {
			t.Fatal("Platten-Datei", family)
		}
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "*.tmp")); len(left) > 0 {
		t.Fatal(left)
	}
}

func abs(v float64) float64 { return max(v, -v) }

func TestPrinterAndLimits(t *testing.T) {
	p, err := parsePrinter("Mein Drucker 250 x 210 x 220 mm")
	if err != nil || p != (Printer{"Mein Drucker", 250, 210, 220}) {
		t.Fatal(p, err)
	}
	for _, bad := range []string{"", "250x210x220", "A 1x2x3", "A 250x210", "A NaNxNaNxNaN"} {
		if _, err := parsePrinter(bad); err == nil {
			t.Fatal(bad)
		}
	}
	for path, want := range map[string]int{`C:\a\bambu-studio.exe`: 36, `C:\a\orca-slicer.exe`: 36, `C:\a\prusa-slicer.exe`: 9, `C:\a\UltiMaker-Cura.exe`: 1} {
		if got := plateLimit(slicerFamily(path)); got != want {
			t.Fatal(path, got)
		}
	}
}
