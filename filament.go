// Filament-Bestand: Rollen speichern, per Barcode einbuchen und mit 3MF-Dateien abgleichen.
package main

import (
	"archive/zip"
	"encoding/json"
	"encoding/xml"
	"io"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

var materials = []string{"PLA", "PETG", "TPU"}
var presetBrands = []string{"Bambu Lab", "Marswork", "Sunlu"}
var spoolWeights = []int{250, 500, 750, 1000, 2000, 3000, 5000} // Gramm

// diameters: 2,85 mm gibt es hier nur bei TPU.
func diameters(material string) []float64 {
	if material == "TPU" {
		return []float64{1.75, 2.85}
	}
	return []float64{1.75}
}

// Spool: gleiche Rollen stehen in einem Eintrag mit Anzahl.
type Spool struct {
	ID       int      `json:"id"`
	Brand    string   `json:"brand"`
	Material string   `json:"material"`
	Color    string   `json:"color"`
	Hex      string   `json:"hex"`
	Diameter float64  `json:"diameter"`
	Weight   int      `json:"weight_g"`
	Count    int      `json:"count"`
	Note     string   `json:"note,omitempty"`
	Barcodes []string `json:"barcodes,omitempty"`
}

type Stock struct {
	Spools []Spool  `json:"spools"`
	Brands []string `json:"brands,omitempty"` // selbst angelegte
}

const maxCount = 9999

func (s Spool) label() string {
	return strings.TrimSpace(s.Brand + " " + s.Material + " " + s.Color)
}

func (s *Stock) brands() []string {
	list := slices.Clone(presetBrands)
	for _, b := range s.Brands {
		if !containsFold(list, b) {
			list = append(list, b)
		}
	}
	return list
}

func containsFold(list []string, s string) bool {
	return slices.ContainsFunc(list, func(e string) bool { return strings.EqualFold(e, s) })
}

func (s *Stock) index(id int) int {
	return slices.IndexFunc(s.Spools, func(e Spool) bool { return e.ID == id })
}

func (s *Stock) byBarcode(code string) int {
	if code == "" {
		return -1
	}
	return slices.IndexFunc(s.Spools, func(e Spool) bool { return slices.Contains(e.Barcodes, code) })
}

// put speichert eine Rolle aus dem Formular. ID 0 ist neu; eine schon vorhandene
// gleiche Rolle wird dann nur aufgestockt. Jeder Barcode gehört zu genau einer Rolle.
func (s *Stock) put(e Spool) int {
	if !containsFold(s.brands(), e.Brand) && e.Brand != "" {
		s.Brands = append(s.Brands, e.Brand)
	}
	at := s.index(e.ID)
	if e.ID == 0 {
		at = slices.IndexFunc(s.Spools, func(o Spool) bool {
			return strings.EqualFold(o.Brand, e.Brand) && o.Material == e.Material && strings.EqualFold(o.Hex, e.Hex) &&
				strings.EqualFold(o.Color, e.Color) && o.Diameter == e.Diameter && o.Weight == e.Weight
		})
		if at >= 0 {
			old := s.Spools[at]
			e.ID, e.Count = old.ID, min(maxCount, old.Count+e.Count)
			if e.Note == "" {
				e.Note = old.Note
			}
			for _, c := range old.Barcodes {
				if !slices.Contains(e.Barcodes, c) {
					e.Barcodes = append(e.Barcodes, c)
				}
			}
		}
	}
	for i := range s.Spools {
		if i != at {
			s.Spools[i].Barcodes = slices.DeleteFunc(s.Spools[i].Barcodes, func(c string) bool { return slices.Contains(e.Barcodes, c) })
		}
	}
	if at >= 0 {
		s.Spools[at] = e
		return e.ID
	}
	e.ID = 1
	for _, o := range s.Spools {
		e.ID = max(e.ID, o.ID+1)
	}
	s.Spools = append(s.Spools, e)
	return e.ID
}

func (s *Stock) add(id, n int) {
	if i := s.index(id); i >= 0 {
		s.Spools[i].Count = max(0, min(maxCount, s.Spools[i].Count+n))
	}
}

func (s *Stock) delete(id int) {
	s.Spools = slices.DeleteFunc(s.Spools, func(e Spool) bool { return e.ID == id })
}

func loadStock(path string) (Stock, error) {
	var s Stock
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(data, &s)
	return s, err
}

// saveStock schreibt erst daneben und benennt dann um, damit nie eine halbe Datei bleibt.
func saveStock(path string, s Stock) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".neu", data, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".neu", path)
}

