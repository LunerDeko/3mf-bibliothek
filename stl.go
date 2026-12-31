// STL-Dateien enthalten kein Vorschaubild, deshalb wird die Form selbst gezeichnet.
package main

import (
	"bufio"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

func isSTL(name string) bool { return strings.EqualFold(filepath.Ext(name), ".stl") }

func isSTEP(name string) bool {
	e := filepath.Ext(name)
	return strings.EqualFold(e, ".step") || strings.EqualFold(e, ".stp")
}

// Dateiarten im Umschalter.
const (
	typeAll = iota
	type3MF
	typeSTL
	typeSTEP
	typeGcode // nur im Umschalter; die Dateiart ist 3MF
)

var typeNames = [...]string{"Alle", "3MF", "STL", "STEP", "GCODE"}

// fileType liefert die Art einer Datei; typeAll heißt: gehört nicht in die Bibliothek.
func fileType(name string) int {
	switch {
	case strings.EqualFold(filepath.Ext(name), ".3mf"):
		return type3MF
	case isSTL(name):
		return typeSTL
	case isSTEP(name):
		return typeSTEP
	}
	return typeAll
}

func typeMatches(name string, filter int) bool {
	return filter == typeAll || fileType(name) == filter || filter == typeGcode && isGcode(name)
}

// stepTwins ordnet STEP-Dateien die gleichnamige STL (sonst 3MF) zu, deren Bild
// sie mitbenutzen. Sie muss im selben Ordner oder wenigstens im selben obersten
// Ordner liegen; bei mehreren gewinnt der ähnlichste Pfad.
func stepTwins(files []File) map[string]File {
	byName := map[string][]File{}
	for _, f := range files {
		if t := fileType(f.Name); t == type3MF || t == typeSTL {
			k := strings.ToLower(stem(f.Name))
			byName[k] = append(byName[k], f)
		}
	}
	twins := map[string]File{}
	for _, f := range files {
		if !isSTEP(f.Name) {
			continue
		}
		best := -1
		for _, c := range byName[strings.ToLower(stem(f.Name))] {
			if score := closeness(f.Sub, c.Sub); score >= 0 {
				score *= 2
				if isSTL(c.Name) {
					score++
				}
				if score > best {
					best, twins[f.Path] = score, c
				}
			}
		}
	}
	return twins
}

// closeness: wie ähnlich zwei Ordner sind; -1: verschiedene oberste Ordner.
func closeness(a, b string) int {
	if strings.EqualFold(a, b) {
		return 1000
	}
	split := func(p string) []string { return strings.Split(filepath.ToSlash(strings.ToLower(p)), "/") }
	x, y := split(a), split(b)
	if x[0] != y[0] {
		return -1
	}
	lead, tail := 0, 0
	for lead < min(len(x), len(y)) && x[lead] == y[lead] {
		lead++
	}
	for tail < min(len(x), len(y))-lead && x[len(x)-1-tail] == y[len(y)-1-tail] {
		tail++
	}
	return lead + tail
}

// filledFolders nennt die Ordner, in denen (auch tiefer) Dateien der gewählten Art
// liegen. nil bei "Alle": dann wird nichts ausgegraut.
func filledFolders(files []File, filter int) map[string]bool {
	if filter == typeAll {
		return nil
	}
	var match []File
	for _, f := range files {
		if typeMatches(f.Name, filter) {
			match = append(match, f)
		}
	}
	filled := map[string]bool{"": true} // "Alle Dateien" bleibt immer wählbar
	for _, d := range dirsWithFiles(match) {
		filled[d] = true
	}
	return filled
}

// typeShown: in den Einstellungen nicht abgewählt.
func typeShown(c Config, t int) bool {
	switch t {
	case type3MF:
		return !c.No3MF
	case typeSTL:
		return !c.NoSTL
	case typeSTEP:
		return c.ShowSTEP
	}
	return true
}

// typeChoices: die Knöpfe im Umschalter. Bei nur einer Dateiart braucht es keine.
func typeChoices(c Config) []int {
	list := []int{typeAll}
	for t := type3MF; t <= typeSTEP; t++ {
		if typeShown(c, t) {
			list = append(list, t)
			if t == type3MF {
				list = append(list, typeGcode)
			}
		}
	}
	if len(list) < 3 {
		return nil
	}
	return list
}

// cleanTypes: mindestens eine Art bleibt sichtbar, der Umschalter zeigt keine ausgeblendete.
func cleanTypes(c *Config) {
	if c.No3MF && c.NoSTL && !c.ShowSTEP {
		c.No3MF, c.NoSTL = false, false
	}
	if !slices.Contains(typeChoices(*c), c.TypeFilter) {
		c.TypeFilter = typeAll
	}
}

type vec [3]float64

// eachTriangle liest binäre und Text-STL, ohne die ganze Datei zu laden.
func eachTriangle(file string, fn func(t [3]vec)) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if info.Size() > 300<<20 {
		return errors.New("zu groß")
	}
	head := make([]byte, 84)
	n, _ := io.ReadFull(f, head)
	if n == 84 {
		count := int64(binary.LittleEndian.Uint32(head[80:]))
		isText := strings.HasPrefix(string(head), "solid")
		if count > 0 && (info.Size() == 84+50*count || (!isText && info.Size() > 84+50*count)) {
			r := bufio.NewReaderSize(f, 1<<16)
			rec := make([]byte, 50)
			for i := int64(0); i < count; i++ {
				if _, err := io.ReadFull(r, rec); err != nil {
					return err
				}
				var t [3]vec
				for v := 0; v < 3; v++ {
					for a := 0; a < 3; a++ {
						t[v][a] = float64(math.Float32frombits(binary.LittleEndian.Uint32(rec[12+v*12+a*4:])))
					}
				}
				fn(t)
			}
			return nil
		}
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	s := bufio.NewScanner(f)
	var t [3]vec
	corner := 0
	for s.Scan() {
		p := strings.Fields(s.Text())
		if len(p) != 4 || p[0] != "vertex" {
			continue
		}
		for a := 0; a < 3; a++ {
			v, err := strconv.ParseFloat(p[a+1], 64)
			if err != nil {
				return err
			}
			t[corner][a] = v
		}
		if corner++; corner == 3 {
			fn(t)
			corner = 0
		}
	}
	return s.Err()
}

// view dreht schräg nach vorne oben: x nach rechts, y nach oben, z = Entfernung.
func view(p vec) vec {
	const turn, tilt = -35 * math.Pi / 180, 30 * math.Pi / 180
	x := p[0]*math.Cos(turn) - p[1]*math.Sin(turn)
	y := p[0]*math.Sin(turn) + p[1]*math.Cos(turn)
	return vec{x, p[2]*math.Cos(tilt) + y*math.Sin(tilt), y*math.Cos(tilt) - p[2]*math.Sin(tilt)}
}

// stlImage zeichnet das Modell einfarbig auf durchsichtigem Grund; nil bei Fehlern.
func stlImage(file string, size int, tint uint32) image.Image {
	low := vec{math.Inf(1), math.Inf(1), math.Inf(1)}
	high := vec{math.Inf(-1), math.Inf(-1), math.Inf(-1)}
	valid := func(t [3]vec) bool {
		for _, v := range t {
			for _, c := range v {
				if math.IsNaN(c) || math.Abs(c) > 1e9 {
					return false
				}
			}
		}
		return true
	}
	if eachTriangle(file, func(t [3]vec) {
		if !valid(t) {
			return
		}
		for _, v := range t {
			p := view(v)
			for a := 0; a < 3; a++ {
				low[a], high[a] = min(low[a], p[a]), max(high[a], p[a])
			}
		}
	}) != nil {
		return nil
	}
	span := max(high[0]-low[0], high[1]-low[1])
	if !(span > 0) {
		return nil
	}
	scale := float64(size) * 0.9 / span
	cx, cy := (low[0]+high[0])/2, (low[1]+high[1])/2
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	depth := make([]float64, size*size)
	for i := range depth {
		depth[i] = math.Inf(1)
	}
	light := vec{-0.35, 0.55, -0.76}
	err := eachTriangle(file, func(t [3]vec) {
		if !valid(t) {
			return
		}
		var p [3]vec
		for i, v := range t {
			q := view(v)
			p[i] = vec{(q[0]-cx)*scale + float64(size)/2, float64(size)/2 - (q[1]-cy)*scale, q[2] * scale}
		}
		a, b := vec{}, vec{}
		for i := 0; i < 3; i++ {
			a[i], b[i] = p[1][i]-p[0][i], p[2][i]-p[0][i]
		}
		n := vec{a[1]*b[2] - a[2]*b[1], -(a[2]*b[0] - a[0]*b[2]), a[0]*b[1] - a[1]*b[0]}
		length := math.Sqrt(n[0]*n[0] + n[1]*n[1] + n[2]*n[2])
		area := a[0]*b[1] - a[1]*b[0]
		if length == 0 || area == 0 {
			return
		}
		if n[2] > 0 { // Normale immer zum Betrachter
			n = vec{-n[0], -n[1], -n[2]}
		}
		lit := 0.55 + 0.45*max(0, (n[0]*light[0]+n[1]*light[1]+n[2]*light[2])/length)
		shade := color.NRGBA{uint8(float64(tint>>16&255) * lit), uint8(float64(tint>>8&255) * lit), uint8(float64(tint&255) * lit), 255}
		x0 := max(0, int(min(p[0][0], p[1][0], p[2][0])))
		x1 := min(size-1, int(max(p[0][0], p[1][0], p[2][0])))
		y0 := max(0, int(min(p[0][1], p[1][1], p[2][1])))
		y1 := min(size-1, int(max(p[0][1], p[1][1], p[2][1])))
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				px, py := float64(x)+0.5-p[0][0], float64(y)+0.5-p[0][1]
				u := (px*b[1] - py*b[0]) / area
				v := (a[0]*py - a[1]*px) / area
				if u < -1e-9 || v < -1e-9 || u+v > 1+1e-9 {
					continue
				}
				z := p[0][2] + u*a[2] + v*b[2]
				if i := y*size + x; z < depth[i] {
					depth[i] = z
					img.SetNRGBA(x, y, shade)
				}
			}
		}
	})
	if err != nil {
		return nil
	}
	return img
}
