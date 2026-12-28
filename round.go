// Deckung der Pixel für geglättete runde Ecken.
package main

import "math"

// cornerAlpha: Deckkraft (0–255) des Pixels (x, y) einer oberen linken Ecke mit Radius r.
// ring > 0 zeichnet nur einen Rahmen dieser Breite, outside die Fläche außerhalb der Rundung.
func cornerAlpha(x, y, r, ring int, outside bool) byte {
	const n = 4
	hit := 0
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			dx := float64(r) - (float64(x) + (float64(i)+0.5)/n)
			dy := float64(r) - (float64(y) + (float64(j)+0.5)/n)
			d := math.Hypot(dx, dy)
			in := d <= float64(r)
			if ring > 0 {
				in = in && d > float64(r-ring)
			}
			if in != outside {
				hit++
			}
		}
	}
	return byte(hit * 255 / (n * n))
}
