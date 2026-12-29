// Filament-Profile aus der Bambu-Studio-Installation, für „Ähnlich anwenden“.
package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// profileStore: Profilname → Datei; das erste Verzeichnis hat Vorrang.
type profileStore map[string]string

func loadProfiles(dirs []string) profileStore {
	s := profileStore{}
	for _, dir := range dirs {
		filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".json") {
				return nil
			}
			name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
			if _, ok := s[name]; !ok {
				s[name] = path
			}
			return nil
		})
	}
	return s
}

// resolve setzt ein Profil zusammen: Vorlage ("inherits"), Bausteine ("include"),
// zuletzt die eigenen Werte.
func (s profileStore) resolve(name string, depth int) (map[string][]string, error) {
	path, ok := s[name]
	if !ok || depth > 10 {
		return nil, errors.New("Profil fehlt: " + name)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	str := func(key string) (v string) { json.Unmarshal(raw[key], &v); return v }
	out := map[string][]string{}
	var parents []string
	if p := str("inherits"); p != "" {
		parents = append(parents, p)
	}
	var include []string
	json.Unmarshal(raw["include"], &include)
	for _, p := range append(parents, include...) {
		values, err := s.resolve(p, depth+1)
		if err != nil {
			return nil, err
		}
		for k, v := range values {
			out[k] = v
		}
	}
	for k, v := range raw {
		var list []string
		var one string
		switch {
		case json.Unmarshal(v, &list) == nil:
			out[k] = list
		case json.Unmarshal(v, &one) == nil:
			out[k] = []string{one}
		}
	}
	return out, nil
}

// Angaben über das Profil selbst und die Farbe stammen nicht aus dem Profil.
var notCopied = []string{"name", "type", "inherits", "include", "from", "instantiation", "setting_id", "filament_id",
	"description", "version", "compatible_printers", "compatible_printers_condition", "compatible_prints",
	"compatible_prints_condition", "filament_colour", "filament_multi_colour", "filament_settings_id", "filament_ids"}

// setProfile schreibt das Profil auf den Filament-Platz (ab 1) der Projekteinstellungen.
// project: nur die Listen, n: Zahl der Plätze. Bei Fehler bleibt alles unverändert.
func setProfile(project map[string][]string, n, slot int, name string, values map[string][]string) error {
	index := project["filament_self_index"] // welche Stellen der Variantenlisten zum Platz gehören
	positions := func(length int) []int {
		var out []int
		if length == len(index) && length != n {
			for i, v := range index {
				if v == strconv.Itoa(slot) {
					out = append(out, i)
				}
			}
			return out
		}
		for k := 0; k < length/n; k++ {
			out = append(out, (slot-1)*(length/n)+k)
		}
		return out
	}
	var variants []string
	if list := project["filament_extruder_variant"]; len(list) > 0 && len(list)%n == 0 {
		for _, i := range positions(len(list)) {
			variants = append(variants, list[i])
		}
	}
	own := values["filament_extruder_variant"]
	changes := map[string]map[int]string{}
	for key, old := range project {
		new_, ok := values[key]
		if !ok || len(new_) == 0 || slices.Contains(notCopied, key) || key == "filament_extruder_variant" ||
			len(old) == 0 || len(old)%n != 0 {
			continue
		}
		at := positions(len(old))
		changes[key] = map[int]string{}
		for k, i := range at {
			switch {
			case len(own) > 1 && len(new_) == len(own) && len(at) == len(variants):
				j := slices.Index(own, variants[k]) // nach Düsenvariante, nicht nach Reihenfolge
				if j < 0 {
					return errors.New("Düsenvariante fehlt: " + variants[k])
				}
				changes[key][i] = new_[j]
			case len(new_) == len(at):
				changes[key][i] = new_[k]
			case len(new_) == 1:
				changes[key][i] = new_[0]
			default:
				return errors.New("Profil passt nicht zur Datei: " + key)
			}
		}
	}
	for key, list := range changes {
		for i, v := range list {
			project[key][i] = v
		}
	}
	set := func(key, v string) {
		if list := project[key]; len(list) == n {
			list[slot-1] = v
		}
	}
	set("filament_settings_id", name)
	if id := values["filament_id"]; len(id) == 1 {
		set("filament_ids", id[0])
	}
	// Vermerkte Abweichungen gehörten zum alten Filament (Stelle 0 ist der Prozess).
	for _, key := range []string{"different_settings_to_system", "inherits_group"} {
		if list := project[key]; len(list) == n+2 {
			list[slot] = ""
		}
	}
	return nil
}
