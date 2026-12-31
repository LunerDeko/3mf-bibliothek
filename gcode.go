// Geslicte Dateien (.gcode.3mf) gehören zur gleichnamigen 3MF im selben Ordner
// und teilen sich mit ihr eine Kachel.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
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

// pairGcode ordnet jeder 3MF (Pfad) ihre geslicte Datei zu.
func pairGcode(files []File) map[string]File {
	key := func(f File) string { return strings.ToLower(filepath.Join(f.Sub, stem(f.Name))) }
	sliced := map[string]File{}
	for _, f := range files {
		if isGcode(f.Name) {
			sliced[key(f)] = f
		}
	}
	pairs := map[string]File{}
	for _, f := range files {
		if fileType(f.Name) == type3MF && !isGcode(f.Name) {
			if g, ok := sliced[key(f)]; ok {
				pairs[f.Path] = g
			}
		}
	}
	return pairs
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
		targets[i] = filepath.Join(filepath.Dir(p), newStem+fullExt(p))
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
				name = fmt.Sprintf("%s (%d)%s", stem(name), n, fullExt(name))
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
