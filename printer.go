// Drucker und Lager: Ein Drucker hat Einheiten (AMS, Spulenhalter) mit Plätzen,
// jede Rolle darin ihren Platz. Verbraucht wird zuerst aus den Druckern.
package main

import (
	"slices"
	"strconv"
	"strings"
)

const (
	kindPrinter = "printer"
	kindStore   = "store"

	filterPrinters = "#drucker" // Filter: alle Drucker
	filterStores   = "#lager"   // Kisten und „Ohne Ort“
)

// Unit: eine Einheit eines Druckers. Square: Viererblöcke als 2×2 statt 1×4.
type Unit struct {
	Slots  int  `json:"slots"`
	Square bool `json:"square,omitempty"`
}

// PlaceInfo: Einstellungen eines Ortes. Slots: Plätze eines Lagerorts (0: keine
// Grenze). Prio stammt aus Beta 2.2.29 und wird nur noch gelesen.
type PlaceInfo struct {
	Kind  string `json:"kind,omitempty"`
	Units []Unit `json:"units,omitempty"`
	Slots int    `json:"slots,omitempty"`
	Prio  int    `json:"prio,omitempty"`
	ID    string `json:"id,omitempty"` // feste Kennung im QR-Code, bleibt beim Umbenennen
}

// info liefert die Einstellungen; ohne eigene sind Orte namens „AMS…“ Drucker.
func (s *Stock) info(place string) PlaceInfo {
	i := s.PlaceInfo[place]
	if i.Kind != "" {
		i.Units = slices.Clone(i.Units)
		return i
	}
	if place != "" && (strings.HasPrefix(place, "AMS") || i.Prio > 0 && i.Prio < 5) {
		n := i.Slots
		if n <= 0 {
			n = 4
		}
		return PlaceInfo{Kind: kindPrinter, Units: []Unit{{Slots: n}}}
	}
	return PlaceInfo{Kind: kindStore, Slots: i.Slots}
}

func (s *Stock) setInfo(place string, i PlaceInfo) {
	if s.PlaceInfo == nil {
		s.PlaceInfo = map[string]PlaceInfo{}
	}
	i.Prio = 0
	if i.ID == "" {
		i.ID = s.PlaceInfo[place].ID
	}
	s.PlaceInfo[place] = i
}

// placeID: die Kennung des Ortes; beim ersten Mal wird sie vergeben.
func (s *Stock) placeID(place string) string {
	i := s.info(place)
	if i.ID == "" {
		i.ID = randomHex(8)
		s.setInfo(place, i)
	}
	return i.ID
}

func (s *Stock) isPrinter(place string) bool { return s.info(place).Kind == kindPrinter }

// printers und stores: die Orte in ihrer Reihenfolge.
func (s *Stock) printers() (out []string) {
	for _, p := range s.places() {
		if s.isPrinter(p) {
			out = append(out, p)
		}
	}
	return out
}

func (s *Stock) stores() (out []string) {
	for _, p := range s.places() {
		if !s.isPrinter(p) {
			out = append(out, p)
		}
	}
	return out
}

func (s *Stock) capacity(place string) (n int) {
	i := s.info(place)
	if i.Kind != kindPrinter {
		return i.Slots
	}
	for _, u := range i.Units {
		n += u.Slots
	}
	return n
}

// slotName: „A1“ – Buchstabe der Einheit und Platz darin.
func (s *Stock) slotName(place string, slot int) string {
	for k, u := range s.info(place).Units {
		if slot <= u.Slots {
			return string(rune('A'+k%26)) + strconv.Itoa(slot)
		}
		slot -= u.Slots
	}
	return ""
}

// placeLabel: Ort eines Eintrags mit Platz, z. B. „H3C · A1“.
func (s *Stock) placeLabel(e Spool) string {
	if e.Slot > 0 {
		if n := s.slotName(e.Location, e.Slot); n != "" {
			return e.Location + " · " + n
		}
	}
	return e.Location
}

