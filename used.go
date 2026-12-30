// „Gedruckt“: die verbrauchten Gramm eines Drucks vom Bestand abziehen.
package main

import (
	"archive/zip"
	"cmp"
	"encoding/xml"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"
)

// plateUse: was eine geslicte Platte braucht.
type plateUse struct {
	Plate int
	Needs []Need // nur echte Filamente, Mischfarben sind aufgeteilt
}

// readUse liest die Gramm je Platte; leer, wenn die Datei nicht geslict gespeichert ist.
func readUse(path string) []plateUse {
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
	return sliceUse(read("Metadata/slice_info.config"), mixes(project), filamentPresets(project))
}

func sliceUse(data []byte, mixed map[int]mixInfo, profile map[int]presetInfo) (out []plateUse) {
	var doc struct {
		Plates []struct {
			Meta []struct {
				Key   string `xml:"key,attr"`
				Value string `xml:"value,attr"`
			} `xml:"metadata"`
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
	for i, p := range doc.Plates {
		u := plateUse{Plate: i + 1}
		for _, m := range p.Meta {
			if n, err := strconv.Atoi(m.Value); m.Key == "index" && err == nil {
				u.Plate = n
			}
		}
		for _, f := range p.Filaments {
			hex, ok := cleanHex(f.Color)
			g, _ := strconv.ParseFloat(f.Grams, 64)
			if !ok || g <= 0 {
				continue
			}
			m := mixed[f.ID]
			if len(m.parts) == 0 {
				u.Needs = addNeed(u.Needs, Need{Material: strings.ToUpper(f.Type), Hex: hex, Grams: g}.with(profile[f.ID]))
				continue
			}
			shares := mixParts(m.text)
			for k, part := range m.parts {
				if k < len(shares) {
					part.Grams = g * float64(shares[k].Percent) / 100
					u.Needs = addNeed(u.Needs, part)
				}
			}
		}
		if len(u.Needs) > 0 {
			out = append(out, u)
		}
	}
	return out
}

// useOf: eine Platte (ihre Nummer) oder mit 0 alle zusammen.
func useOf(plates []plateUse, plate int) (needs []Need) {
	for _, p := range plates {
		if plate == 0 || p.Plate == plate {
			for _, n := range p.Needs {
				needs = addNeed(needs, n)
			}
		}
	}
	return needs
}

func grams(g float64) int { return max(1, int(math.Round(g))) }

// spoolChoices: die Spulen, die für diese Farbe in Frage kommen, die beste zuerst.
// best ist -1, wenn keine passt.
func spoolChoices(list []Spool, n Need) (out []Spool, best int) {
	for _, e := range list {
		if e.Count > 0 && (n.Material == "" || sameMaterial(e, n.Material)) {
			out = append(out, e)
		}
	}
	rank := func(e Spool) (same, series, shut, loose int, d float64) {
		d = colorDistance(e.Hex, n.Hex)
		flag := func(b bool) int {
			if b {
				return 0
			}
			return 1
		}
		// gleiche Farbe, gleiche Sorte, angebrochen, im AMS
		return flag(d <= sameColor), flag(n.Series == "" || e.Series == n.Series), flag(e.open()), flag(strings.HasPrefix(e.Location, "AMS")), d
	}
	slices.SortStableFunc(out, func(a, b Spool) int {
		as, ar, ao, al, ad := rank(a)
		bs, br, bo, bl, bd := rank(b)
		if as != bs {
			return as - bs
		}
		if as == 1 {
			return cmp.Compare(ad, bd)
		}
		return cmp.Or(ar-br, ao-bo, al-bl, cmp.Compare(ad, bd))
	})
	if len(out) > 0 && colorDistance(out[0].Hex, n.Hex) <= sameColor {
		return out, 0
	}
	if m := matchNeed(list, n); m.State == matchSimilar {
		for i, e := range out {
			if e.Hex == m.Hex && e.Series == m.Series {
				return out, i
			}
		}
	}
	return out, -1
}

// deduct zieht g Gramm von einer Spule des Eintrags ab. Von mehreren vollen wird
// eine angebrochen und steht dann einzeln. id: der betroffene Eintrag;
// short: Gramm, die auf der Spule nicht mehr da waren.
func (s *Stock) deduct(id, g int) (changed, short int) {
	i := s.index(id)
	if i < 0 || g <= 0 || s.Spools[i].Count == 0 {
		return id, max(0, g)
	}
	e := s.Spools[i]
	rest := e.Rest - g
	short = max(0, -rest)
	if e.Count > 1 { // nur bei vollen Rollen
		s.Spools[i].Count--
		if rest <= 0 {
			return id, short
		}
		one := e
		one.ID, one.Count, one.Rest, one.Barcodes = 0, 1, rest, nil
		return s.put(one), 0
	}
	if rest <= 0 {
		s.Spools[i].Count, s.Spools[i].Rest = 0, e.Weight
		return id, short
	}
	s.Spools[i].Rest = rest
	return id, 0
}
