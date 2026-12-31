// Restbalken in vier Stufen und die benötigte Menge beim Farbabgleich.
package main

import (
	"regexp"
	"strings"
	"sync/atomic"
)

// barSteps: ab wie vielen Gramm auf der Spule der Balken orange, gelb und grün ist.
var barSteps = [3]int{150, 400, 750}

const barStep = 50 // Schrittweite in den Einstellungen

// sharedBars: die gültigen Grenzen für den Abgleich mit dem Handy.
var sharedBars atomic.Value // [3]int

func shareBars(c Config) { sharedBars.Store(c.steps()) }

func (c Config) steps() [3]int {
	s := [3]int{c.BarOrange, c.BarYellow, c.BarGreen}
	for i, def := range barSteps {
		if s[i] <= 0 {
			s[i] = def
		}
	}
	return s
}

// moveStep ändert eine Grenze; die Reihenfolge Orange < Gelb < Grün bleibt.
func moveStep(s [3]int, i, by int) [3]int {
	low, high := barStep, 10000
	if i > 0 {
		low = s[i-1] + barStep
	}
	if i < 2 {
		high = s[i+1] - barStep
	}
	s[i] = max(low, min(high, s[i]+by))
	return s
}

func barColor(rest int, s [3]int) int {
	switch {
	case rest >= s[2]:
		return cBarGreen
	case rest >= s[1]:
		return cBarYellow
	case rest >= s[0]:
		return cBarOrange
	}
	return cRestLow
}

// withUse trägt bei jeder Farbe ein, was die geslicten Platten zusammen brauchen.
func withUse(needs []Need, use []plateUse) []Need {
	total := useOf(use, 0)
	out := make([]Need, len(needs))
	for i, n := range needs {
		g := 0.0
		for _, u := range total {
			if n.Mix == "" && u.Material == n.Material && strings.EqualFold(u.Hex, n.Hex) &&
				(u.Series == "" || n.Series == "" || u.Series == n.Series) {
				g += u.Grams
			}
		}
		if g > 0 {
			n.Grams = g
		}
		out[i] = n
	}
	return out
}

// haveGrams: Gramm der gefundenen (auch ähnlichen) Farbe im Bestand.
func haveGrams(list []Spool, n Need, m Match) (g int) {
	if m.State == matchHave {
		return m.Grams
	}
	for _, e := range list {
		if e.Hex == m.Hex && e.Series == m.Series && e.Brand == m.Brand && (n.Material == "" || sameMaterial(e, n.Material)) {
			g += e.grams()
		}
	}
	return g
}

var numberedPlate = regexp.MustCompile(`(?i)^plate_\d+$`)

// suffixName: der Plattenname aus dem Dateinamen; "plate_3" ist keiner.
func suffixName(suffix string) string {
	name := strings.TrimPrefix(suffix, "_")
	if numberedPlate.MatchString(name) {
		return ""
	}
	return name
}