// occupant: der Eintrag auf einem Platz, -1: leer.
func (s *Stock) occupant(place string, slot int) int {
	return slices.IndexFunc(s.Spools, func(e Spool) bool { return e.Location == place && e.Slot == slot && e.Count > 0 })
}

// add1 hängt einen Eintrag an, ohne ihn mit gleichen zusammenzulegen.
func (s *Stock) add1(e Spool) int {
	e.ID, e.UID = 1, ""
	for _, o := range s.Spools {
		e.ID = max(e.ID, o.ID+1)
	}
	s.Spools = append(s.Spools, e)
	return e.ID
}

// single trennt von einem Eintrag mit mehreren Rollen eine ab.
func (s *Stock) single(id int) int {
	i := s.index(id)
	if i < 0 || s.Spools[i].Count <= 1 {
		return id
	}
	s.Spools[i].Count--
	one := s.Spools[i]
	one.Count, one.Slot, one.Barcodes = 1, 0, nil
	return s.add1(one)
}

// settle legt eine volle Rolle mit gleichen am selben Ort zusammen.
func (s *Stock) settle(id int) int {
	i := s.index(id)
	if i < 0 || s.Spools[i].open() || s.Spools[i].Slot != 0 {
		return id
	}
	e := s.Spools[i]
	for k, o := range s.Spools {
		if o.ID != e.ID && !o.open() && o.Slot == 0 && o.Location == e.Location && sameColorSpool(o, e) &&
			strings.EqualFold(o.Color, e.Color) && o.Diameter == e.Diameter && o.Weight == e.Weight {
			s.Spools[k].Count = min(maxCount, o.Count+e.Count)
			s.Spools[k].Added = max(o.Added, e.Added)
			for _, c := range e.Barcodes {
				if !slices.Contains(o.Barcodes, c) {
					s.Spools[k].Barcodes = append(s.Spools[k].Barcodes, c)
				}
			}
			s.delete(e.ID)
			return o.ID
		}
	}
	return id
}

// assign legt eine Rolle des Eintrags auf einen Platz. Was dort lag, wandert
// dorthin, wo die neue herkommt.
func (s *Stock) assign(id int, place string, slot int) int {
	i := s.index(id)
	if i < 0 || s.Spools[i].Count == 0 || (s.Spools[i].Location == place && s.Spools[i].Slot == slot) {
		return id
	}
	from, fromSlot, old := s.Spools[i].Location, s.Spools[i].Slot, 0
	if k := s.occupant(place, slot); k >= 0 {
		old = s.Spools[k].ID
	}
	id = s.single(id)
	i = s.index(id)
	s.Spools[i].Location, s.Spools[i].Slot = place, slot
	if k := s.index(old); old != 0 && k >= 0 {
		s.Spools[k].Location, s.Spools[k].Slot = from, fromSlot
		s.settle(old)
	}
	return id
}

// fill gibt Rollen ohne Platz die freien Plätze from..to.
func (s *Stock) fill(place string, from, to int) {
	slot := from
	for {
		for slot <= to && s.occupant(place, slot) >= 0 {
			slot++
		}
		k := slices.IndexFunc(s.Spools, func(e Spool) bool { return e.Location == place && e.Slot == 0 && e.Count > 0 })
		if slot > to || k < 0 {
			return
		}
		id := s.single(s.Spools[k].ID)
		s.Spools[s.index(id)].Slot = slot
	}
}

func (s *Stock) fillSlots(place string) {
	if s.isPrinter(place) {
		s.fill(place, 1, s.capacity(place))
	}
}

// tidy: ein Platz hält genau eine Rolle; ungültige Plätze verfallen.
func (s *Stock) tidy() {
	seen := map[string]bool{}
	var more []Spool
	for i := range s.Spools {
		e := &s.Spools[i]
		if e.Slot == 0 {
			continue
		}
		key := e.Location + "\x00" + strconv.Itoa(e.Slot)
		if e.Count == 0 || e.Slot < 0 || !s.isPrinter(e.Location) || e.Slot > s.capacity(e.Location) || seen[key] {
			e.Slot = 0
			continue
		}
		seen[key] = true
		if e.Count > 1 {
			rest := *e
			rest.Count, rest.Slot, rest.Barcodes = e.Count-1, 0, nil
			more = append(more, rest)
			e.Count = 1
		}
	}
	for _, e := range more {
		s.add1(e)
	}
}