func digitsOnly(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
}

// ---- Ansicht

const (
	stockAll = iota
	stockHave
	stockEmpty
	stockLow
)

var stockStates = []string{"Alle", "Vorrätig", "Nicht vorrätig", "Knapp"}

const (
	orderBrand = iota
	orderMaterial
	orderColor
	orderCount
)

var spoolOrders = []string{"Marke", "Material", "Farbe", "Anzahl"}

type spoolFilter struct {
	Term, Material, Brand string
	State, Order          int
}

// low: vorhanden, aber höchstens so viele Rollen wie die Warngrenze.
func low(count, limit int) bool { return limit > 0 && count > 0 && count <= limit }

func filterSpools(list []Spool, f spoolFilter, limit int) []Spool {
	var out []Spool
	term := strings.ToLower(strings.TrimSpace(f.Term))
	for _, e := range list {
		text := strings.ToLower(e.label() + " " + e.Note + " " + e.Hex + " " + strings.Join(e.Barcodes, " "))
		switch {
		case !strings.Contains(text, term),
			f.Material != "" && e.Material != f.Material,
			f.Brand != "" && !strings.EqualFold(e.Brand, f.Brand),
			f.State == stockHave && e.Count == 0,
			f.State == stockEmpty && e.Count > 0,
			f.State == stockLow && !low(e.Count, limit):
		default:
			out = append(out, e)
		}
	}
	key := func(e Spool) string {
		switch f.Order {
		case orderMaterial:
			return e.Material + " " + e.Brand + " " + e.Color
		case orderColor:
			return e.Color + " " + e.Brand
		}
		return e.Brand + " " + e.Material + " " + e.Color
	}
	slices.SortStableFunc(out, func(a, b Spool) int {
		if f.Order == orderCount && a.Count != b.Count {
			return a.Count - b.Count
		}
		return strings.Compare(strings.ToLower(key(a)), strings.ToLower(key(b)))
	})
	return out
}

// ---- Abgleich mit 3MF-Dateien

// Need: ein Filament, das eine 3MF-Datei verwendet.
type Need struct {
	Material, Hex string
	Grams         float64 // nur bei geslicten Dateien
}

// readNeeds liest die Farben: bevorzugt aus dem Slice-Ergebnis (nur wirklich
// benutzte Filamente), sonst alle im Projekt eingerichteten.
func readNeeds(path string) []Need {
	z, err := zip.OpenReader(path)
	if err != nil {
		return nil
	}
	defer z.Close()
	read := func(name string) []byte {
		for _, f := range z.File {
			if strings.EqualFold(f.Name, name) {
				r, err := f.Open()
				if err != nil {
					return nil
				}
				defer r.Close()
				data, _ := io.ReadAll(io.LimitReader(r, 8<<20))
				return data
			}
		}
		return nil
	}
	if needs := sliceNeeds(read("Metadata/slice_info.config")); len(needs) > 0 {
		return needs
	}
	return projectNeeds(read("Metadata/project_settings.config"))
}

func addNeed(list []Need, n Need) []Need {
	for i := range list {
		if list[i].Material == n.Material && list[i].Hex == n.Hex {
			list[i].Grams += n.Grams
			return list
		}
	}
	return append(list, n)
}

// cleanHex nimmt #RRGGBB oder #RRGGBBAA.
func cleanHex(s string) (string, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) == 8 {
		s = s[:6]
	}
	if _, err := strconv.ParseUint(s, 16, 32); err != nil || len(s) != 6 {
		return "", false
	}
	return "#" + strings.ToUpper(s), true
}

