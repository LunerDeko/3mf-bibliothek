package main

// Plattformunabhängige Logik: Ordnerbaum, Sortierung, Verschieben, Slicer-Auswahl, Farben.

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// allDirs liefert alle Unterordner (relativ), auch leere.
func allDirs(folder string) []string {
	var dirs []string
	if folder == "" {
		return dirs
	}
	_ = filepath.WalkDir(folder, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() || p == folder {
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") || strings.HasPrefix(d.Name(), "$") {
			return filepath.SkipDir
		}
		if rel, err := filepath.Rel(folder, p); err == nil {
			dirs = append(dirs, rel)
		}
		return nil
	})
	return dirs
}

func parentOf(rel string) string {
	if p := filepath.Dir(rel); p != "." {
		return p
	}
	return ""
}

// dirsWithFiles liefert alle Ordner, die selbst oder tiefer 3MF-Dateien enthalten.
func dirsWithFiles(files []File) []string {
	seen := map[string]bool{}
	var dirs []string
	for _, f := range files {
		for d := f.Sub; d != "" && !seen[d]; d = parentOf(d) {
			seen[d] = true
			dirs = append(dirs, d)
		}
	}
	return dirs
}

type Row struct {
	Rel, Name     string
	Depth         int
	HasKids, Open bool
}

// buildTree ordnet die Ordner als Baum an. expanded == nil klappt alles auf.
func buildTree(dirs []string, expanded map[string]bool) []Row {
	kids := map[string][]string{}
	for _, d := range dirs {
		kids[parentOf(d)] = append(kids[parentOf(d)], d)
	}
	var rows []Row
	var add func(parent string, depth int)
	add = func(parent string, depth int) {
		list := kids[parent]
		sort.Slice(list, func(i, j int) bool {
			return strings.ToLower(filepath.Base(list[i])) < strings.ToLower(filepath.Base(list[j]))
		})
		for _, d := range list {
			open := len(kids[d]) > 0 && (expanded == nil || expanded[d])
			rows = append(rows, Row{d, filepath.Base(d), depth, len(kids[d]) > 0, open})
			if open {
				add(d, depth+1)
			}
		}
	}
	add("", 0)
	return rows
}

func sortFiles(files []File, desc bool) {
	sort.SliceStable(files, func(i, j int) bool {
		a, b := strings.ToLower(files[i].Name), strings.ToLower(files[j].Name)
		if desc {
			return a > b
		}
		return a < b
	})
}

// freeName liefert "name (2).3mf" usw., bis nichts überschrieben würde.
func freeName(target string) string {
	ext := filepath.Ext(target)
	base := strings.TrimSuffix(target, ext)
	for n := 2; ; n++ {
		candidate := fmt.Sprintf("%s (%d)%s", base, n, ext)
		if _, err := os.Lstat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
}

// ---- Slicer

const minThreshold = 3

type Slicer struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Selected bool   `json:"selected,omitempty"`
	Color    string `json:"color,omitempty"`    // vom Benutzer gewählt
	Logo     uint32 `json:"logo_color"`         // Standardfarbe
	Proposed bool   `json:"proposed,omitempty"` // Logofarbe nicht ermittelbar
}

func (s Slicer) color() uint32 {
	var v uint32
	if _, err := fmt.Sscanf(s.Color, "#%06x", &v); err == nil {
		return v & 0xFFFFFF
	}
	return s.Logo
}

var slicerExes = map[string]string{
	"bambu-studio.exe": "Bambu Studio", "orca-slicer.exe": "OrcaSlicer", "prusa-slicer.exe": "PrusaSlicer",
	"ultimaker-cura.exe": "UltiMaker Cura", "cura.exe": "UltiMaker Cura", "superslicer.exe": "SuperSlicer",
	"crealityprint.exe": "Creality Print", "anycubicslicer.exe": "Anycubic Slicer", "anycubicslicernext.exe": "Anycubic Slicer Next",
	"elegoo-slicer.exe": "ElegooSlicer", "qidi-studio.exe": "QIDI Studio", "snapmaker-orca.exe": "Snapmaker Orca",
	"orca-flashforge.exe": "Orca-Flashforge",
}

