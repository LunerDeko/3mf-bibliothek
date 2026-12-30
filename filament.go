// Filament-Bestand: Rollen speichern, per Barcode einbuchen und mit 3MF-Dateien abgleichen.
package main

import (
	"archive/zip"
	"cmp"
	"encoding/json"
	"encoding/xml"
	"io"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

var materials = []string{"PLA", "PETG", "TPU", "ABS", "ASA", "PA", "PC", "PET", "PPA", "PPS", "PVA", "Support"}

// presetSeries: die Sorten, die immer zur Wahl stehen.
var presetSeries = map[string][]string{"PLA": {"Basic", "Matte"}, "PETG": {"Basic", "Matte", "HF"}, "TPU": {"75A"}}

// seriesOf: feste Sorten eines Materials, dazu die im Bestand vorkommenden.
func seriesOf(list []Spool, material string) []string {
	out := slices.Clone(presetSeries[material])
	var more []string
	for _, e := range list {
		if e.Material == material && e.Series != "" && !slices.Contains(out, e.Series) && !slices.Contains(more, e.Series) {
			more = append(more, e.Series)
		}
	}
	slices.Sort(more)
	return append(out, more...)
}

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
	Series   string   `json:"series,omitempty"` // Basic, Matte, HF …
	Color    string   `json:"color"`
	Hex      string   `json:"hex"`
	Diameter float64  `json:"diameter"`
	Weight   int      `json:"weight_g"`
	Rest     int      `json:"rest_g"` // Gramm auf der Spule; weniger als Weight: angebrochen
	Count    int      `json:"count"`
	Note     string   `json:"note,omitempty"`
	Barcodes []string `json:"barcodes,omitempty"`
	UID      string   `json:"uid,omitempty"`      // bleibende Kennung für den Handy-Abgleich
	Location string   `json:"location,omitempty"` // Lagerort, z. B. "Kiste 2"
	Slot     int      `json:"slot,omitempty"`     // Platz im Drucker ab 1, 0: keiner
	Added    int64    `json:"added,omitempty"`    // zuletzt angelegt oder eingescannt, Sekunden seit 1970
}

type Stock struct {
	Spools    []Spool              `json:"spools"`
	Brands    []string             `json:"brands,omitempty"`     // selbst angelegte
	Places    []string             `json:"places,omitempty"`     // Lagerorte; leer: die Vorgabe
	PlaceInfo map[string]PlaceInfo `json:"place_info,omitempty"` // Priorität und Plätze je Ort
}

const maxCount = 9999

func (s Spool) label() string {
	return strings.TrimSpace(s.Brand + " " + s.kind() + " " + s.Color)
}

// kind: Material mit Sorte, z. B. "PLA Matte".
func (s Spool) kind() string { return strings.TrimSpace(s.Material + " " + s.Series) }

// open: angebrochen. Solche Spulen stehen immer einzeln.
func (s Spool) open() bool { return s.Rest < s.Weight }

// grams: was noch von diesem Eintrag da ist.
func (s Spool) grams() int {
	if s.Count == 0 {
		return 0
	}
	return (s.Count-1)*s.Weight + s.Rest
}

func sameColorSpool(a, b Spool) bool {
	return strings.EqualFold(a.Brand, b.Brand) && a.Material == b.Material && a.Series == b.Series && strings.EqualFold(a.Hex, b.Hex)
}

// rollsOf zählt alle Spulen dieser Farbe, volle und angebrochene.
func rollsOf(list []Spool, e Spool) (n int) {
	for _, o := range list {
		if sameColorSpool(o, e) {
			n += o.Count
		}
	}
	return n
}

