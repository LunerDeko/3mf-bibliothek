// Texte und Listen rund um das Löschen mehrerer Dateien und ganzer Ordner.
package main

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
)

const listedNames = 8 // so viele Namen zeigt das Bestätigungsfenster

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// deleteQuestion: Text des Bestätigungsfensters für mehrere Dateien.
func deleteQuestion(names []string, permanent bool) string {
	what := plural(len(names), "Datei", "Dateien")
	text := what + " in den Papierkorb verschieben?"
	if permanent {
		text = what + " endgültig löschen?\nAuf diesem Laufwerk gibt es keinen Papierkorb."
	}
	text += "\n"
	for i, n := range names {
		if i == listedNames {
			text += fmt.Sprintf("\n… und %d weitere", len(names)-listedNames)
			break
		}
		text += "\n•  " + shortName(n)
	}
	return text
}

// shortName kürzt sehr lange Namen in der Mitte, damit sie in eine Zeile passen.
func shortName(name string) string {
	r := []rune(name)
	if len(r) <= 46 {
		return name
	}
	return string(r[:30]) + "…" + string(r[len(r)-15:])
}

// folderQuestion nennt alles, was mit dem Ordner verschwindet, auch Dateien,
// die die Anwendung nicht anzeigt.
func folderQuestion(path string, permanent bool) string {
	files, dirs := 0, 0
	filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil || p == path:
		case d.IsDir():
			dirs++
		default:
			files++
		}
		return nil
	})
	name := shortName(filepath.Base(path))
	text := "Den Ordner „" + name + "“ in den Papierkorb verschieben?"
	if permanent {
		text = "Den Ordner „" + name + "“ endgültig löschen?\nAuf diesem Laufwerk gibt es keinen Papierkorb."
	}
	var inside []string
	if files > 0 {
		inside = append(inside, plural(files, "Datei", "Dateien"))
	}
	if dirs > 0 {
		inside = append(inside, plural(dirs, "Unterordner", "Unterordner"))
	}
	if inside == nil {
		return text + "\n\nDer Ordner ist leer."
	}
	return text + "\n\nEnthalten: " + strings.Join(inside, " und ") + " (auch Dateien, die hier nicht angezeigt werden)."
}
