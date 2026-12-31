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
	Name  string // Plattenname aus Bambu Studio, oft leer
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
	use := sliceUse(read("Metadata/slice_info.config"), mixes(project), filamentPresets(project))
	names := plateNames(read("Metadata/model_settings.config"))
	for i := range use {
		use[i].Name = names[use[i].Plate]
	}
	return use
}

// plateNames: Plattennummer → Name, wie in Bambu Studio vergeben.
func plateNames(data []byte) map[int]string {
	var doc struct {
		Plates []struct {
			Meta []struct {
				Key   string `xml:"key,attr"`
				Value string `xml:"value,attr"`
			} `xml:"metadata"`
		} `xml:"plate"`
	}
	names := map[int]string{}
	if xml.Unmarshal(data, &doc) != nil {
		return names
	}
	for _, p := range doc.Plates {
		id, name := 0, ""
		for _, m := range p.Meta {
			switch m.Key {
			case "plater_id":
				id, _ = strconv.Atoi(m.Value)
			case "plater_name":
				name = strings.TrimSpace(m.Value)
			}
		}
		if name != "" {
			names[id] = name
		}
	}
	return names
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
func (s *Stock) spoolChoices(n Need) (out []Spool, best int) {
	list := s.Spools
	for _, e := range list {
		if e.Count > 0 && (n.Material == "" || sameMaterial(e, n.Material)) {
			out = append(out, e)
		}
	}
	flag := func(b bool) int {
		if b {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(out, func(a, b Spool) int {
		ad, bd := colorDistance(a.Hex, n.Hex), colorDistance(b.Hex, n.Hex)
		as, bs := flag(ad <= sameColor), flag(bd <= sameColor)
		if as != bs {
			return as - bs
		}
		if as == 1 {
			return cmp.Or(cmp.Compare(ad, bd), s.spoolOrder(a, b))
		}
		series := func(e Spool) int { return flag(n.Series == "" || e.Series == n.Series) }
		return cmp.Or(flag(ad < 1)-flag(bd < 1), series(a)-series(b), s.spoolOrder(a, b), cmp.Compare(ad, bd))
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

// spoolOrder: verbraucht wird zuerst aus den Druckern, dann aus dem Lager; darin
// erst Angebrochenes, dann eine volle Rolle.
func (s *Stock) spoolOrder(a, b Spool) int {
	rank := func(e Spool) int {
		r := 2
		if e.Location != "" && s.isPrinter(e.Location) {
			r = 0
		}
		if !e.open() {
			r++
		}
		return r
	}
	return rank(a) - rank(b)
}

// usage: was bei einem Eintrag abgezogen wurde.
type usage struct {
	id, grams, rest int // rest: danach auf der Spule, 0: leer
}

// consume zieht g Gramm ab, zuerst von der gewählten Spule. Reicht sie nicht,
// geht es mit derselben Farbe in der Reihenfolge von spoolOrder weiter.
// short: was nirgends mehr da war.
func (s *Stock) consume(id, g int) (used []usage, short int) {
	i := s.index(id)
	if i < 0 {
		return nil, g
	}
	first := s.Spools[i]
	for g > 0 {
		if i := s.index(id); i < 0 || s.Spools[i].Count == 0 {
			var next []Spool
			for _, e := range s.Spools {
				if e.Count > 0 && e.Diameter == first.Diameter && sameColorSpool(e, first) {
					next = append(next, e)
				}
			}
			if len(next) == 0 {
				break
			}
			slices.SortStableFunc(next, s.spoolOrder)
			id = next[0].ID
		}
		before := s.Spools[s.index(id)]
		changed, over := s.deduct(id, g)
		u := usage{id: changed, grams: g - over}
		if u.grams < before.Rest { // sonst ist die Rolle leer
			u.rest = before.Rest - u.grams
		}
		used = append(used, u)
		g = over
		if u.rest > 0 {
			break
		}
	}
	return used, g
}
