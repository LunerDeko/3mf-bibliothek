// Mischfarben (Bambu Studio "Color Mixing"): virtuelle Filamente aus echten Spulen.
package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type mixInfo struct {
	text  string // wie Need.Mix
	parts []Need // die echten Filamente, aus denen gemischt wird
}

type mixPart struct {
	Hex     string
	Percent int
}

// mixes liest die Mischfarben aus project_settings.config, nach Filament-Nummer (ab 1).
func mixes(data []byte) map[int]mixInfo {
	var doc struct {
		Colors     []string `json:"filament_colour"`
		Types      []string `json:"filament_type"`
		Mixed      []string `json:"filament_is_mixed"`
		Components []string `json:"filament_mixed_components"`
		Ratios     []string `json:"filament_mixed_sublayer_ratios"`
	}
	if json.Unmarshal(data, &doc) != nil {
		return nil
	}
	out, profile := map[int]mixInfo{}, filamentPresets(data)
	for i, flag := range doc.Mixed {
		if flag != "1" || i >= len(doc.Components) {
			continue
		}
		var ratios []string
		if i < len(doc.Ratios) {
			ratios = strings.Split(doc.Ratios[i], ",")
		}
		components := strings.Split(doc.Components[i], ",")
		var m mixInfo
		var texts []string
		for k, s := range components {
			n, err := strconv.Atoi(strings.TrimSpace(s))
			if err != nil || n < 1 || n > len(doc.Colors) {
				continue
			}
			hex, ok := cleanHex(doc.Colors[n-1])
			if !ok {
				continue
			}
			share := 1 / float64(len(components)) // ohne Angabe zu gleichen Teilen
			if k < len(ratios) {
				if v, err := strconv.ParseFloat(strings.TrimSpace(ratios[k]), 64); err == nil {
					share = v
				}
			}
			part := Need{Hex: hex}
			if n-1 < len(doc.Types) {
				part.Material = strings.ToUpper(doc.Types[n-1])
			}
			m.parts = append(m.parts, part.with(profile[n]))
			texts = append(texts, fmt.Sprintf("%s:%.0f", hex, share*100))
		}
		if len(texts) > 0 {
			m.text = strings.Join(texts, ",")
			out[i+1] = m
		}
	}
	return out
}

func mixParts(s string) (parts []mixPart) {
	for _, p := range strings.Split(s, ",") {
		if hex, percent, ok := strings.Cut(p, ":"); ok {
			n, _ := strconv.Atoi(percent)
			parts = append(parts, mixPart{hex, n})
		}
	}
	return parts
}

// realFirst stellt die echten Farben vor die Mischfarben.
func realFirst(needs []Need) []Need {
	slices.SortStableFunc(needs, func(a, b Need) int {
		switch {
		case (a.Mix == "") == (b.Mix == ""):
			return 0
		case a.Mix == "":
			return -1
		}
		return 1
	})
	return needs
}

func mixCount(needs []Need) (n int) {
	for _, need := range needs {
		if need.Mix != "" {
			n++
		}
	}
	return n
}

// mixHeader steht in der Anzeige für die Zeile "Mischfarben (n)".
var mixHeader = Need{Mix: "header"}

// panelRows: die Zeilen der Anzeige; Mischfarben nur, wenn aufgeklappt.
func panelRows(needs []Need, open bool) []Need {
	mixed := mixCount(needs)
	if mixed == 0 {
		return needs
	}
	real := len(needs) - mixed
	rows := append(slices.Clone(needs[:real]), mixHeader)
	if open {
		rows = append(rows, needs[real:]...)
	}
	return rows
}