// normalize ergänzt fehlende Angaben (Bestände aus 2.2.1 kennen keine Restmenge).
func (e *Spool) normalize() {
	if e.Weight <= 0 {
		e.Weight = 1000
	}
	if e.Rest <= 0 || e.Rest > e.Weight {
		e.Rest = e.Weight
	}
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

// put speichert eine Rolle aus dem Formular oder Import. Volle gleiche Rollen
// werden zusammengezählt, angebrochene stehen einzeln. Jeder Barcode gehört zu
// genau einem Eintrag.
func (s *Stock) put(e Spool) int {
	e.normalize()
	if !containsFold(s.brands(), e.Brand) && e.Brand != "" {
		s.Brands = append(s.Brands, e.Brand)
	}
	if e.open() && e.Count > 1 {
		// Von mehreren ist nur eine angebrochen (Bearbeiten) bzw. jede einzeln (neu).
		if i := s.index(e.ID); e.ID != 0 && i >= 0 && !s.Spools[i].open() {
			rest := e
			rest.ID, rest.Rest, rest.Count, rest.Barcodes = 0, e.Weight, e.Count-1, nil
			e.Count = 1
			id := s.put(e)
			s.put(rest)
			return id
		}
		one := e
		one.Count = 1
		for range e.Count - 1 {
			s.put(one)
			one.ID, one.Barcodes = 0, nil
		}
		return s.put(one)
	}
	at := s.index(e.ID)
	if e.ID == 0 && !e.open() {
		at = slices.IndexFunc(s.Spools, func(o Spool) bool {
			return !o.open() && sameColorSpool(o, e) && strings.EqualFold(o.Color, e.Color) && o.Diameter == e.Diameter && o.Weight == e.Weight && o.Location == e.Location && o.Slot == e.Slot
		})
		if at >= 0 {
			old := s.Spools[at]
			e.ID, e.Count = old.ID, min(maxCount, old.Count+e.Count)
			e.Added = max(e.Added, old.Added)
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
		e.UID = s.Spools[at].UID
		s.Spools[at] = e
		return e.ID
	}
	e.ID, e.UID = 1, "" // neue Einträge bekommen beim Abgleich ihre eigene Kennung
	for _, o := range s.Spools {
		e.ID = max(e.ID, o.ID+1)
	}
	s.Spools = append(s.Spools, e)
	return e.ID
}

// add bucht Spulen zu oder ab. Zu einer angebrochenen kommt eine volle als
// eigener Eintrag; zurück kommt der Eintrag, der sich geändert hat.
func (s *Stock) add(id, n int) int {
	i := s.index(id)
	if i < 0 {
		return id
	}
	e := s.Spools[i]
	switch {
	case n > 0 && e.Count > 0 && (e.open() || e.Slot > 0): // ein Platz hält nur eine
		full := e
		full.ID, full.Rest, full.Count, full.Note, full.Location, full.Slot = 0, e.Weight, n, "", "", 0 // die neue liegt noch nirgends
		full.Barcodes = slices.Clone(e.Barcodes)
		return s.put(full)
	case n > 0 && e.Count == 0:
		s.Spools[i].Rest, s.Spools[i].Count = e.Weight, min(maxCount, n)
	default:
		s.Spools[i].Count = max(0, min(maxCount, e.Count+n))
	}
	return id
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
	for i := range s.Spools {
		s.Spools[i].normalize()
	}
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
	orderRecent = iota // Standard
	orderBrand
	orderMaterial
	orderColor
	orderCount
)

var spoolOrders = []string{"Zuletzt hinzugefügt", "Marke", "Material", "Farbe", "Anzahl"}

type spoolFilter struct {
	Term, Material, Brand string
	Series                string // nur zusammen mit Material
	State, Order          int
	Place                 string // Lagerort, noPlace: ohne; filterPrinters, filterStores
	Printers              []string
}

// low: vorhanden, aber zusammen höchstens so viele Gramm wie die Warngrenze.
// Die Grenze wird in Rollen zu je 1000 g eingestellt.
func low(grams, limit int) bool { return limit > 0 && grams > 0 && grams <= limit*1000 }

// gramsOf: Gramm dieser Farbe über alle vollen und angebrochenen Spulen.
func gramsOf(list []Spool, e Spool) (g int) {
	for _, o := range list {
		if sameColorSpool(o, e) {
			g += o.grams()
		}
	}
	return g
}

// hasFull: von dieser Farbe ist noch eine volle Rolle da.
func hasFull(list []Spool, e Spool) bool {
	return slices.ContainsFunc(list, func(o Spool) bool {
		return sameColorSpool(o, e) && o.Count > 0 && !o.open()
	})
}

// atPlace: passt der Ort eines Eintrags zum Filter?
func (f spoolFilter) atPlace(location string) bool {
	switch f.Place {
	case "":
		return true
	case noPlace:
		return location == ""
	case filterPrinters:
		return slices.Contains(f.Printers, location)
	case filterStores:
		return !slices.Contains(f.Printers, location)
	}
	return location == f.Place
}

func filterSpools(list []Spool, f spoolFilter, limit int) []Spool {
	var out []Spool
	term := strings.ToLower(strings.TrimSpace(f.Term))
	for _, e := range list {
		text := strings.ToLower(e.label() + " " + e.Material + " " + e.Note + " " + e.Location + " " + e.Hex + " " + strings.Join(e.Barcodes, " "))
		switch {
		case !strings.Contains(text, term),
			f.Material != "" && e.Material != f.Material,
			f.Series != "" && e.Series != f.Series,
			f.Brand != "" && !strings.EqualFold(e.Brand, f.Brand),
			!f.atPlace(e.Location),
			f.State == stockHave && e.Count == 0,
			f.State == stockEmpty && e.Count > 0,
			f.State == stockLow && (e.Count == 0 || !low(gramsOf(list, e), limit)):
		default:
			out = append(out, e)
		}
	}
	key := func(e Spool) string {
		switch f.Order {
		case orderMaterial:
			return e.kind() + " " + e.Brand + " " + e.Color
		case orderColor:
			return e.Color + " " + e.Brand
		}
		return e.Brand + " " + e.kind() + " " + e.Color
	}
	slices.SortStableFunc(out, func(a, b Spool) int {
		if f.Order == orderRecent { // ohne Zeitpunkt (ältere Einträge) entscheidet die Nummer
			return cmp.Or(cmp.Compare(b.Added, a.Added), cmp.Compare(b.ID, a.ID))
		}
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
	Mix           string  // Mischfarbe: "#RRGGBB:33,#RRGGBB:67", sonst leer
	Series        string  // Sorte laut Filament-Profil, z. B. "Matte"
	Diameter      float64 // 0: unbekannt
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
	project := read("Metadata/project_settings.config")
	if needs := sliceNeeds(read("Metadata/slice_info.config"), mixes(project), filamentPresets(project)); len(needs) > 0 {
		return realFirst(needs)
	}
	return realFirst(projectNeeds(project))
}

func addNeed(list []Need, n Need) []Need {
	for i := range list {
		if o := list[i]; o.Material == n.Material && o.Hex == n.Hex && o.Mix == n.Mix && o.Series == n.Series && o.Diameter == n.Diameter {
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

func sliceNeeds(data []byte, mixed map[int]mixInfo, profile map[int]presetInfo) (needs []Need) {
	var doc struct {
		Plates []struct {
			Filaments []struct {
				ID    int    `xml:"id,attr"`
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
				m := mixed[f.ID]
				needs = addNeed(needs, Need{Material: strings.ToUpper(f.Type), Hex: hex, Grams: g, Mix: m.text}.with(profile[f.ID]))
				for _, part := range m.parts { // die Spulen dahinter braucht man trotzdem
					needs = addNeed(needs, part)
				}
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
	mixed, profile := mixes(data), filamentPresets(data)
	for i, c := range doc.Colors {
		if hex, ok := cleanHex(c); ok {
			n := Need{Hex: hex}
			if i < len(doc.Types) {
				n.Material = strings.ToUpper(doc.Types[i])
			}
			n.Mix = mixed[i+1].text
			needs = addNeed(needs, n.with(profile[i+1]))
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
	Grams        int
	Name         string // Farbe aus dem Bestand
	Other        string // Sorte der Spule, wenn die Datei eine andere nennt
	Series       string // Sorte der ähnlichen Spule
	Hex          string // Farbe der ähnlichen Spule
	Brand        string // deren Marke
}

// sameMaterial: "PETG-CF" aus einer 3MF-Datei ist PETG der Sorte CF.
func sameMaterial(e Spool, wanted string) bool {
	base, fibre, _ := strings.Cut(wanted, "-")
	if fibre != "CF" && fibre != "GF" {
		return e.Material == wanted
	}
	if base == "PA6" || base == "PAHT" {
		base = "PA"
	}
	return e.Material == base && strings.HasSuffix(e.Series, fibre)
}

func matchColor(list []Spool, n Need) Match {
	m := Match{State: matchMissing}
	best := similarColor
	if eyeColors {
		best = eyeSimilar
	}
	known := ""
	for _, e := range list {
		if n.Material != "" && !sameMaterial(e, n.Material) {
			continue
		}
		d := colorDistance(e.Hex, n.Hex)
		if d <= sameColor {
			if e.Count > 0 {
				if m.State != matchHave {
					m = Match{State: matchHave, Name: e.Color, Series: e.Series, Hex: e.Hex, Brand: e.Brand}
				}
				m.Rolls += e.Count
				m.Grams += e.grams()
			} else {
				known = e.Color
			}
			continue
		}
		if eyeColors && d > sameColor {
			d = eyeDistance(e.Hex, n.Hex)
		}
		if m.State != matchHave && e.Count > 0 && d <= best {
			best = d
			m = Match{State: matchSimilar, Rolls: e.Count, Name: e.Color, Series: e.Series, Hex: e.Hex, Brand: e.Brand}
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

// merge übernimmt einen importierten Bestand.
func (s *Stock) merge(in Stock) {
	for _, b := range in.Brands {
		if !containsFold(s.brands(), b) {
			s.Brands = append(s.Brands, b)
		}
	}
	for _, p := range in.Places {
		s.addPlace(p)
	}
	for p, i := range in.PlaceInfo {
		if _, ok := s.PlaceInfo[p]; !ok {
			s.setInfo(p, i)
		}
	}
	for _, e := range in.Spools {
		e.ID = 0
		s.put(e)
	}
}
