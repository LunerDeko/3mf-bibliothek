// „Ähnlich anwenden“: eine Kopie der 3MF, in der die ähnlichen Farben aus dem
// Bestand stehen. Das Original bleibt unverändert.
package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// needKey: dieselben Merkmale, nach denen addNeed zusammenfasst.
func needKey(n Need) Need { n.Grams, n.Mix = 0, ""; return n }

// swap: was ein ähnlicher Vorschlag ersetzt.
type swap struct {
	hex     string
	profile string // z. B. "Bambu PLA Matte"; leer: Profil bleibt
}

// similarSwaps: nur was die Anzeige als ähnlich meldet; Fehlendes bleibt.
func similarSwaps(list []Spool, needs []Need) map[Need]swap {
	out := map[Need]swap{}
	for _, n := range needs {
		if n.Mix != "" {
			continue
		}
		m := matchNeed(list, n)
		if m.State != matchSimilar {
			continue
		}
		hex, ok := cleanHex(m.Hex)
		if !ok {
			continue
		}
		w := swap{hex: hex}
		if m.Other != "" && m.Brand == "Bambu Lab" {
			w.profile = "Bambu " + n.Material + " " + m.Other
		}
		if hex != n.Hex || w.profile != "" {
			out[needKey(n)] = w
		}
	}
	return out
}

var (
	filamentTag = regexp.MustCompile(`<filament\s[^>]*>`)
	xmlAttr     = regexp.MustCompile(`(\w+)="([^"]*)"`)
)

// recolor ersetzt die Farbe, behält aber eine angehängte Deckkraft (#RRGGBBAA).
func recolor(old, hex string) string {
	if t := strings.TrimPrefix(old, "#"); len(t) == 8 {
		return hex + t[6:]
	}
	return hex
}

// slotSwaps: was je Filament-Platz (ab 1) laut Projekteinstellungen zu ersetzen ist.
func slotSwaps(project []byte, swaps map[Need]swap) map[int]swap {
	var doc struct {
		Colors []string `json:"filament_colour"`
		Types  []string `json:"filament_type"`
		Mixed  []string `json:"filament_is_mixed"`
	}
	if json.Unmarshal(project, &doc) != nil {
		return nil
	}
	out, profile := map[int]swap{}, filamentPresets(project)
	for i, c := range doc.Colors {
		hex, ok := cleanHex(c)
		if !ok || (i < len(doc.Mixed) && doc.Mixed[i] == "1") {
			continue
		}
		n := Need{Hex: hex}
		if i < len(doc.Types) {
			n.Material = strings.ToUpper(doc.Types[i])
		}
		if v, ok := swaps[needKey(n.with(profile[i+1]))]; ok {
			out[i+1] = v
		}
	}
	return out
}

// patchProject setzt Farben und Profile. ids: neue Filament-Kennung je Platz,
// skipped: Plätze, bei denen nur die Farbe getauscht werden konnte.
func patchProject(data []byte, slots map[int]swap, store profileStore) (out []byte, ids map[int]string, skipped []string, err error) {
	var doc map[string]json.RawMessage
	if err = json.Unmarshal(data, &doc); err != nil {
		return
	}
	lists := map[string][]string{}
	for k, v := range doc {
		var list []string
		if json.Unmarshal(v, &list) == nil {
			lists[k] = list
		}
	}
	n := len(lists["filament_colour"])
	var printer string
	json.Unmarshal(doc["printer_settings_id"], &printer)
	ids = map[int]string{}
	order := make([]int, 0, len(slots))
	for slot := range slots {
		order = append(order, slot)
	}
	slices.Sort(order)
	for _, slot := range order {
		w := slots[slot]
		for _, key := range []string{"filament_colour", "filament_multi_colour"} {
			if list := lists[key]; slot <= len(list) && len(strings.Fields(list[slot-1])) == 1 {
				list[slot-1] = recolor(list[slot-1], w.hex)
			}
		}
		if w.profile == "" || slot > len(lists["filament_settings_id"]) {
			continue
		}
		// Drucker und Düse wie beim bisherigen Profil: "… @BBL H3C".
		old := lists["filament_settings_id"][slot-1]
		_, suffix, found := strings.Cut(old, "@")
		if !found {
			suffix = "BBL " + strings.TrimSuffix(strings.TrimPrefix(printer, "Bambu Lab "), " 0.4 nozzle")
		}
		name := w.profile + " @" + suffix
		values, e := store.resolve(name, 0)
		if e == nil {
			e = setProfile(lists, n, slot, name, values)
		}
		if e != nil {
			skipped = append(skipped, fmt.Sprintf("Filament %d: %s", slot, name))
			continue
		}
		if id := values["filament_id"]; len(id) == 1 {
			ids[slot] = id[0]
		}
	}
	for k, list := range lists {
		var buf bytes.Buffer
		e := json.NewEncoder(&buf)
		e.SetEscapeHTML(false)
		if err = e.Encode(list); err != nil {
			return
		}
		doc[k] = bytes.TrimSpace(buf.Bytes())
	}
	var buf bytes.Buffer
	e := json.NewEncoder(&buf)
	e.SetEscapeHTML(false)
	e.SetIndent("", "    ")
	err = e.Encode(doc)
	out = buf.Bytes()
	return
}

