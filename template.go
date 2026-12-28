// Projekteinstellungen: Bambu Studio und OrcaSlicer übernehmen Druckplatten nur,
// wenn die 3MF auch Metadata/project_settings.config enthält.
package main

import (
	"archive/zip"
	"encoding/json"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const settingsEntry = "Metadata/project_settings.config"

type projectSettings struct {
	data    []byte
	model   string  // z. B. "Bambu Lab A1"
	version string  // Version des Slicers, der sie geschrieben hat
	x, y, z float64 // Druckbett
}

func parseSettings(data []byte) (projectSettings, bool) {
	var raw struct {
		Area    []string `json:"printable_area"`
		Height  string   `json:"printable_height"`
		Model   string   `json:"printer_model"`
		Version string   `json:"version"`
	}
	if json.Unmarshal(data, &raw) != nil {
		return projectSettings{}, false
	}
	s := projectSettings{data: data, model: raw.Model}
	if versionPattern.MatchString(raw.Version) {
		s.version = raw.Version
	}
	low := [2]float64{math.Inf(1), math.Inf(1)}
	high := [2]float64{math.Inf(-1), math.Inf(-1)}
	for _, corner := range raw.Area { // Ecken wie "256x0"
		a, b, ok := strings.Cut(corner, "x")
		x, errX := strconv.ParseFloat(a, 64)
		y, errY := strconv.ParseFloat(b, 64)
		if !ok || errX != nil || errY != nil {
			return projectSettings{}, false
		}
		low = [2]float64{min(low[0], x), min(low[1], y)}
		high = [2]float64{max(high[0], x), max(high[1], y)}
	}
	s.x, s.y = high[0]-low[0], high[1]-low[1]
	s.z, _ = strconv.ParseFloat(raw.Height, 64)
	return s, s.x >= 50 && s.x <= 2000 && s.y >= 50 && s.y <= 2000
}

var versionPattern = regexp.MustCompile(`^\d+(\.\d+){1,3}$`)

func readSettings(file string) (projectSettings, bool) {
	z, err := zip.OpenReader(file)
	if err != nil {
		return projectSettings{}, false
	}
	defer z.Close()
	for _, f := range z.File {
		if strings.EqualFold(f.Name, settingsEntry) {
			return parseSettings(readEntry(f))
		}
	}
	return projectSettings{}, false
}

func (s projectSettings) sameBed(p Printer) bool {
	return math.Abs(s.x-p.X) <= 2 && math.Abs(s.y-p.Y) <= 2
}

// fits: gleiches Bett, und alle Wörter des Modells stehen im Druckernamen.
func (s projectSettings) fits(p Printer) bool {
	words := strings.Fields(strings.ToLower(p.Name))
	model := strings.Fields(strings.ToLower(s.model))
	if len(model) == 0 || !s.sameBed(p) {
		return false
	}
	for _, w := range model {
		if !slices.Contains(words, w) {
			return false
		}
	}
	return true
}
