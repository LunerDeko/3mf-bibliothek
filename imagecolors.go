// Farben aus einem Bildschirmfoto: die großen Flächen werden Hintergrund,
// Seitenleiste und Kacheln, auffällige Farben Knöpfe und Rahmen.
package main

import (
	"image"
	"math"
	"slices"
)

type colorGroup struct {
	color       uint32
	count, left int // Bildpunkte insgesamt und im linken Fünftel
}

// colorGroups fasst fast gleiche Farben zusammen, die häufigste zuerst.
func colorGroups(img image.Image) (list []colorGroup, total, leftTotal int) {
	b := img.Bounds()
	step := max(1, int(math.Sqrt(float64(b.Dx())*float64(b.Dy())/1.5e6)))
	exact := map[uint32]*colorGroup{}
	for y := b.Min.Y; y < b.Max.Y; y += step {
		for x := b.Min.X; x < b.Max.X; x += step {
			r, g, bl, a := img.At(x, y).RGBA()
			if a < 0x8000 { // durchsichtig
				continue
			}
			c := r>>8<<16 | g>>8<<8 | bl>>8
			s := exact[c]
			if s == nil {
				s = &colorGroup{color: c}
				exact[c] = s
			}
			s.count++
			total++
			if x-b.Min.X < b.Dx()/5 {
				s.left++
				leftTotal++
			}
		}
	}
	all := make([]*colorGroup, 0, len(exact))
	for _, s := range exact {
		all = append(all, s)
	}
	slices.SortFunc(all, func(a, b *colorGroup) int {
		if a.count != b.count {
			return b.count - a.count
		}
		return int(a.color) - int(b.color)
	})
	for _, s := range all {
		i := slices.IndexFunc(list, func(o colorGroup) bool { return distance(o.color, s.color) <= 4 })
		switch {
		case i >= 0:
			list[i].count += s.count
			list[i].left += s.left
		case len(list) < 600:
			list = append(list, *s)
		}
	}
	slices.SortStableFunc(list, func(a, b colorGroup) int { return b.count - a.count })
	return list, total, leftTotal
}

// distance: größter Unterschied eines Farbkanals.
func distance(a, b uint32) int {
	d := 0
	for s := 0; s <= 16; s += 8 {
		d = max(d, int(a>>s&255)-int(b>>s&255), int(b>>s&255)-int(a>>s&255))
	}
	return d
}

func luminance(c uint32) float64 {
	part := func(v uint32) float64 {
		f := float64(v&255) / 255
		if f <= 0.04045 {
			return f / 12.92
		}
		return math.Pow((f+0.055)/1.055, 2.4)
	}
	return 0.2126*part(c>>16) + 0.7152*part(c>>8) + 0.0722*part(c)
}