// patchSlice: bei geslicten Dateien liest die Anzeige die Farben von hier.
func patchSlice(data []byte, slots map[int]swap, ids map[int]string) []byte {
	return filamentTag.ReplaceAllFunc(data, func(tag []byte) []byte {
		id := 0
		for _, a := range xmlAttr.FindAllStringSubmatch(string(tag), -1) {
			if a[1] == "id" {
				id, _ = strconv.Atoi(a[2])
			}
		}
		v, ok := slots[id]
		if !ok {
			return tag
		}
		return []byte(xmlAttr.ReplaceAllStringFunc(string(tag), func(a string) string {
			m := xmlAttr.FindStringSubmatch(a)
			switch {
			case m[1] == "color":
				return `color="` + recolor(m[2], v.hex) + `"`
			case m[1] == "tray_info_idx" && ids[id] != "":
				return `tray_info_idx="` + ids[id] + `"`
			}
			return a
		}))
	})
}

// adjustedName: "Modell (angepasst).3mf", sonst "(angepasst 2)" usw.
func adjustedName(path string) string {
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	for n := 1; ; n++ {
		s := base + " (angepasst)" + ext
		if n > 1 {
			s = fmt.Sprintf("%s (angepasst %d)%s", base, n, ext)
		}
		if _, err := os.Lstat(s); os.IsNotExist(err) {
			return s
		}
	}
}

// applyColors schreibt die angepasste Kopie und liefert ihren Pfad.
func applyColors(path string, swaps map[Need]swap, profileDirs []string) (target string, skipped []string, err error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return "", nil, err
	}
	defer z.Close()
	read := func(f *zip.File) ([]byte, error) {
		r, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer r.Close()
		return io.ReadAll(io.LimitReader(r, 8<<20))
	}
	const projectName, sliceName = "Metadata/project_settings.config", "Metadata/slice_info.config"
	var slots map[int]swap
	var project []byte
	var ids map[int]string
	for _, f := range z.File {
		if !strings.EqualFold(f.Name, projectName) {
			continue
		}
		data, err := read(f)
		if err != nil {
			return "", nil, err
		}
		slots = slotSwaps(data, swaps)
		var store profileStore
		for _, w := range slots {
			if w.profile != "" {
				store = loadProfiles(profileDirs)
				break
			}
		}
		if project, ids, skipped, err = patchProject(data, slots, store); err != nil {
			return "", nil, err
		}
	}
	if len(slots) == 0 {
		return "", nil, errors.New("In dieser Datei lässt sich nichts ersetzen.")
	}
	target = adjustedName(path)
	out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return "", nil, err
	}
	defer func() {
		if e := out.Close(); err == nil {
			err = e
		}
		if err != nil {
			_ = os.Remove(target)
			target = ""
		}
	}()
	w := zip.NewWriter(out)
	for _, f := range z.File {
		isProject, isSlice := strings.EqualFold(f.Name, projectName), strings.EqualFold(f.Name, sliceName)
		if !isProject && !isSlice {
			if err = w.Copy(f); err != nil { // unverändert, ohne neu zu packen
				return
			}
			continue
		}
		data := project
		if isSlice {
			if data, err = read(f); err != nil {
				return
			}
			data = patchSlice(data, slots, ids)
		}
		var entry io.Writer
		if entry, err = w.CreateHeader(&zip.FileHeader{Name: f.Name, Method: zip.Deflate, Modified: f.Modified}); err != nil {
			return
		}
		if _, err = entry.Write(data); err != nil {
			return
		}
	}
	err = w.Close()
	return
}
