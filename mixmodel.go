// Farbmischung wie im Color Mixing von Bambu Studio: das Modell "filament-mixer"
// von Justin Hayes (MIT, siehe mixmodel_data.go).
package main

import (
	"fmt"
	"strconv"
	"strings"
)

// mixTwo mischt b mit Anteil t (0..1) in a.
func mixTwo(a, b [3]float64, t float64) [3]float64 {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	x := [7]float64{a[0], a[1], a[2], b[0], b[1], b[2], t}
	sum := mixIntercept
	for i, powers := range mixPowers {
		v := 1.0
		for j, e := range powers {
			for range e {
				v *= x[j]
			}
		}
		for c := range sum {
			sum[c] += v * mixCoef[i][c]
		}
	}
	for c := range sum {
		sum[c] = float64(int(max(0, min(255, sum[c]))))
	}
	return sum
}

// mixColor mischt Farben (#RRGGBB) nach Anteilen; Anteile 0 zählen nicht.
func mixColor(hexes []string, shares []int) (string, bool) {
	var out [3]float64
	total := 0
	for i, h := range hexes {
		n, err := strconv.ParseUint(strings.TrimPrefix(h, "#"), 16, 32)
		if i >= len(shares) || shares[i] <= 0 || err != nil {
			continue
		}
		c := [3]float64{float64(n >> 16 & 255), float64(n >> 8 & 255), float64(n & 255)}
		total += shares[i]
		out = mixTwo(out, c, float64(shares[i])/float64(total)) // erste Farbe: t = 1
	}
	if total == 0 {
		return "", false
	}
	return fmt.Sprintf("#%02X%02X%02X", int(out[0]), int(out[1]), int(out[2])), true
}
