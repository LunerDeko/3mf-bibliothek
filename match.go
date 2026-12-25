// Namen nach dem Muster der eigenen Sammlung: "#0025 - Pikachu - AMS.3mf".
package main

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var ownName = regexp.MustCompile(`(?i)^#?\s*(\d{1,4})(?:\s*[-–_]\s*|\s+)(.+?)\s*[-–_]\s*(ams|split|mc)\b.*\.3mf$`)

// plainName macht Namen vergleichbar (ohne Leerzeichen und Satzzeichen).
func plainName(s string) string {
	s = strings.NewReplacer("♂", " m", "♀", " f", "female", "f", "male", "m").Replace(strings.ToLower(s))
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return -1
	}, s)
}

func looseKey(number, name, kind string) string {
	n, _ := strconv.Atoi(number)
	return "n:" + strconv.Itoa(n) + "|" + plainName(name) + "|" + strings.ToLower(kind)
}

// fileKey liest Nummer, Name und Profil aus einem Dateinamen.
func fileKey(name string) (string, bool) {
	m := ownName.FindStringSubmatch(name)
	if m == nil {
		return "", false
	}
	return looseKey(m[1], m[2], m[3]), true
}

// designKey ist das Gegenstück für ein Design; nur bei eindeutigen Profilen.
func designKey(d Design, p ProfileButton) (string, bool) {
	title := cleanTitle(d.Title)
	m := titleNumber.FindStringSubmatch(title)
	if m == nil || (p.File != "ams" && p.File != "split" && p.File != "mc") {
		return "", false
	}
	return looseKey(m[1], title[len(m[0]):], p.File), true
}

func displayTitle(d Design) string {
	title := cleanTitle(d.Title)
	if titleNumber.MatchString(title) {
		return "#" + title
	}
	return title
}

// saveName ist der Dateiname für neue Downloads.
func saveName(d Design, p ProfileButton) string {
	return strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '-'
		}
		return r
	}, displayTitle(d)+" - "+p.Label) + ".3mf"
}

// hasProfile: liegt diese Datei schon in der Sammlung?
func hasProfile(have map[string]bool, d Design, p ProfileButton) bool {
	if have[strings.ToLower(fileName(d.Slug, p.File))] || have[strings.ToLower(saveName(d, p))] {
		return true
	}
	k, ok := designKey(d, p)
	return ok && have[k]
}
