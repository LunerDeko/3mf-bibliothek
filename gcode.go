// Geslicte Dateien (.gcode.3mf) gehören zur gleichnamigen 3MF im selben Ordner
// und teilen sich mit ihr eine Kachel.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const gcodeExt = ".gcode.3mf"

func isGcode(name string) bool {
	return len(name) > len(gcodeExt) && strings.EqualFold(name[len(name)-len(gcodeExt):], gcodeExt)
}

// fullExt liefert die Endung; ".gcode.3mf" zählt als eine.
func fullExt(name string) string {
	if isGcode(filepath.Base(name)) {
		return name[len(name)-len(gcodeExt):]
	}
	return filepath.Ext(name)
}

// pairGcode ordnet jeder 3MF (Pfad) ihre geslicten Dateien zu. Bambu Studio
// nennt sie "Dateiname_Plattenname" oder "Dateiname_plate_Nummer"; auch der
// unveränderte Dateiname zählt. Passen mehrere 3MF, gewinnt der längste Name.
func pairGcode(files []File) map[string][]File {
	key := func(sub, name string) string { return strings.ToLower(filepath.Join(sub, name)) }
	projects := map[string]string{}
	for _, f := range files {
		if fileType(f.Name) == type3MF && !isGcode(f.Name) {
			projects[key(f.Sub, stem(f.Name))] = f.Path
		}
	}
	pairs := map[string][]File{}
	for _, f := range files {
		if !isGcode(f.Name) {
			continue
		}
		for name := stem(f.Name); name != ""; {
			if p, ok := projects[key(f.Sub, name)]; ok {
				pairs[p] = append(pairs[p], f)
				break
			}
			name = name[:max(0, strings.LastIndex(name, "_"))]
		}
	}
	return pairs
}

// plateSuffix: was in path hinter dem Namen von first steht ("_plate_2").
func plateSuffix(first, path string) string {
	base, name := stem(filepath.Base(first)), stem(filepath.Base(path))
	if len(name) > len(base) && strings.EqualFold(name[:len(base)], base) && name[len(base)] == '_' {
		return name[len(base):]
	}
	return ""
}

// mergeUse fasst den Verbrauch je Platte zusammen; die spätere Angabe zählt.
func mergeUse(lists ...[]plateUse) []plateUse {
	byPlate := map[int]plateUse{}
	for _, l := range lists {
		for _, p := range l {
			byPlate[p.Plate] = p
		}
	}
	var out []plateUse
	for _, p := range byPlate {
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b plateUse) int { return a.Plate - b.Plate })
	return out
}

// cleanStem entfernt mitgetippte Endungen: Sie werden beim Umbenennen nie geändert.
func cleanStem(old, input string) string {
	endings := []string{strings.ToLower(filepath.Ext(old))}
	if strings.EqualFold(filepath.Ext(old), ".3mf") {
		endings = []string{".3mf", ".gcode"}
	}
	for again := true; again; {
		again, input = false, strings.TrimSpace(input)
		for _, e := range endings {
			if e != "" && strings.HasSuffix(strings.ToLower(input), e) {
				input, again = input[:len(input)-len(e)], true
			}
		}
	}
	return input
}

// renameGroup benennt zusammengehörige Dateien gemeinsam um: alle oder keine.
func renameGroup(paths []string, newStem string) ([]string, error) {
	newStem = cleanStem(paths[0], newStem)
	if err := validName(newStem); err != nil {
		return paths, err
	}
	targets := make([]string, len(paths))
	for i, p := range paths {
		targets[i] = filepath.Join(filepath.Dir(p), newStem+plateSuffix(paths[0], p)+fullExt(p))
		source, err := os.Stat(p)
		if err != nil {
			return paths, errors.New("Das gibt es nicht mehr. Bitte auf „Aktualisieren“ klicken.")
		}
		if other, err := os.Lstat(targets[i]); err == nil && !os.SameFile(source, other) {
			return paths, errors.New("Diesen Namen gibt es schon.")
		}
	}
	for i, p := range paths {
		if _, err := moveTo(p, targets[i]); err != nil {
			for j := range i {
				_, _ = moveTo(targets[j], paths[j])
			}
			return paths, err
		}
	}
	return targets, nil
}

// freeGroup sucht eine gemeinsame Nummer, mit der in dir nichts überschrieben wird.
func freeGroup(dir string, paths []string) []string {
	for n := 1; ; n++ {
		targets, free := make([]string, len(paths)), true
		for i, p := range paths {
			name := filepath.Base(p)
			if n > 1 {
				// Die Nummer steht vor dem Plattennamen, damit alles zusammenbleibt.
				suffix := plateSuffix(paths[0], p)
				base := stem(name)
				name = fmt.Sprintf("%s (%d)%s%s", base[:len(base)-len(suffix)], n, suffix, fullExt(name))
			}
			targets[i] = filepath.Join(dir, name)
			if _, err := os.Lstat(targets[i]); !os.IsNotExist(err) {
				free = false
			}
		}
		if free {
			return targets
		}
	}
}