// slicerName leitet den Anzeigenamen aus dem Programmpfad ab.
func slicerName(path string) string {
	exe := strings.ToLower(filepath.Base(path))
	dir := filepath.Base(filepath.Dir(path))
	name, known := slicerExes[exe]
	if !known {
		return stem(filepath.Base(path))
	}
	// Manche Ableger heißen innen ebenfalls orca-slicer.exe.
	if exe == "orca-slicer.exe" && !strings.Contains(strings.ToLower(dir), "orca") {
		return dir
	}
	return name
}

func logoColor(name string) (uint32, bool) {
	for _, c := range []struct {
		name  string
		color uint32
	}{{"Bambu Studio", 0x00AE42}, {"OrcaSlicer", 0x009FAE}, {"PrusaSlicer", 0xFA6831}, {"UltiMaker Cura", 0x1C2F8C}} {
		if strings.HasPrefix(name, c.name) {
			return c.color, true
		}
	}
	return 0, false
}

func samePath(a, b string) bool { return strings.EqualFold(filepath.Clean(a), filepath.Clean(b)) }

// mergeSlicers behält Auswahl und Farben, entfernt Verschwundenes und ergänzt Neues.
func mergeSlicers(old []Slicer, found []string, exists func(string) bool) (list []Slicer, added []int) {
	has := func(p string) bool {
		return slices.ContainsFunc(list, func(s Slicer) bool { return samePath(s.Path, p) })
	}
	for _, s := range old {
		if exists(s.Path) && !has(s.Path) {
			list = append(list, s)
		}
	}
	for _, p := range found {
		if has(p) {
			continue
		}
		name := slicerName(p)
		if slices.ContainsFunc(list, func(s Slicer) bool { return s.Name == name }) {
			name += " (" + filepath.Base(filepath.Dir(p)) + ")"
		}
		added = append(added, len(list))
		list = append(list, Slicer{Name: name, Path: p})
	}
	return
}

func clampThreshold(n int) int { return max(minThreshold, min(n, 99)) }

// defaultSlicer liefert den Standard unter den ausgewählten (sonst den ersten).
func defaultSlicer(c Config) (Slicer, bool) {
	var first *Slicer
	for i, s := range c.Slicers {
		if !s.Selected {
			continue
		}
		if samePath(s.Path, c.Default) {
			return s, true
		}
		if first == nil {
			first = &c.Slicers[i]
		}
	}
	if first == nil {
		return Slicer{}, false
	}
	return *first, true
}

// cardSlicers: eigene Knöpfe und (ab der Mindestanzahl) die Liste fürs Dropdown.
func cardSlicers(c Config) (single, grouped []Slicer) {
	def, ok := defaultSlicer(c)
	if !ok {
		return
	}
	single = []Slicer{def}
	var others []Slicer
	for _, s := range c.Slicers {
		if s.Selected && !samePath(s.Path, def.Path) {
			others = append(others, s)
		}
	}
	if 1+len(others) >= clampThreshold(c.Threshold) {
		return single, others
	}
	return append(single, others...), nil
}

// dominantColor sucht die vorherrschende kräftige Farbe eines Symbols (BGRA).
func dominantColor(pixels []byte) (uint32, bool) {
	hasAlpha := false
	for i := 3; i < len(pixels); i += 4 {
		hasAlpha = hasAlpha || pixels[i] > 0
	}
	var count [24]int
	var sum [24][3]int
	visible := 0
	for i := 0; i+3 < len(pixels); i += 4 {
		b, g, r := int(pixels[i]), int(pixels[i+1]), int(pixels[i+2])
		if (hasAlpha && pixels[i+3] < 128) || (!hasAlpha && r+g+b == 0) {
			continue
		}
		visible++
		hi, lo := max(r, g, b), min(r, g, b)
		if hi < 60 || (hi-lo)*100 < hi*35 { // zu dunkel oder grau
			continue
		}
		var hue int
		switch d := hi - lo; hi {
		case r:
			hue = (60*(g-b)/d + 360) % 360
		case g:
			hue = 60*(b-r)/d + 120
		default:
			hue = 60*(r-g)/d + 240
		}
		h := hue / 15
		count[h]++
		sum[h][0], sum[h][1], sum[h][2] = sum[h][0]+r, sum[h][1]+g, sum[h][2]+b
	}
	best := 0
	for h := range count {
		if count[h] > count[best] {
			best = h
		}
	}
	if n := count[best]; n > 0 && n*20 >= visible {
		return uint32(sum[best][0]/n)<<16 | uint32(sum[best][1]/n)<<8 | uint32(sum[best][2]/n), true
	}
	return 0, false
}
