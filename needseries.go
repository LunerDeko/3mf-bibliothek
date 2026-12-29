// Sorte und Durchmesser der Filamente aus dem Projekt einer 3MF-Datei.
package main

import (
	"encoding/json"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type presetInfo struct {
	series   string
	diameter float64 // 0: unbekannt
}

var tpuHardness = regexp.MustCompile(`\b\d{2}[AD]( HF)?\b`)

// seriesOfPreset liest die Sorte aus dem Namen des Filament-Profils, z. B.
// "Bambu PLA Matte @BBL H3C". Nur Sorten, die die App kennt; "Generic PLA" hat keine.
func seriesOfPreset(preset, material string) string {
	name, _, _ := strings.Cut(preset, "@")
	name = strings.TrimSpace(name)
	material = strings.ToUpper(material)
	if strings.Contains(material, "-") || strings.HasPrefix(name, "Bambu Support") {
		return "" // PLA-CF usw. entscheidet schon das Material
	}
	if material == "TPU" {
		if h := tpuHardness.FindString(name); h != "" {
			return h
		}
	}
	known := slices.Clone(presetSeries[material])
	for _, list := range manufacturerColors["Bambu Lab"][material] {
		known = append(known, seriesName(material, list.Name))
	}
	// Die längste passende Sorte: "Silk+" vor "Silk", "for AMS" als Ganzes.
	words, best := " "+strings.ToLower(name)+" ", ""
	for _, s := range known {
		if s != "" && len(s) > len(best) && strings.Contains(words, " "+strings.ToLower(material+" "+s)+" ") {
			best = s
		}
	}
	return best
}

// filamentPresets liest je Filament-Nummer (ab 1) Sorte und Durchmesser.
func filamentPresets(data []byte) map[int]presetInfo {
	var doc struct {
		Types     []string `json:"filament_type"`
		Names     []string `json:"filament_settings_id"`
		Diameters []string `json:"filament_diameter"`
	}
	if json.Unmarshal(data, &doc) != nil {
		return nil
	}
	out := map[int]presetInfo{}
	for i, material := range doc.Types {
		var p presetInfo
		if i < len(doc.Names) {
			p.series = seriesOfPreset(doc.Names[i], material)
		}
		if i < len(doc.Diameters) {
			p.diameter, _ = strconv.ParseFloat(doc.Diameters[i], 64)
		}
		out[i+1] = p
	}
	return out
}

func (n Need) with(p presetInfo) Need {
	n.Series, n.Diameter = p.series, p.diameter
	return n
}

// matchNeed sucht zuerst in derselben Sorte. Passt die Farbe nur in einer
// anderen, steht diese in Match.Other.
func matchNeed(list []Spool, n Need) Match {
	var usable []Spool
	for _, e := range list {
		if n.Diameter == 0 || e.Diameter == 0 || math.Abs(e.Diameter-n.Diameter) < 0.1 {
			usable = append(usable, e)
		}
	}
	if n.Series == "" {
		return matchColor(usable, n)
	}
	var same []Spool
	for _, e := range usable {
		if e.Series == "" || strings.EqualFold(e.Series, n.Series) {
			same = append(same, e)
		}
	}
	mine := matchColor(same, n)
	if mine.State == matchHave {
		return mine
	}
	any := matchColor(usable, n)
	// Dieselbe Farbe in anderer Sorte ist besser als nur eine ähnliche in der richtigen.
	better := any.State == matchHave ||
		(any.State == matchSimilar && mine.State != matchSimilar)
	if !better {
		return mine
	}
	for _, e := range usable {
		if e.Color == any.Name && e.Count > 0 && sameMaterial(e, n.Material) && e.Series != "" && !strings.EqualFold(e.Series, n.Series) {
			any.Other = e.Series
			break
		}
	}
	any.State = matchSimilar
	return any
}
