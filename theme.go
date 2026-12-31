// Farben und Farbschemas. Ein Schema enthält nur die Abweichungen von "Klassisch".
package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync/atomic"
)

// sharedColors: die gerade gültigen Farben für den Abgleich mit dem Handy.
var sharedColors atomic.Value // map[string]string

func shareColors(t [colorCount]uint32) {
	m := map[string]string{}
	for i, info := range colorInfo {
		m[info.key] = fmt.Sprintf("#%06X", t[i])
	}
	sharedColors.Store(m)
}

// ---- Farben (0xRRGGBB)

const (
	cBack = iota
	cSide
	cCard
	cPreview
	cAccent
	cText
	cExternal // nicht direkt herunterladbar
	cForeign  // "Nicht Meine"
	cHidden   // ausgeblendete Ordner
	cDelete   // Löschen
	cSTL      // STL-Vorschau
	cSelect   // Rahmen der ausgewählten Datei
	cHover    // Rahmen unter der Maus
	// Ab hier: ohne eigene Angabe im Schema aus dessen Farben abgeleitet.
	cOk       // vorrätig
	cSimilar  // ähnliche Farbe
	cLow      // wird knapp
	cMissing  // fehlt, nicht vorrätig
	cOpen     // angebrochen, keine volle Rolle mehr
	cRestLow  // Restbalken rot
	cStep     // Kennzeichen an STEP-Dateien
	cGcode    // Kennzeichen an geslicten Dateien
	cBadge3MF // Kennzeichen an 3MF-Dateien
	cBadgeSTL // Kennzeichen an STL-Dateien
	cBarOrange
	cBarYellow
	cBarGreen
	colorCount
)

var colorInfo = []struct {
	key, label string
	def        uint32
}{
	{"hintergrund", "Hintergrund", 0x242428},
	{"seitenleiste", "Seitenleiste", 0x2D2D31},
	{"kachel", "Kacheln", 0x303035},
	{"vorschau", "Vorschau", 0x5A5A5E},
	{"knopf", "Knöpfe", 0x00AE42},
	{"schrift", "Schrift", 0xEFEFF0},
	{"extern", "Nicht direkt ladbar", 0x2F6FD0},
	{"fremd", "Nicht Meine", 0x7B4FC9},
	{"ausgeblendet", "Ausgeblendete Ordner", 0x151517},
	{"loeschen", "Löschen", 0xA93A3A},
	{"stl", "STL-Vorschau", 0xD0D3D8},
	{"rahmen_auswahl", "Rahmen Auswahl", 0x00AE42},
	{"rahmen_hover", "Rahmen Hover", 0x4DA3FF},
	{"vorraetig", "Vorrätig", 0},
	{"aehnlich", "Ähnliche Farbe", 0},
	{"knapp", "Knapp", 0},
	{"fehlt", "Fehlt / nicht vorrätig", 0},
	{"angebrochen", "Angebrochen", 0},
	{"restbalken", "Balken Rot", 0},
	{"step", "STEP-Kennzeichen", 0},
	{"gcode", "GCODE-Kennzeichen", 0},
	{"3mf", "3MF-Kennzeichen", 0},
	{"stl_kennzeichen", "STL-Kennzeichen", 0},
	{"balken_orange", "Balken Orange", 0},
	{"balken_gelb", "Balken Gelb", 0},
	{"balken_gruen", "Balken Grün", 0},
}

type Scheme struct {
	Name   string            `json:"name"`
	Colors map[string]string `json:"colors,omitempty"`
}

const (
	schemeClassic = "Klassisch"
	schemeModern  = "Modern"
	schemeOwn     = "Meine Farben" // vor den Schemas selbst angepasste Farben
)

var presets = []Scheme{
	{schemeModern, map[string]string{
		"hintergrund": "#111A1C", "seitenleiste": "#172225", "kachel": "#1B272A", "vorschau": "#334951",
		"knopf": "#EAC26A", "schrift": "#E9EEEE", "extern": "#3E6FB5", "fremd": "#7B5FC0",
		"ausgeblendet": "#0A1011", "loeschen": "#B0453F", "stl": "#D0D6D8",
		"rahmen_auswahl": "#EAC26A", "rahmen_hover": "#57CF8B",
	}},
	{schemeClassic, nil},
}

// mix mischt p Prozent von b in a.
func mix(a, b uint32, p uint32) uint32 {
	var out uint32
	for s := 0; s <= 16; s += 8 {
		out |= (((a>>s&255)*(100-p) + (b>>s&255)*p) / 100) << s
	}
	return out
}

