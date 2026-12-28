// Farben der Hersteller (Stand 28.12.2026).
// Bambu Lab: Hex-Tabellen von Bambu Lab. Sunlu: Color-Code-Tabellen auf sunlu.com.
// Marswork veröffentlicht keine Farbcodes: dort sind die Werte nur geschätzt (≈).
package main

import "strings"

type filamentColor struct{ Name, Hex string }

type colorSeries struct {
	Name   string
	Colors []filamentColor
}

// series: "Name RRGGBB" je Zeile.
func series(name, list string) colorSeries {
	s := colorSeries{Name: name}
	for _, line := range strings.Split(list, "|") {
		line = strings.TrimSpace(line)
		i := strings.LastIndexByte(line, ' ')
		s.Colors = append(s.Colors, filamentColor{line[:i], "#" + line[i+1:]})
	}
	return s
}

var manufacturerColors = map[string]map[string][]colorSeries{
	"Bambu Lab": {
		"PLA": {
			series("PLA Basic", `Jade White FFFFFF|Black 000000|Beige F7E6DE|Light Gray D1D3D5|Silver A6A9AA|Gray 8E9089|Dark Gray 545454|Blue Gray 5B6579|Red C12E1F|Maroon Red 9D2235|Magenta EC008C|Pink F55A74|Hot Pink F5547C|Orange FF6A13|Pumpkin Orange FF9016|Gold E4BD68|Sunflower Yellow FEC600|Yellow F4EE2A|Bright Green BECF00|Bambu Green 00AE42|Mistletoe Green 3F8E43|Turquoise 00B1B7|Cyan 0086D6|Cobalt Blue 0056B8|Blue 0A2989|Purple 5E43B7|Indigo Purple 482960|Bronze 847D48|Brown 9D432C|Cocoa Brown 6F5034`),
			series("PLA Matte", `Ivory White FFFFFF|Charcoal 000000|Bone White CBC6B8|Ash Gray 9B9EA0|Nardo Gray 757575|Desert Tan E8DBB7|Latte Brown D3B7A7|Caramel AE835B|Terracotta B15533|Dark Brown 7D6556|Dark Chocolate 4D3324|Scarlet Red DE4343|Dark Red BB3D43|Plum 950051|Sakura Pink E8AFCF|Lilac Purple AE96D4|Mandarin Orange F99963|Lemon Yellow F7D959|Apple Green C2E189|Grass Green 61C680|Dark Green 68724D|Ice Blue A3D8E1|Sky Blue 56B7E6|Marine Blue 0078BF|Dark Blue 042F56`),
		},
		"PETG": {
			series("PETG Basic", `White FFFFFF|Black 000000|Gray 7F7E83|Red D6001C|Orange FF671F|Yellow FCE300|Green 009639|Pine Green 034638|Reflex Blue 001489|Navy Blue 0086D6|Misty Blue 688197|Dark Brown 4F2C1D|Dark Beige DBC8B6`),
			series("PETG HF", `White FFFFFF|Black 000000|Gray ADB1B2|Dark Gray 515151|Red BC0900|Orange F75403|Yellow FFD00B|Cream F9DFB9|Lime Green 6EE53C|Green 00AE42|Forest Green 39541A|Lake Blue 1F79E5|Blue 002E96|Peanut Brown 875718`),
		},
		"TPU": {
			series("TPU 95A HF", `White FFFFFF|Black 101820|Gray 898D8D|Red C8102E|Yellow F3E600|Blue 0072CE`),
			series("TPU for AMS", `White FFFFFF|Black 000000|Gray 939393|Red ED0000|Yellow F9EF41|Blue 5898DD|Neon Green 90FF1A`),
		},
	},
	"Sunlu": {
		"PLA":  {series("PLA", `White FFFFFF|Black 000000|Grey 75787B|Red BC2726|Yellow FFF13F|Green 1DAA27|Cyan 00A3E0|Beige F0E0D6|Ceramic F4F9FF|Bone White EEE7D4|Oak C2B29A|Vivid Yellow EAC642|Coffee Brown 623412|Magenta C52E79|Roasted Chestnut 1D0E07|Olive Green 5A6D3D|Sunny Orange ED7334|Midnight 28334A|Klein Blue 1729AB|Lavender Purple 685BC7|Teal 009CA6|Ice Blue 9FECF7|Mint Ice 9DE7D7|Matcha Green BED390|Lemon Yellow FBF9AF|Grapefruit Orange FFBBA4|Sakura Pink FABBCE|Mashed Taro Purple D0B7DA|Burgundy Red 93363D|Matte Gold AC835E|Plum Purple 6D3E5B|Earth Green 3E4827|Dark Teal 003D4C|Cream Yellow E8D88D|Pistachio Green BCE194|Sage Green ABC4B6|Pastel Blue B9D9EB|Lilac CDC3D3|Lilac Pink E8B3C3|Nude Pink D6B9B1|Peach Pink FF9A8D`)},
		"PETG": {series("PETG", `White FFFFFF|Black 000000|Grey 75787B|Red BC2726|Yellow FFF13F|Green 1DAA27|Cyan 00A3E0|Beige F0E0D6|Ceramic F4F9FF|Bone White EEE7D4|Oak C2B29A|Vivid Yellow EAC642|Coffee Brown 623412|Magenta C52E79|Roasted Chestnut 1D0E07|Olive Green 5A6D3D|Sunny Orange ED7334|Klein Blue 1729AB|Lavender Purple 685BC7|Midnight 28334A`)},
		"TPU":  {series("TPU 95A", `White FFFFFF|Black 000000|Grey 75787B|Red BC2726|Green 1DAA27|Sunny Orange ED7334|Azure 008BE4|Transparent White F4F9FF|Transparent Red E4002B|Transparent Green 00BB31|Transparent Blue 0072CE|Transparent Purple 84329B`)},
	},
	"Marswork": {
		"PLA": {
			series("PLA Basic ≈", `White FFFFFF|Black 000000|Gray 8E9089|Dark Gray 545454|Red C12E1F|Maroon Red 9D2235|Magenta EC008C|Pink F55A74|Hot Pink F5547C|Orange FF6A13|Pumpkin Orange FF9016|Yellow F4EE2A|Sunflower Yellow FEC600|Cream F5E6C8|Beige F7E6DE|Green 00AE42|Bright Green BECF00|Volt Green 90FF1A|Seafoam Green 7FD8BE|Forest Green 39541A|Mistletoe Green 3F8E43|Turquoise 21C3C7|Cyan 0086D6|Cobalt Blue 0056B8|Dark Blue 042F56|Purple 5E43B7|Indigo Purple 482960|Brown 9D432C|Cocoa Brown 6F5034`),
			series("PLA Matte ≈", `Black 000000|Ash Grey 9B9EA0|Nardo Gray 757575|Ash Purple 8D8496|Lilac Purple AE96D4|Plum 950051|Sakura Pink E8AFCF|Red DE4343|Burgundy 7A1F2B|Orange F99963|Orange Red E5532D|Lemon Yellow F7D959|Desert Tan E8DBB7|Dark Brown 7D6556|Dark Chocolate 4D3324|Apple Green C2E189|Grass Green 61C680|Dark Green 2F4F32|Pastel Teal 8FCFC6|Ice Blue C8EAF4|Marine Blue 346EB2|Dark Blue 042F56`),
		},
	},
}

// seriesName: "PLA Matte" → "Matte".
func seriesName(material, name string) string {
	name = strings.TrimSuffix(strings.TrimPrefix(name, material), " ≈")
	return strings.TrimSpace(name)
}

// colorsFor: die Farbreihen einer Marke zu einem Material (kann leer sein).
func colorsFor(brand, material string) []colorSeries {
	return manufacturerColors[brand][material]
}