func sliceNeeds(data []byte) (needs []Need) {
	var doc struct {
		Plates []struct {
			Filaments []struct {
				Type  string `xml:"type,attr"`
				Color string `xml:"color,attr"`
				Grams string `xml:"used_g,attr"`
			} `xml:"filament"`
		} `xml:"plate"`
	}
	if xml.Unmarshal(data, &doc) != nil {
		return nil
	}
	for _, p := range doc.Plates {
		for _, f := range p.Filaments {
			if hex, ok := cleanHex(f.Color); ok {
				g, _ := strconv.ParseFloat(f.Grams, 64)
				needs = addNeed(needs, Need{Material: strings.ToUpper(f.Type), Hex: hex, Grams: g})
			}
		}
	}
	return needs
}

func projectNeeds(data []byte) (needs []Need) {
	var doc struct {
		Colors []string `json:"filament_colour"`
		Types  []string `json:"filament_type"`
	}
	if json.Unmarshal(data, &doc) != nil {
		return nil
	}
	for i, c := range doc.Colors {
		if hex, ok := cleanHex(c); ok {
			n := Need{Hex: hex}
			if i < len(doc.Types) {
				n.Material = strings.ToUpper(doc.Types[i])
			}
			needs = addNeed(needs, n)
		}
	}
	return needs
}

// colorDistance: gewichteter Abstand, näher am Sehen als reines RGB ("redmean").
func colorDistance(a, b string) float64 {
	rgb := func(s string) (float64, float64, float64) {
		n, _ := strconv.ParseUint(strings.TrimPrefix(s, "#"), 16, 32)
		return float64(n >> 16 & 255), float64(n >> 8 & 255), float64(n & 255)
	}
	r1, g1, b1 := rgb(a)
	r2, g2, b2 := rgb(b)
	mean := (r1 + r2) / 2
	dr, dg, db := r1-r2, g1-g2, b1-b2
	return math.Sqrt((2+mean/256)*dr*dr + 4*dg*dg + (2+(255-mean)/256)*db*db)
}

const (
	sameColor    = 30.0 // gilt als dieselbe Farbe
	similarColor = 100.0
)

const (
	matchHave    = iota // vorrätig
	matchSimilar        // nur eine ähnliche Farbe vorrätig
	matchEmpty          // bekannt, aber keine Rolle mehr da
	matchMissing        // nicht im Bestand
)

type Match struct {
	State, Rolls int
	Name         string // Farbe aus dem Bestand
}

func matchNeed(list []Spool, n Need) Match {
	m := Match{State: matchMissing}
	best := similarColor
	known := ""
	for _, e := range list {
		if n.Material != "" && e.Material != n.Material {
			continue
		}
		d := colorDistance(e.Hex, n.Hex)
		if d <= sameColor {
			if e.Count > 0 {
				if m.State != matchHave {
					m = Match{State: matchHave, Name: e.Color}
				}
				m.Rolls += e.Count
			} else {
				known = e.Color
			}
			continue
		}
		if m.State != matchHave && e.Count > 0 && d <= best {
			best = d
			m = Match{State: matchSimilar, Rolls: e.Count, Name: e.Color}
		}
	}
	if m.State == matchMissing && known != "" {
		return Match{State: matchEmpty, Name: known}
	}
	return m
}

// ---- Raster mit Farbanzeige (n Spalten, p: angeklickte Datei)

// slotOfPanel: rechts neben der Kachel, in der letzten Spalte links davon.
func slotOfPanel(p, n int) int {
	if n > 1 && p%n == n-1 {
		return p - 1
	}
	return p + 1
}

// slotOfCard: Platz der i-ten Datei. Die angeklickte Kachel bleibt stehen.
func slotOfCard(i, p, n int) int {
	panel := slotOfPanel(p, n)
	switch {
	case panel == p-1 && i == p: // Anzeige links davon
		return i
	case panel == p-1 && i == p-1:
		return p + 1
	case i >= panel:
		return i + 1
	}
	return i
}