// onCard hellt eine Balkenfarbe auf oder dunkelt sie ab, wenn sie der Kachel zu ähnlich ist.
func onCard(c uint32, t [colorCount]uint32) uint32 {
	if colorDistance(fmt.Sprintf("#%06X", c), fmt.Sprintf("#%06X", t[cCard])) < 2*similarColor {
		return mix(c, t[cText], 45)
	}
	return c
}

func themeColors(colors map[string]string) (t [colorCount]uint32) {
	var own [colorCount]bool
	for i, info := range colorInfo {
		t[i] = info.def
		var v uint32
		if _, err := fmt.Sscanf(colors[info.key], "#%06x", &v); err == nil {
			t[i], own[i] = v&0xFFFFFF, true
		}
	}
	// Gelb ist auf hellen Kacheln dunkler, damit man es lesen kann.
	yellow := uint32(0x8A6A00)
	if c := t[cCard]; (c>>16&255)*3+(c>>8&255)*6+(c&255) < 1400 {
		yellow = 0xF2C94C
	}
	red := mix(t[cDelete], t[cText], 35)
	for i, v := range map[int]uint32{cOk: mix(t[cAccent], t[cText], 20), cSimilar: yellow, cLow: red,
		cMissing: red, cOpen: yellow, cRestLow: onCard(0xE5484D, t), cBarOrange: onCard(0xF07B24, t),
		cBarYellow: onCard(0xF2C94C, t), cBarGreen: onCard(0x3FB950, t), cStep: 0xB7791F, cGcode: 0x0F8B8D,
		cBadge3MF: t[cAccent], cBadgeSTL: t[cExternal]} {
		if !own[i] {
			t[i] = v
		}
	}
	return
}

func allSchemes(c Config) []Scheme { return append(slices.Clone(presets), c.Schemes...) }

func findScheme(c Config, name string) (Scheme, bool) {
	list := allSchemes(c)
	if i := slices.IndexFunc(list, func(s Scheme) bool { return strings.EqualFold(s.Name, name) }); i >= 0 {
		return list[i], true
	}
	return Scheme{}, false
}

func isPreset(name string) bool {
	return slices.ContainsFunc(presets, func(s Scheme) bool { return strings.EqualFold(s.Name, name) })
}

func activeScheme(c Config) Scheme {
	if s, ok := findScheme(c, c.Scheme); ok {
		return s
	}
	return presets[0]
}

// schemeChanged: die Farben weichen vom gewählten Schema ab (noch nicht gespeichert).
func schemeChanged(c Config) bool {
	return themeColors(c.Colors) != themeColors(activeScheme(c).Colors)
}

func useScheme(c *Config, name string) {
	if s, ok := findScheme(*c, name); ok {
		c.Scheme, c.Colors = s.Name, maps.Clone(s.Colors)
	}
}

// saveScheme legt die aktuellen Farben unter dem Namen ab; die festen Namen bleiben unberührt.
func saveScheme(c *Config, name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	if isPreset(name) {
		name += " (eigen)"
	}
	s := Scheme{name, maps.Clone(c.Colors)}
	if i := slices.IndexFunc(c.Schemes, func(o Scheme) bool { return strings.EqualFold(o.Name, name) }); i >= 0 {
		c.Schemes[i] = s
	} else {
		c.Schemes = append(c.Schemes, s)
	}
	c.Scheme = name
}

func deleteScheme(c *Config, name string) {
	c.Schemes = slices.DeleteFunc(c.Schemes, func(s Scheme) bool { return s.Name == name })
	if c.Scheme == name {
		useScheme(c, schemeModern)
	}
}

// nextSchemeName schlägt "Mein Schema", "Mein Schema 2", … vor.
func nextSchemeName(c Config) string {
	name := "Mein Schema"
	for n := 2; ; n++ {
		if _, taken := findScheme(c, name); !taken {
			return name
		}
		name = fmt.Sprintf("Mein Schema %d", n)
	}
}

// initScheme: beim ersten Start mit Schemas bleiben selbst angepasste Farben erhalten.
func initScheme(c *Config) {
	if c.Scheme == schemeModern && c.Colors["vorschau"] == "#25343A" { // Standard aus 2.1.1
		c.Colors["vorschau"] = "#334951"
	}
	switch {
	case c.Scheme != "":
	case len(c.Colors) > 0:
		saveScheme(c, schemeOwn)
	default:
		useScheme(c, schemeModern)
	}
}