// setUnit ändert die Plätze der Einheit k; slots 0 entfernt sie. Die Rollen
// der folgenden Einheiten behalten ihren Platz darin.
func (s *Stock) setUnit(place string, k, slots int) {
	i := s.info(place)
	if k < 0 || k >= len(i.Units) {
		return
	}
	start := 0
	for _, u := range i.Units[:k] {
		start += u.Slots
	}
	was := i.Units[k].Slots
	for n := range s.Spools {
		e := &s.Spools[n]
		if e.Location != place || e.Slot <= start {
			continue
		}
		switch {
		case e.Slot > start+was:
			e.Slot += slots - was
		case e.Slot > start+slots:
			e.Slot = 0
		}
	}
	if slots == 0 {
		i.Units = slices.Delete(i.Units, k, k+1)
	} else {
		i.Units[k].Slots = slots
	}
	s.setInfo(place, i)
}

func (s *Stock) addUnit(place string, slots int) {
	i := s.info(place)
	i.Units = append(i.Units, Unit{Slots: slots})
	s.setInfo(place, i)
	s.fillSlots(place)
}

// adoptUnit macht aus einem vorhandenen Ort eine Einheit des Druckers.
func (s *Stock) adoptUnit(printer, old string) {
	if printer == old || !s.isPrinter(printer) {
		return
	}
	n := s.capacity(old)
	if n <= 0 {
		n = 4
	}
	start := s.capacity(printer)
	i := s.info(printer)
	i.Units = append(i.Units, Unit{Slots: n})
	s.setInfo(printer, i)
	var moved []int
	for k := range s.Spools {
		if e := &s.Spools[k]; e.Location == old {
			e.Location = printer
			if e.Slot > 0 {
				e.Slot += start
			}
			moved = append(moved, e.ID)
		}
	}
	s.Places = slices.DeleteFunc(s.places(), func(p string) bool { return p == old })
	delete(s.PlaceInfo, old)
	s.fill(printer, start+1, start+n)
}

// ---- Anordnung der Blöcke (unskaliert)

const (
	tileW, tileH = 92, 120
	tileGap      = 8
	blockPad     = 12
	blockW       = 2*blockPad + 4*tileW + 3*tileGap // Viererblock nebeneinander
)

type slotBox struct{ Slot, X, Y, W, H int }

type blockBox struct {
	Unit, X, Y, W, H int
	Slots            []slotBox
}

// blocksFor: 7 und 9 sind ein großer Block, sonst Vierer und der Rest.
func blocksFor(n int) []int {
	if n == 7 || n == 9 {
		return []int{n}
	}
	var out []int
	for ; n > 4; n -= 4 {
		out = append(out, 4)
	}
	return append(out, n)
}

// block ordnet n Plätze ab Nummer first an. whole: die ganze Einheit, dann ist
// auch ein kleiner Block so groß wie ein Viererblock.
func block(n, first int, square, whole bool) blockBox {
	var b blockBox
	at := func(k, x, y int) {
		b.Slots = append(b.Slots, slotBox{Slot: first + k, X: x, Y: y, W: tileW, H: tileH})
	}
	two := 2*tileH + tileGap + 2*blockPad
	switch {
	case n == 7 || n == 9: // versetzt wie in Bambu Studio: 1 unten, 2 oben …
		const step = (tileW + tileGap) / 2
		for k := range n {
			y := blockPad
			if k%2 == 0 {
				y += tileH + tileGap
			}
			at(k, blockPad+k*step, y)
		}
		b.W, b.H = 2*blockPad+(n-1)*step+tileW, two
	case square && (n == 4 || whole):
		for k := range n {
			at(k, blockPad+(k%2)*(tileW+tileGap), blockPad+(k/2)*(tileH+tileGap))
		}
		b.W, b.H = 2*blockPad+2*tileW+tileGap, two
	default:
		width := 2*blockPad + n*tileW + (n-1)*tileGap
		left := blockPad
		if whole && n < 4 {
			left += (blockW - width) / 2
			width = blockW
		}
		for k := range n {
			at(k, left+k*(tileW+tileGap), blockPad)
		}
		b.W, b.H = width, tileH+2*blockPad
	}
	return b
}

