// Farbrechnung für Hexfeld und Farbwähler.
package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// parseHex liest "#RRGGBB", "RRGGBB" oder die Kurzform "RGB".
func parseHex(s string) (uint32, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return 0, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	return uint32(v), err == nil
}

func hexText(c uint32) string { return fmt.Sprintf("#%06X", c&0xFFFFFF) }

// toHSV: h in [0,360), s und v in [0,1].
func toHSV(c uint32) (h, s, v float64) {
	r, g, b := float64(c>>16&255)/255, float64(c>>8&255)/255, float64(c&255)/255
	v = max(r, g, b)
	d := v - min(r, g, b)
	if v > 0 {
		s = d / v
	}
	switch {
	case d == 0:
	case v == r:
		h = math.Mod((g-b)/d+6, 6)
	case v == g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	return h * 60, s, v
}

func fromHSV(h, s, v float64) uint32 {
	channel := func(n float64) uint32 {
		k := math.Mod(n+h/60, 6)
		return uint32(math.Round((v - v*s*max(0, min(k, 4-k, 1))) * 255))
	}
	return channel(5)<<16 | channel(3)<<8 | channel(1)
}

const recentLimit = 10

// addRecent stellt die Farbe an den Anfang der zuletzt benutzten.
func addRecent(list []string, c uint32) []string {
	name := hexText(c)
	list = slices.DeleteFunc(slices.Clone(list), func(s string) bool { return strings.EqualFold(s, name) })
	list = append([]string{name}, list...)
	return list[:min(len(list), recentLimit)]
}
