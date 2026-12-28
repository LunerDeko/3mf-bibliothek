package main

// API-Einträge der Seitenleiste, N3D-Titel, Sortierung, Profile und gemerkte Downloads.

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

const n3dID = "n3d"

type APIEntry struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// apiList ergänzt N3D, solange es nicht entfernt wurde.
func apiList(list []APIEntry, noN3D bool) []APIEntry {
	if !noN3D && !slices.ContainsFunc(list, func(a APIEntry) bool { return a.ID == n3dID }) {
		list = append([]APIEntry{{n3dID, "N3D Designs"}}, list...)
	}
	return list
}

func newAPI(list []APIEntry) APIEntry {
	for n := 1; ; n++ {
		id, name := fmt.Sprintf("api%d", n), "Neue API"
		if n > 1 {
			name = fmt.Sprintf("Neue API %d", n)
		}
		if !slices.ContainsFunc(list, func(a APIEntry) bool { return a.ID == id }) {
			return APIEntry{id, name}
		}
	}
}

var titleNumber = regexp.MustCompile(`^(\d+)(?:\s*[-–]\s*|\s+)`)

// cleanTitle macht aus "0006 Mega Charizard Y" wie bei den anderen "0006 - Mega Charizard Y".
func cleanTitle(title string) string {
	return titleNumber.ReplaceAllString(strings.TrimSpace(title), "$1 - ")
}

const (
	sortNumberUp = iota
	sortNumberDown
	sortNameUp
	sortNameDown
	sortNewest
)

var shopSortNames = []string{"Nummer ↑", "Nummer ↓", "Name: A–Z", "Name: Z–A", "Neueste zuerst"}

// sortDesigns: Designs ohne Nummer stehen bei der Nummernsortierung am Ende.
func sortDesigns(list []Design, mode int) {
	split := func(d Design) (int, string) {
		t := cleanTitle(d.Title)
		if m := titleNumber.FindStringSubmatch(t); m != nil {
			n, _ := strconv.Atoi(m[1])
			return n, strings.ToLower(t[len(m[0]):])
		}
		return -1, strings.ToLower(t)
	}
	sort.SliceStable(list, func(i, j int) bool {
		a, an := split(list[i])
		b, bn := split(list[j])
		switch mode {
		case sortNewest:
			if x, y := updatedAt(list[i]), updatedAt(list[j]); !x.Equal(y) {
				return x.After(y)
			}
			return a > b
		case sortNameUp:
			return an < bn
		case sortNameDown:
			return an > bn
		}
		if (a < 0) != (b < 0) {
			return b < 0
		}
		if a != b {
			return (a < b) == (mode == sortNumberUp)
		}
		return an < bn
	})
}

// updatedAt: Zeitpunkt der letzten Änderung; ohne Angabe ganz alt.
func updatedAt(d Design) time.Time {
	t, _ := time.Parse(time.RFC3339Nano, d.Updated)
	return t
}

// freshDesigns vergleicht den neuen Katalog mit dem vorigen: "Neu" oder
// "Geändert" je Design. Ohne vorigen Katalog ist nichts neu.
func freshDesigns(old, list []Design) map[string]string {
	fresh := map[string]string{}
	if len(old) == 0 {
		return fresh
	}
	before := map[string]Design{}
	for _, d := range old {
		before[d.Slug] = d
	}
	for _, d := range list {
		o, known := before[d.Slug]
		switch {
		case !known:
			fresh[d.Slug] = "Neu"
		case o.Updated != "" && updatedAt(d).After(updatedAt(o)):
			fresh[d.Slug] = "Geändert"
		}
	}
	return fresh
}

// pinFresh stellt Neues und Geändertes nach vorne, sonst bleibt die Reihenfolge.
func pinFresh(list []Design, fresh map[string]string) {
	sort.SliceStable(list, func(i, j int) bool { return fresh[list[i].Slug] != "" && fresh[list[j].Slug] == "" })
}

type Profile struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type ProfileButton struct {
	Label string // Aufschrift
	Query string // Profilname für die API
	File  string // Namensteil der gespeicherten Datei
	Type  string // "ams", "split", "mc" oder "other"
}

// officialProfiles lässt Community- und Add-on-Profile weg.
func officialProfiles(d Design) []ProfileButton {
	count := map[string]int{}
	var official []Profile
	for _, p := range d.Profiles {
		switch p.Type {
		case "ams", "split", "mc", "other":
			official = append(official, p)
			count[p.Type]++
		}
	}
	var out []ProfileButton
	for _, p := range official {
		b := ProfileButton{Label: strings.ToUpper(p.Type), Query: p.Name, File: p.Type, Type: p.Type}
		if p.Type == "other" || count[p.Type] > 1 {
			b.Label = p.Name
			if _, rest, found := strings.Cut(p.Name, " - "); found {
				b.Label = rest
			}
			b.File = strings.ReplaceAll(strings.ToLower(b.Label), " ", "-")
		}
		out = append(out, b)
	}
	return out
}

// Mark erkennt eine geladene Datei auch nach Umbenennen oder Verschieben wieder.
type Mark struct {
	Size     int64 `json:"size"`
	Modified int64 `json:"modified"`
}

// rememberByName merkt sich Dateien, die noch ihren ursprünglichen Namen tragen.
func rememberByName(marks map[string]Mark, designs []Design, files []File) (changed bool) {
	byName := map[string]File{}
	for _, f := range files {
		byName[strings.ToLower(f.Name)] = f
		if k, ok := fileKey(f.Name); ok {
			byName[k] = f
		}
	}
	for _, d := range designs {
		for _, p := range officialProfiles(d) {
			key := strings.ToLower(fileName(d.Slug, p.File))
			loose, _ := designKey(d, p)
			for _, name := range []string{key, strings.ToLower(saveName(d, p)), loose} {
				if f, ok := byName[name]; ok {
					if marks[key] != (Mark{f.Size, f.Modified}) {
						marks[key], changed = Mark{f.Size, f.Modified}, true
					}
					break
				}
			}
		}
	}
	return
}

// owned liefert die Schlüssel (Dateinamen) aller vorhandenen Downloads.
func owned(marks map[string]Mark, files []File) map[string]bool {
	have, prints := map[string]bool{}, map[Mark]bool{}
	for _, f := range files {
		have[strings.ToLower(f.Name)] = true
		if k, ok := fileKey(f.Name); ok {
			have[k] = true
		}
		prints[Mark{f.Size, f.Modified}] = true
	}
	for name, m := range marks {
		if prints[m] {
			have[name] = true
		}
	}
	return have
}

// pageURL ist die Seite eines Designs auf der N3D-Website.
func pageURL(slug string) string {
	return "https://www.n3dmelbourne.com/design/" + url.PathEscape(slug)
}

// safeLink lässt nur HTTPS-Links zu N3D und MakerWorld in den Browser.
func safeLink(raw string) bool {
	p, err := url.Parse(raw)
	if err != nil || p.Scheme != "https" {
		return false
	}
	switch strings.TrimPrefix(p.Host, "www.") {
	case "n3dmelbourne.com", "makerworld.com":
		return true
	}
	return false
}

// freeDesign: Gratis-Designs gibt es laut N3D-Doku exklusiv auf MakerWorld.
func freeDesign(d Design) bool { return d.Round == "free" }

// splitMine liefert nur die eigenen bzw. nur die fremden Designs.
func splitMine(list []Design, notMine bool) []Design {
	var out []Design
	for _, d := range list {
		if d.Entitled != notMine {
			out = append(out, d)
		}
	}
	return out
}
