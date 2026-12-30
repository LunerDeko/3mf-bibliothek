// Lagerorte: wo eine Rolle liegt (Kiste oder AMS). Ohne Windows, damit prüfbar.
package main

import (
	"slices"
	"strings"
)

var defaultPlaces = []string{"Kiste 1", "Kiste 2", "Kiste 3", "Kiste 4", "Kiste 5", "AMS 2 Pro 1", "AMS 2 Pro 2", "AMS 2 Pro 3", "AMS3C"}

const noPlace = "-" // Filter "Ohne Ort"

// held: wie viele Rollen an diesem Ort liegen.
func (s *Stock) held(place string) (n int) {
	for _, e := range s.Spools {
		if e.Location == place {
			n += e.Count
		}
	}
	return n
}

// overfull: mehr Rollen am Ort, als er Plätze hat.
func (s *Stock) overfull(place string) bool {
	slots := s.capacity(place)
	return place != "" && slots > 0 && s.held(place) > slots
}

func (s *Stock) places() []string {
	if len(s.Places) == 0 {
		return slices.Clone(defaultPlaces)
	}
	return slices.Clone(s.Places)
}

func (s *Stock) addPlace(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" || name == noPlace || containsFold(s.places(), name) {
		return false
	}
	s.Places = append(s.places(), name)
	return true
}

func (s *Stock) renamePlace(old, name string) bool {
	name = strings.TrimSpace(name)
	list := s.places()
	i := slices.Index(list, old)
	if i < 0 || name == "" || name == noPlace || (!strings.EqualFold(old, name) && containsFold(list, name)) {
		return false
	}
	list[i] = name
	s.Places = list
	s.setInfo(name, s.info(old)) // die Einstellungen ziehen mit um
	if name != old {
		delete(s.PlaceInfo, old)
	}
	for k := range s.Spools {
		if s.Spools[k].Location == old {
			s.Spools[k].Location = name
		}
	}
	return true
}

// deletePlace: die Rollen bleiben, nur ohne Ort. Ein Ort bleibt immer übrig.
func (s *Stock) deletePlace(name string) bool {
	list := s.places()
	if len(list) < 2 || !slices.Contains(list, name) {
		return false
	}
	s.Places = slices.DeleteFunc(list, func(p string) bool { return p == name })
	delete(s.PlaceInfo, name)
	for k := range s.Spools {
		if s.Spools[k].Location == name {
			s.Spools[k].Location, s.Spools[k].Slot = "", 0
		}
	}
	return true
}

// move verlegt n Rollen eines Eintrags; zurück kommt der Eintrag am neuen Ort.
func (s *Stock) move(id, n int, place string) int {
	i := s.index(id)
	if i < 0 || s.Spools[i].Location == place || n <= 0 {
		return id
	}
	e := s.Spools[i]
	if !e.open() && n < e.Count { // nur ein Teil: die übrigen bleiben liegen
		s.Spools[i].Count -= n
		part := e
		part.ID, part.Count, part.Location, part.Slot, part.Barcodes = 0, n, place, 0, nil
		return s.put(part)
	}
	s.Spools[i].Location, s.Spools[i].Slot = place, 0
	return s.settle(id) // dort schon dieselbe volle Rolle: zusammenzählen
}
