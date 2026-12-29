// „Ähnlich anwenden“: eine Kopie der 3MF, in der die ähnlichen Farben aus dem
// Bestand stehen. Das Original bleibt unverändert.
package main

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// needKey: dieselben Merkmale, nach denen addNeed zusammenfasst.
func needKey(n Need) Need { n.Grams, n.Mix = 0, ""; return n }

// similarColors: nur was die Anzeige als ähnlich meldet; Fehlendes bleibt.
func similarColors(list []Spool, needs []Need) map[Need]string {
	out := map[Need]string{}
	for _, n := range needs {
		if n.Mix != "" {
			continue
		}
		if m := matchNeed(list, n); m.State == matchSimilar {
			if hex, ok := cleanHex(m.Hex); ok && hex != n.Hex {
				out[needKey(n)] = hex
			}
		}
	}
	return out
}

var (
	colourList  = regexp.MustCompile(`"(?:filament_colour|filament_multi_colour)"\s*:\s*\[[^\]]*\]`)
	quoted      = regexp.MustCompile(`"[^"]*"`)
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

// slotColors: neue Farbe je Filament-Platz (ab 1) laut Projekteinstellungen.
func slotColors(project []byte, colors map[Need]string) map[int]string {
	var doc struct {
		Colors []string `json:"filament_colour"`
		Types  []string `json:"filament_type"`
		Mixed  []string `json:"filament_is_mixed"`
	}
	if json.Unmarshal(project, &doc) != nil {
		return nil
	}
	out, profile := map[int]string{}, filamentPresets(project)
	for i, c := range doc.Colors {
		hex, ok := cleanHex(c)
		if !ok || (i < len(doc.Mixed) && doc.Mixed[i] == "1") {
			continue
		}
		n := Need{Hex: hex}
		if i < len(doc.Types) {
			n.Material = strings.ToUpper(doc.Types[i])
		}
		if v, ok := colors[needKey(n.with(profile[i+1]))]; ok {
			out[i+1] = v
		}
	}
	return out
}

func patchProject(data []byte, slots map[int]string) []byte {
	return colourList.ReplaceAllFunc(data, func(list []byte) []byte {
		head := strings.IndexByte(string(list), '[')
		i := 0
		values := quoted.ReplaceAllStringFunc(string(list[head:]), func(q string) string {
			i++
			if v, ok := slots[i]; ok && len(strings.Fields(q)) == 1 {
				return `"` + recolor(strings.Trim(q, `"`), v) + `"`
			}
			return q
		})
		return append(append([]byte{}, list[:head]...), values...)
	})
}

// patchSlice: bei geslicten Dateien liest die Anzeige die Farben von hier.
func patchSlice(data []byte, slots map[int]string) []byte {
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
			if m[1] != "color" {
				return a
			}
			return `color="` + recolor(m[2], v) + `"`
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
func applyColors(path string, colors map[Need]string) (target string, err error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return "", err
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
	var slots map[int]string
	for _, f := range z.File {
		if strings.EqualFold(f.Name, projectName) {
			data, err := read(f)
			if err != nil {
				return "", err
			}
			slots = slotColors(data, colors)
		}
	}
	if len(slots) == 0 {
		return "", errors.New("In dieser Datei lässt sich keine Farbe ersetzen.")
	}
	target = adjustedName(path)
	out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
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
		var patch func([]byte, map[int]string) []byte
		switch {
		case strings.EqualFold(f.Name, projectName):
			patch = patchProject
		case strings.EqualFold(f.Name, sliceName):
			patch = patchSlice
		}
		if patch == nil {
			if err = w.Copy(f); err != nil { // unverändert, ohne neu zu packen
				return
			}
			continue
		}
		var data []byte
		if data, err = read(f); err != nil {
			return
		}
		var entry io.Writer
		if entry, err = w.CreateHeader(&zip.FileHeader{Name: f.Name, Method: zip.Deflate, Modified: f.Modified}); err != nil {
			return
		}
		if _, err = entry.Write(patch(data, slots)); err != nil {
			return
		}
	}
	err = w.Close()
	return
}
