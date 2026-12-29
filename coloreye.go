// Farbvergleich „wie das Auge“ (CIELAB), in den Einstellungen umschaltbar.
package main

import (
	"math"
	"strconv"
	"strings"
)

// eyeColors spiegelt die Einstellung config.EyeColors.
var eyeColors bool

const eyeSimilar = 30.0 // größter Abstand, der noch als ähnlich gilt

func lab(hex string) (l, a, b float64) {
	n, _ := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	lin := func(v uint64) float64 {
		c := float64(v&255) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	r, g, bl := lin(n>>16), lin(n>>8), lin(n)
	f := func(t float64) float64 {
		if t > 0.008856 {
			return math.Cbrt(t)
		}
		return 7.787*t + 16.0/116
	}
	x := f((0.4124*r + 0.3576*g + 0.1805*bl) / 0.95047)
	y := f(0.2126*r + 0.7152*g + 0.0722*bl)
	z := f((0.0193*r + 0.1192*g + 0.9505*bl) / 1.08883)
	return 116*y - 16, 500 * (x - y), 200 * (y - z)
}

// isGrey: Rot, Grün und Blau liegen höchstens 10 auseinander.
func isGrey(hex string) bool {
	n, _ := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	r, g, b := int(n>>16&255), int(n>>8&255), int(n&255)
	return max(r, g, b)-min(r, g, b) <= 10
}

// eyeDistance: Grau wird nur durch Grau ersetzt, eine Farbe nie durch Grau.
func eyeDistance(x, y string) float64 {
	if isGrey(x) != isGrey(y) {
		return math.Inf(1)
	}
	l1, a1, b1 := lab(x)
	l2, a2, b2 := lab(y)
	return math.Sqrt((l1-l2)*(l1-l2) + (a1-a2)*(a1-a2) + (b1-b2)*(b1-b2))
}