// layoutUnits ordnet die Blöcke zu zweit untereinander an (1 über 2, rechts
// daneben 3 über 4) und beginnt ein neues Paar Zeilen, wenn maxWidth nicht reicht.
func layoutUnits(units []Unit, maxWidth int) (out []blockBox, width, height int) {
	const between = 14
	var all []blockBox
	first := 1
	for k, u := range units {
		parts := blocksFor(u.Slots)
		for _, n := range parts {
			b := block(n, first, u.Square, len(parts) == 1)
			b.Unit = k
			all = append(all, b)
			first += n
		}
	}
	colWidth := func(i int) int { // Breite der Spalte ab Block i
		w := all[i].W
		if i+1 < len(all) {
			w = max(w, all[i+1].W)
		}
		return w
	}
	for i := 0; i < len(all); {
		// Wie viele Spalten passen nebeneinander?
		end, x := i, 0
		for end < len(all) && (end == i || x+colWidth(end) <= maxWidth) {
			x += colWidth(end) + between
			end += 2
		}
		end = min(end, len(all))
		top, bottom := 0, 0
		for k := i; k < end; k += 2 {
			top = max(top, all[k].H)
			if k+1 < end {
				bottom = max(bottom, all[k+1].H)
			}
		}
		x = 0
		for k := i; k < end; k += 2 {
			w := colWidth(k)
			for n := k; n < min(k+2, end); n++ {
				b := all[n]
				b.X, b.Y = x+(w-b.W)/2, height
				if n > k {
					b.Y += top + between
				}
				b.Slots = slices.Clone(b.Slots)
				for j := range b.Slots {
					b.Slots[j].X += b.X
					b.Slots[j].Y += b.Y
				}
				out = append(out, b)
			}
			width = max(width, x+w)
			x += w + between
		}
		height += top + between
		if bottom > 0 {
			height += bottom + between
		}
		i = end
	}
	return out, width, max(0, height-between)
}

// flowCards setzt Kästen nebeneinander, solange Platz ist. Alle Kästen einer
// Zeile werden so hoch wie der höchste.
func flowCards(widths, heights []int, avail, gap int) (out []blockBox, height int) {
	for i := 0; i < len(widths); {
		end, x, tall := i, 0, 0
		for end < len(widths) && (end == i || x+widths[end] <= avail) {
			x += widths[end] + gap
			tall = max(tall, heights[end])
			end++
		}
		x = 0
		for ; i < end; i++ {
			out = append(out, blockBox{X: x, Y: height, W: widths[i], H: tall})
			x += widths[i] + gap
		}
		height += tall + gap
	}
	return out, height
}

// moveUnit hängt die Einheit k mit ihren Rollen an einen anderen Drucker.
func (s *Stock) moveUnit(from string, k int, to string) {
	i := s.info(from)
	if from == to || k < 0 || k >= len(i.Units) || !s.isPrinter(to) {
		return
	}
	start := 0
	for _, u := range i.Units[:k] {
		start += u.Slots
	}
	unit, offset := i.Units[k], s.capacity(to)
	for n := range s.Spools {
		if e := &s.Spools[n]; e.Location == from && e.Slot > start && e.Slot <= start+unit.Slots {
			e.Location, e.Slot = to, offset+e.Slot-start
		}
	}
	s.setUnit(from, k, 0)
	t := s.info(to)
	t.Units = append(t.Units, unit)
	s.setInfo(to, t)
}
