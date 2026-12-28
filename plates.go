// STL-Dateien zu einer 3MF zusammenfassen: Drucker, Slicer-Grenzen, Anordnung, Datei schreiben.
package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Printer: Bauraum in Millimetern.
type Printer struct {
	Name string  `json:"name"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Z    float64 `json:"z"`
	// Gewählte Vorlage mit Projekteinstellungen (Kopie im Programmordner).
	Template string `json:"template,omitempty"`
}

func (p Printer) label() string { return fmt.Sprintf("%s (%g × %g × %g mm)", p.Name, p.X, p.Y, p.Z) }

var printerPresets = []struct {
	brand  string
	models []Printer
}{
	{"Bambu Lab", []Printer{{Name: "Bambu Lab A1 mini", X: 180, Y: 180, Z: 180}, {Name: "Bambu Lab A1", X: 256, Y: 256, Z: 256}, {Name: "Bambu Lab A2L", X: 330, Y: 320, Z: 325}, {Name: "Bambu Lab P1P / P1S", X: 256, Y: 256, Z: 256}, {Name: "Bambu Lab P2S", X: 256, Y: 256, Z: 256}, {Name: "Bambu Lab X1C / X1E", X: 256, Y: 256, Z: 256}, {Name: "Bambu Lab X2D", X: 256, Y: 256, Z: 260}, {Name: "Bambu Lab P3C", X: 256, Y: 256, Z: 260}, {Name: "Bambu Lab H2S", X: 340, Y: 320, Z: 340}, {Name: "Bambu Lab H2D", X: 350, Y: 320, Z: 325}, {Name: "Bambu Lab H2D Pro", X: 350, Y: 320, Z: 325}, {Name: "Bambu Lab H2C", X: 330, Y: 320, Z: 325}, {Name: "Bambu Lab H3C", X: 330, Y: 320, Z: 325}}},
	{"Prusa", []Printer{{Name: "Prusa MINI+", X: 180, Y: 180, Z: 180}, {Name: "Prusa MK3S+", X: 250, Y: 210, Z: 210}, {Name: "Prusa MK4 / MK4S", X: 250, Y: 210, Z: 220}, {Name: "Prusa CORE One", X: 250, Y: 220, Z: 270}, {Name: "Prusa XL", X: 360, Y: 360, Z: 360}}},
	{"Creality", []Printer{{Name: "Creality Ender-3 V3", X: 220, Y: 220, Z: 250}, {Name: "Creality K1 / K1C", X: 220, Y: 220, Z: 250}, {Name: "Creality K1 Max", X: 300, Y: 300, Z: 300}, {Name: "Creality K2 Plus", X: 350, Y: 350, Z: 350}}},
	{"Anycubic", []Printer{{Name: "Anycubic Kobra 3", X: 250, Y: 250, Z: 260}}},
	{"Elegoo", []Printer{{Name: "Elegoo Centauri Carbon", X: 256, Y: 256, Z: 256}, {Name: "Elegoo Neptune 4", X: 225, Y: 225, Z: 265}}},
	{"Qidi", []Printer{{Name: "Qidi Q1 Pro", X: 245, Y: 245, Z: 240}}},
	{"Snapmaker", []Printer{{Name: "Snapmaker U1", X: 270, Y: 270, Z: 270}}},
	{"Sovol", []Printer{{Name: "Sovol SV08", X: 350, Y: 350, Z: 345}}},
}

// notInBambu: Drucker der Liste ohne Profil in Bambu Studio (Stand 12/2026).
var notInBambu = []string{"Prusa MK4 / MK4S", "Prusa CORE One", "Prusa XL", "Creality K2 Plus",
	"Anycubic Kobra 3", "Elegoo Centauri Carbon", "Snapmaker U1", "Sovol SV08"}

// unsupportedIn nennt den Slicer, der den Drucker nicht kennt, sonst "".
// Geprüft ist nur Bambu Studio; eigene Drucker und andere Slicer bleiben wählbar.
func unsupportedIn(slicerPath, printer string) string {
	name := strings.ToLower(filepath.Base(strings.ReplaceAll(slicerPath, `\`, "/")))
	if name == "bambu-studio.exe" && slices.Contains(notInBambu, printer) {
		return "Bambu Studio"
	}
	return ""
}

// parsePrinter liest "Name 250x210x220".
func parsePrinter(input string) (Printer, error) {
	bad := errors.New("Bitte so eingeben: Name Breite x Tiefe x Höhe in mm, z. B. „Mein Drucker 250x210x220“.")
	clean := strings.NewReplacer("×", "x", "*", "x", " x ", "x", " X ", "x", "mm", "").Replace(input)
	fields := strings.Fields(clean)
	if len(fields) < 2 {
		return Printer{}, bad
	}
	parts := strings.Split(strings.ToLower(fields[len(fields)-1]), "x")
	if len(parts) != 3 {
		return Printer{}, bad
	}
	var v [3]float64
	for i, s := range parts {
		n, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
		if err != nil || !(n >= 50 && n <= 2000) {
			return Printer{}, bad
		}
		v[i] = n
	}
	return Printer{Name: strings.Join(fields[:len(fields)-1], " "), X: v[0], Y: v[1], Z: v[2]}, nil
}

// Slicer-Familien: sie speichern Druckplatten unterschiedlich.
const (
	familyPlain = iota // nur eine Platte (Cura und Unbekannte)
	familyBambu        // Bambu Studio, OrcaSlicer und Ableger
	familyPrusa
)

func slicerFamily(path string) int {
	switch strings.ToLower(filepath.Base(strings.ReplaceAll(path, `\`, "/"))) {
	case "bambu-studio.exe", "orca-slicer.exe", "snapmaker-orca.exe", "orca-flashforge.exe", "elegoo-slicer.exe", "crealityprint.exe", "qidi-studio.exe", "anycubicslicernext.exe":
		return familyBambu
	case "prusa-slicer.exe":
		return familyPrusa
	}
	return familyPlain
}

// plateLimit: höchstens so viele eigene Platten (1 = nur eine gemeinsame).
func plateLimit(family int) int {
	switch family {
	case familyBambu:
		return 36
	case familyPrusa:
		return 9
	}
	return 1
}

type model struct {
	name      string
	points    [][3]float32 // um die Mitte zentriert, steht auf z = 0
	tris      [][3]uint32
	w, d, h   float64
	plate     int
	x, y      float64 // Mitte auf der Platte
	turned    bool    // um 90° gedreht
	offTheBed bool
}

const maxTriangles = 4_000_000 // alle Modelle zusammen

func loadModel(file string, budget int) (*model, error) {
	m := &model{name: stem(filepath.Base(file))}
	index := map[[3]float32]uint32{}
	low := [3]float64{math.Inf(1), math.Inf(1), math.Inf(1)}
	high := [3]float64{math.Inf(-1), math.Inf(-1), math.Inf(-1)}
	tooMany := false
	err := eachTriangle(file, func(t [3]vec) {
		if tooMany {
			return
		}
		for _, v := range t {
			for _, c := range v {
				if math.IsNaN(c) || math.Abs(c) > 1e6 {
					return
				}
			}
		}
		if len(m.tris) >= budget {
			tooMany = true
			return
		}
		var tri [3]uint32
		for i, v := range t {
			key := [3]float32{float32(v[0]), float32(v[1]), float32(v[2])}
			n, ok := index[key]
			if !ok {
				n = uint32(len(m.points))
				index[key] = n
				m.points = append(m.points, key)
				for a := 0; a < 3; a++ {
					low[a], high[a] = min(low[a], v[a]), max(high[a], v[a])
				}
			}
			tri[i] = n
		}
		if tri[0] != tri[1] && tri[1] != tri[2] && tri[0] != tri[2] {
			m.tris = append(m.tris, tri)
		}
	})
	switch {
	case err != nil:
		return nil, fmt.Errorf("„%s“ kann nicht gelesen werden.", filepath.Base(file))
	case tooMany:
		return nil, errors.New("Die Auswahl ist zu groß (mehr als 4 Millionen Dreiecke). Bitte weniger Dateien wählen.")
	case len(m.tris) == 0:
		return nil, fmt.Errorf("„%s“ enthält kein Modell.", filepath.Base(file))
	}
	m.w, m.d, m.h = high[0]-low[0], high[1]-low[1], high[2]-low[2]
	cx, cy := float32((low[0]+high[0])/2), float32((low[1]+high[1])/2)
	for i := range m.points {
		m.points[i][0] -= cx
		m.points[i][1] -= cy
		m.points[i][2] -= float32(low[2])
	}
	return m, nil
}

const spacing = 5.0 // Abstand zwischen Modellen und zum Rand in mm

// arrange verteilt die Modelle und liefert Warnungen zu allem, was nicht passt.
func arrange(models []*model, p Printer, separate bool) (warnings []string) {
	size := func(m *model) (float64, float64) {
		if m.turned {
			return m.d, m.w
		}
		return m.w, m.d
	}
	for _, m := range models {
		m.turned, m.offTheBed, m.plate = false, false, 0
		if (m.w > p.X || m.d > p.Y) && m.d <= p.X && m.w <= p.Y {
			m.turned = true
		}
		w, d := size(m)
		if w > p.X || d > p.Y {
			m.offTheBed = true
			warnings = append(warnings, fmt.Sprintf("„%s“ ist zu groß für das Druckbett (%.0f × %.0f mm).", m.name, m.w, m.d))
		}
		if m.h > p.Z {
			warnings = append(warnings, fmt.Sprintf("„%s“ ist zu hoch (%.0f mm).", m.name, m.h))
		}
	}
	if separate || len(models) == 1 {
		for i, m := range models {
			m.x, m.y = p.X/2, p.Y/2
			m.offTheBed = false // bleibt auf seiner Platte, nur die Warnung zählt
			if separate {
				m.plate = i
			}
		}
		return
	}
	// Reihenweise, die tiefsten zuerst. Am Rand weniger Abstand, falls sonst zu eng.
	order := slices.Clone(models)
	slices.SortStableFunc(order, func(a, b *model) int {
		_, ad := size(a)
		_, bd := size(b)
		switch {
		case ad > bd:
			return -1
		case ad < bd:
			return 1
		}
		return 0
	})
	var x, y, row, usedW float64
	var placed []*model
	left := 0
	for _, m := range order {
		if m.offTheBed {
			left++
			continue
		}
		w, d := size(m)
		if x > 0 && x+w > p.X {
			x, y, row = 0, y+row+spacing, 0
		}
		if y+d > p.Y {
			m.offTheBed = true
			left++
			continue
		}
		m.x, m.y = x+w/2, y+d/2
		x, row = x+w+spacing, max(row, d)
		usedW = max(usedW, x-spacing)
		placed = append(placed, m)
	}
	// Die Gruppe mittig auf das Bett schieben.
	dx, dy := (p.X-usedW)/2, (p.Y-(y+row))/2
	for _, m := range placed {
		m.x, m.y = m.x+dx, m.y+dy
	}
	// Was nicht passt, liegt sichtbar rechts neben dem Bett.
	side := p.X + 2*spacing
	for _, m := range order {
		if m.offTheBed {
			w, d := size(m)
			m.x, m.y = side+w/2, d/2
			side += w + spacing
		}
	}
	if left > 0 {
		warnings = append(warnings, fmt.Sprintf("Nicht alles passt zusammen auf eine Platte: %d Modell(e) liegen neben dem Druckbett.", left))
	}
	return
}

// plateOrigin: Lage der Platte i von n im gemeinsamen Koordinatensystem des Slicers.
func plateOrigin(family, i, n int, p Printer) (float64, float64) {
	switch {
	case family == familyBambu:
		// Wie Bambu Studio: Raster mit Wurzel(n) Spalten, 20 % Lücke, Reihen nach unten.
		cols := int(math.Ceil(math.Sqrt(float64(n))))
		return float64(i%cols) * p.X * 1.2, -float64(i/cols) * p.Y * 1.2
	case family == familyPrusa:
		// 3 × 3 Betten; Lücke wie PrusaSlicer 2.9: min(100 mm, 30 % der Diagonale).
		gap := min(100, 0.3*math.Hypot(p.X, p.Y))
		cell := [9][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}, {2, 0}, {2, 1}, {0, 2}, {1, 2}, {2, 2}}[i%9]
		return float64(cell[0]) * (p.X + gap), float64(cell[1]) * (p.Y + gap)
	}
	return 0, 0
}

func escape(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// write3MF schreibt die Datei zuerst daneben und benennt sie erst dann um.
// settings: Projekteinstellungen für Bambu/Orca (nil: keine).
func write3MF(target string, models []*model, p Printer, family int, thumbnail []byte, settings *projectSettings) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(target), "neu-*.tmp")
	if err != nil {
		return errors.New("In diesen Ordner kann nicht geschrieben werden.")
	}
	defer func() {
		tmp.Close()
		if err != nil {
			_ = os.Remove(tmp.Name())
		}
	}()
	z := zip.NewWriter(tmp)
	entry := func(name string, fill func(w io.Writer)) error {
		f, err := z.Create(name)
		if err != nil {
			return err
		}
		w := bufio.NewWriterSize(f, 1<<16)
		fill(w)
		return w.Flush()
	}
	text := func(name, content string) error {
		return entry(name, func(w io.Writer) { io.WriteString(w, content) })
	}
	const head = `<?xml version="1.0" encoding="UTF-8"?>` + "\n"
	thumbRel := ""
	if thumbnail != nil {
		thumbRel = `<Relationship Target="/Metadata/plate_1.png" Id="rel1" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/thumbnail"/>`
		if err = entry("Metadata/plate_1.png", func(w io.Writer) { w.Write(thumbnail) }); err != nil {
			return
		}
	}
	if err = text("[Content_Types].xml", head+`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="model" ContentType="application/vnd.ms-package.3dmanufacturing-3dmodel+xml"/><Default Extension="png" ContentType="image/png"/></Types>`); err != nil {
		return
	}
	if err = text("_rels/.rels", head+`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Target="/3D/3dmodel.model" Id="rel0" Type="http://schemas.microsoft.com/3dmanufacturing/2013/01/3dmodel"/>`+thumbRel+`</Relationships>`); err != nil {
		return
	}
	plates := 1
	for _, m := range models {
		plates = max(plates, m.plate+1)
	}
	err = entry("3D/3dmodel.model", func(w io.Writer) {
		io.WriteString(w, head+`<model unit="millimeter" xml:lang="en-US" xmlns="http://schemas.microsoft.com/3dmanufacturing/core/2015/02" xmlns:BambuStudio="http://schemas.bambulab.com/package/2021">`+"\n")
		if family == familyBambu {
			version := "01.10.00.00"
			if settings != nil && settings.version != "" {
				version = settings.version
			}
			fmt.Fprintf(w, `<metadata name="Application">BambuStudio-%s</metadata><metadata name="BambuStudio:3mfVersion">1</metadata>`+"\n", version)
		}
		io.WriteString(w, "<resources>\n")
		for i, m := range models {
			fmt.Fprintf(w, `<object id="%d" name="%s" type="model"><mesh><vertices>`+"\n", i+1, escape(m.name))
			for _, v := range m.points {
				fmt.Fprintf(w, `<vertex x="%g" y="%g" z="%g"/>`+"\n", v[0], v[1], v[2])
			}
			io.WriteString(w, "</vertices><triangles>\n")
			for _, t := range m.tris {
				fmt.Fprintf(w, `<triangle v1="%d" v2="%d" v3="%d"/>`+"\n", t[0], t[1], t[2])
			}
			io.WriteString(w, "</triangles></mesh></object>\n")
		}
		io.WriteString(w, "</resources>\n<build>\n")
		for i, m := range models {
			ox, oy := plateOrigin(family, m.plate, plates, p)
			rot := "1 0 0 0 1 0 0 0 1"
			if m.turned {
				rot = "0 1 0 -1 0 0 0 0 1"
			}
			fmt.Fprintf(w, `<item objectid="%d" transform="%s %.4f %.4f 0" printable="1"/>`+"\n", i+1, rot, ox+m.x, oy+m.y)
		}
		io.WriteString(w, "</build>\n</model>\n")
	})
	if err != nil {
		return
	}
	if family == familyBambu && settings != nil {
		if err = entry(settingsEntry, func(w io.Writer) { w.Write(settings.data) }); err != nil {
			return
		}
	}
	if family == familyBambu {
		err = entry("Metadata/model_settings.config", func(w io.Writer) {
			io.WriteString(w, head+"<config>\n")
			for i, m := range models {
				fmt.Fprintf(w, `<object id="%d"><metadata key="name" value="%s"/><metadata key="extruder" value="1"/></object>`+"\n", i+1, escape(m.name))
			}
			for plate := 0; plate < plates; plate++ {
				fmt.Fprintf(w, `<plate><metadata key="plater_id" value="%d"/><metadata key="plater_name" value=""/><metadata key="locked" value="false"/>`+"\n", plate+1)
				for i, m := range models {
					if m.plate == plate && !m.offTheBed {
						fmt.Fprintf(w, `<model_instance><metadata key="object_id" value="%d"/><metadata key="instance_id" value="0"/><metadata key="identify_id" value="%d"/></model_instance>`+"\n", i+1, i+1)
					}
				}
				io.WriteString(w, "</plate>\n")
			}
			io.WriteString(w, "</config>\n")
		})
		if err != nil {
			return
		}
	}
	if err = z.Close(); err != nil {
		return
	}
	if err = tmp.Close(); err != nil {
		return
	}
	return os.Rename(tmp.Name(), target)
}

// thumbnailPNG: Vorschaubild für die Bibliothek (erstes Modell).
func thumbnailPNG(file string, tint uint32) []byte {
	img := stlImage(file, 512, tint)
	if img == nil {
		return nil
	}
	var out bytes.Buffer
	if png.Encode(&out, img) != nil {
		return nil
	}
	return out.Bytes()
}