func contrast(a, b uint32) float64 {
	x, y := luminance(a), luminance(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

// chroma: Abstand zwischen größtem und kleinstem Kanal, also wie bunt.
func chroma(c uint32) int {
	r, g, b := int(c>>16&255), int(c>>8&255), int(c&255)
	return max(r, g, b) - min(r, g, b)
}

func colorful(c uint32) bool {
	_, s, v := toHSV(c)
	return s >= 0.4 && v >= 0.4 && chroma(c) >= 70
}

func reddish(c uint32) bool {
	h, _, _ := toHSV(c)
	return h < 14 || h > 344
}

func hueGap(a, b uint32) float64 {
	x, _, _ := toHSV(a)
	y, _, _ := toHSV(b)
	d := math.Abs(x - y)
	return min(d, 360-d)
}

// Grenzen der Vorschau: darunter verschwinden schwarze Teile, darüber weiße.
const darkestPreview, lightestPreview = 0.058, 0.6

// readablePreview hellt zu dunkle Vorschaufarben auf und dunkelt zu helle ab.
func readablePreview(c uint32) uint32 {
	out := c
	for p := uint32(1); p <= 100 && luminance(out) < darkestPreview; p++ {
		out = mix(c, 0xFFFFFF, p)
	}
	for p := uint32(1); p <= 100 && luminance(out) > lightestPreview; p++ {
		out = mix(c, 0, p)
	}
	return out
}

// imageColors liefert die Farben der Oberfläche; added markiert alle, die nicht
// aus dem Bild stammen, sondern dazu passend ergänzt wurden.
func imageColors(img image.Image) (t [colorCount]uint32, added [colorCount]bool, ok bool) {
	list, total, leftTotal := colorGroups(img)
	if total == 0 {
		return
	}
	modern := themeColors(presets[0].Colors)
	t = modern
	have := func(s colorGroup, percent float64) bool { return float64(s.count) >= float64(total)*percent/100 }

	// Hintergrund: unter den großen Flächen die dunkelste, bei hellen Bildern die hellste.
	weighted, weight := 0.0, 0
	for _, s := range list[:min(6, len(list))] {
		weighted += float64(s.count) * luminance(s.color)
		weight += s.count
	}
	isDark := weighted/float64(weight) < 0.25
	back := list[0]
	for _, s := range list {
		big := s.count*100 >= list[0].count*40 || have(s, 12)
		if big && chroma(s.color) < 90 && (isDark == (luminance(s.color) < luminance(back.color))) {
			back = s
		}
	}
	t[cBack] = back.color

	used := []uint32{back.color}
	surface := func(s colorGroup) bool {
		return have(s, 0.7) && chroma(s.color) < 90 && distance(s.color, back.color) <= 90 &&
			!slices.Contains(used, s.color)
	}
	side, sideFound := colorGroup{}, false
	for _, s := range list {
		if s.left > side.left {
			side = s
		}
	}
	sideFound = side.left*4 >= leftTotal && surface(side)
	if sideFound {
		t[cSide] = side.color
		used = append(used, side.color)
	}
	next := func(i int) bool {
		n := slices.IndexFunc(list, surface)
		if n < 0 {
			return false
		}
		t[i] = list[n].color
		used = append(used, list[n].color)
		return true
	}

	// Schrift: die häufigste wenig bunte Farbe, die sich gut abhebt.
	textFound, common := false, 0
	for _, s := range list { // häufigste zuerst
		if have(s, 0.05) && chroma(s.color) < 60 && contrast(s.color, back.color) >= 7 {
			common = max(common, s.count)
			// Unter ähnlich häufigen die kräftigste: blasse Nebentexte zählen nicht.
			if s.count*10 >= common && (!textFound || contrast(s.color, back.color) > contrast(t[cText], back.color)) {
				t[cText], textFound = s.color, true
			}
		}
	}
	if textFound {
		used = append(used, t[cText])
	}
	if !textFound {
		t[cText], added[cText] = 0xEFEFF0, true
		if contrast(0x111111, back.color) > contrast(0xEFEFF0, back.color) {
			t[cText] = 0x111111
		}
	}

	// Kacheln und Vorschau: die nächsten zwei Flächen; die unauffälligere ist die Kachel.
	cards := next(cCard)
	previews := cards && next(cPreview)
	if previews && contrast(t[cPreview], back.color) < contrast(t[cCard], back.color) {
		t[cCard], t[cPreview] = t[cPreview], t[cCard]
	}
	if !cards {
		t[cCard], added[cCard] = mix(back.color, t[cText], 6), true
	}
	if !previews {
		t[cPreview], added[cPreview] = mix(t[cCard], t[cText], 14), true
	}
	if !sideFound {
		t[cSide], added[cSide] = mix(back.color, t[cText], 3), true
	}

	// Knöpfe: die auffälligste Farbe (groß und bunt); Rot nur, wenn es sonst keine gibt.
	best := func(want func(uint32) bool) (uint32, bool) {
		score, color := 0, uint32(0)
		for _, s := range list {
			if have(s, 0.08) && colorful(s.color) && want(s.color) && s.count*chroma(s.color) > score {
				score, color = s.count*chroma(s.color), s.color
			}
		}
		return color, score > 0
	}
	accent, found := best(func(c uint32) bool { return !reddish(c) })
	if !found {
		accent, found = best(func(uint32) bool { return true })
	}
	if found {
		t[cAccent] = accent
	} else {
		added[cAccent] = true
	}
	if red, ok := best(func(c uint32) bool { return reddish(c) && distance(c, t[cAccent]) > 40 }); ok {
		t[cDelete] = red
	} else {
		added[cDelete] = true // Löschen bleibt rot, damit es als Warnung erkennbar ist
	}
	if hover, ok := best(func(c uint32) bool { return !reddish(c) && hueGap(c, t[cAccent]) >= 40 }); ok {
		t[cHover] = hover
	} else {
		t[cHover], added[cHover] = mix(t[cAccent], t[cText], 45), true
	}
	if p := readablePreview(t[cPreview]); p != t[cPreview] {
		t[cPreview], added[cPreview] = p, true
	}
	t[cSelect], added[cSelect] = t[cAccent], true
	t[cHidden], added[cHidden] = mix(back.color, 0, 40), true
	added[cSTL] = true // Farbe der STL-Modelle: hell, auf heller Vorschau dunkel
	if contrast(t[cSTL], t[cPreview]) < 2 {
		t[cSTL] = 0x5A5F66
	}
	return t, added, true
}
