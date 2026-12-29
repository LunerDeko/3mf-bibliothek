// Farben der Hersteller (Stand 29.12.2026).
// Bambu Lab: Hex-Tabellen und filaments_color_codes.json aus Bambu Studio. Sunlu: Color-Code-Tabellen auf sunlu.com.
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
			series("PLA Basic", `Jade White FFFFFF|Black 000000|Beige F7E6DE|Light Gray D1D3D5|Silver A6A9AA|Gray 8E9089|Dark Gray 545454|Blue Gray 5B6579|Red C12E1F|Maroon Red 9D2235|Magenta EC008C|Pink F55A74|Hot Pink F5547C|Orange FF6A13|Pumpkin Orange FF9016|Gold E4BD68|Sunflower Yellow FEC600|Yellow F4EE2A|Bright Green BECF00|Bambu Green 00AE42|Mistletoe Green 3F8E43|Turquoise 00B1B7|Cyan 0086D6|Cobalt Blue 0056B8|Blue 0A2989|Purple 5E43B7|Indigo Purple 482960|Bronze 847D48|Brown 9D432C|Cocoa Brown 6F5034|Arctic Whisper 9CDBD9|Solar Breeze E94B3C|Ocean to Meadow 307FE2|Pink Citrus F78F77|Mint Lime B6FF43|Blueberry Bubblegum 6FCAEF|Dusk Glare CE4406|Cotton Candy Cloud E7C1D5`),
			series("PLA Matte", `Ivory White FFFFFF|Charcoal 000000|Bone White CBC6B8|Ash Gray 9B9EA0|Nardo Gray 757575|Desert Tan E8DBB7|Latte Brown D3B7A7|Caramel AE835B|Terracotta B15533|Dark Brown 7D6556|Dark Chocolate 4D3324|Scarlet Red DE4343|Dark Red BB3D43|Plum 950051|Sakura Pink E8AFCF|Lilac Purple AE96D4|Mandarin Orange F99963|Lemon Yellow F7D959|Apple Green C2E189|Grass Green 61C680|Dark Green 68724D|Ice Blue A3D8E1|Sky Blue 56B7E6|Marine Blue 0078BF|Dark Blue 042F56`),
			series("PLA Aero", `Gray CDCECA|Black 000000|White FFFFFF`),
			series("PLA Dynamic", `UV Color Changing - White to Coral FFFFFF`),
			series("PLA Galaxy", `Purple 594177|Green 3B665E|Nebulae 424379|Brown 684A43`),
			series("PLA Glow", `Glow Orange FF9D5B|Glow Blue 7AC0E9|Glow Green A1FFAC|Glow Pink F17B8F|Glow Yellow F8FF80`),
			series("PLA Lite", `Black 000000|Yellow EFE255|White FFFFFF|Cyan 4DAFDA|Red C6001A|Gray 999D9D|Blue 004EA8|Sunflower Yellow FFB549|Green 00BB31|Orange FF671F|Matte Beige ECC3B2|Cocoa Brown 745335|Dark Gray 8C8B8C`),
			series("PLA Marble", `White Marble F7F3F0|Red Granite AD4E38`),
			series("PLA Metal", `Iron Gray Metallic 43403D|Iridium Gold Metallic B39B84|Oxide Green Metallic 1D7C6A|Cobalt Blue Metallic 39699E|Copper Brown Metallic AA6443`),
			series("PLA Palette", `Cyan 0090DA|Magenta E24585|Yellow FCE300|White FFFFFF|Key 000000`),
			series("PLA Pure", `Pure White FFFFFF|Absolute Black 000000|Milky Pink F7CED7|Baby Blue A4DBE8|Apricot FFB673`),
			series("PLA Silk", `Blue 147BD1|Silver EAECEB|Green 4CE4A0|Copper 5E4B3C|Pink EEB1C1|Purple 854CE4|Gilded Rose FF9425|Midnight Blaze 0047BB|Neon City 0047BB|Blue Hawaii 418FDE|Velvet Eclipse (Black-Red) 000000|White FFFFFF|Gold E5B03D|South Beach F772A4|Aurora Purple 7F3696|Dawn Radiance EC984C|Mystic Magenta 720062|Phantom Blue 00629B`),
			series("PLA Silk+", `Baby Blue A8C6EE|Blue 008BDA|Titan Gray 5F6367|Silver C8C8C8|Candy Green 018814|Mint 96DCB9|Purple 8671CB|Candy Red D02727|Rose Gold BA9594|Pink F7ADA6|White FFFFFF|Champagne F3CFB2|Gold F4A925`),
			series("PLA Sparkle", `Royal Purple Sparkle 483D8B|Slate Gray Sparkle 8E9089|Alpine Green Sparkle 3F5443|Onyx Black Sparkle 2D2B28|Crimson Red Sparkle 792B36|Classic Gold Sparkle CEA629`),
			series("PLA Tough", `Orange FF7F41|Light Blue 0085AD|Lavender Blue 6667AB|Gray 515A6C|Silver 898D8D|Pine Green 00482B|Black 25282A|Vermilion Red DD3C22|White F9F7F4|Yellow FEDB00`),
			series("PLA Tough+", `Black 000000|Gray AFB1AE|Silver 959698|White FFFFFF|Orange DC3A27|Yellow F4D53F|Cyan 009BD8`),
			series("PLA Translucent", `Red B50011|Cherry Pink F5B6CD|Orange F74E02|Mellow Yellow F5DBAB|Light Jade 96D8AF|Ice Blue B8CDE9|Blue 0047BB|Teal 009FA1|Purple 8344B0|Lavender B8ACD6`),
			series("PLA Wood", `Classic Birch 918669|Black Walnut 4F3F24|Clay Brown 995F11|Rosewood 4C241C|White Oak D6CCA3|Ochre Yellow C98935`),
			series("PLA-CF", `Royal Blue 2842AD|Jeans Blue 6E88BC|Lava Gray 4D5054|Matcha Green 5C9748|Black 000000|Iris Purple 69398E|Burgundy Red 951E23`),
		},
		"PETG": {
			series("PETG Basic", `White FFFFFF|Black 000000|Gray 7F7E83|Red D6001C|Orange FF671F|Yellow FCE300|Green 009639|Pine Green 034638|Reflex Blue 001489|Navy Blue 0086D6|Misty Blue 688197|Dark Brown 4F2C1D|Dark Beige DBC8B6|Purple 8A75D1|Sunflower Yellow FFB81C|Bright Green 97D700|Hot Pink F277C6`),
			series("PETG Matte", `White FFFFFF|Black 000000|Lime C0DF16|Gray 7F7E83|Pink FABBCB|Baby Blue B9D9EB|Rose Beige F0BDA5|Violet A7A4E0|Avocado Green BCE194|Yellow FFD100|Dark Blue 003087|Cyan 00A9E0|Red D6001C|Orange FF671F|Turquoise 00C7B1|Hot Pink EF4A81|Caramel BF9474`),
			series("PETG HF", `White FFFFFF|Black 000000|Gray ADB1B2|Dark Gray 515151|Red BC0900|Orange F75403|Yellow FFD00B|Cream F9DFB9|Lime Green 6EE53C|Green 00AE42|Forest Green 39541A|Lake Blue 1F79E5|Blue 002E96|Peanut Brown 875718`),
			series("PETG Translucent", `Translucent Orange FF911A|Translucent Light Blue 61B0FF|Clear F0F0F0|Translucent Gray 8E8E8E|Translucent Olive 748C45|Translucent Teal 77EDD7|Translucent Brown C9A381|Translucent Purple D6ABFF|Translucent Pink F9C1BD`),
			series("PETG-CF", `Indigo Blue 324585|Titan Gray 565656|Malachite Green 16B08E|Black 000000|Violet Purple 583061|Brick Red 9F332A`),
		},
		"TPU": {
			series("TPU 75A", `Black 000000|Lemon Yellow FBDB65|Dark Ivory F1E6B2|Dark Green 617354|Grass Green 7CCC6C|Mandarin Orange FFA06A|Purple AD96DC|Pink FABBCB|Red E4002B|Cyan 00A3E1`),
			series("TPU 85A", `Neon Orange F68B1B|Light Cyan C3E2D6|Rose Beige/Flesh F3CFB2|Black 000000|Lime Green CDEA80`),
			series("TPU 90A", `Black 000000|White FFFFFF|Frozen 40B6E4|Blaze D21B3C|Crystal Blue 7EB4E1|Quicksilver 9EA2A2|Grape Jelly D6ABFF|Cocoa Brown 5C4738`),
			series("TPU 95A", `Black 000000|White FFFFFF`),
			series("TPU 95A HF", `White FFFFFF|Black 101820|Gray 898D8D|Red C8102E|Yellow F3E600|Blue 0072CE`),
			series("TPU for AMS", `White FFFFFF|Black 000000|Gray 939393|Red ED0000|Yellow F9EF41|Blue 5898DD|Neon Green 90FF1A`),
		},
		"ABS": {
			series("ABS", `Orange FF6A13|Blue 0A2CA5|Azure 489FDF|Navy Blue 0C2340|Mint 7AE1BF|Silver 87909A|Bambu Green 00AE42|Olive 789D4A|Black 000000|Lavender 7248BD|Purple AF1685|Red D32941|White FFFFFF|Yellow FCE900|Tangerine Yellow FFC72C|Beige DFD1A7`),
			series("ABS-GF", `Orange F48438|Blue 0C3B95|Gray C6C6C6|Green 61BF36|Black 000000|Red E83100|White FFFFFF|Yellow FFE133`),
		},
		"ASA": {
			series("ASA", `Blue 2140B4|Gray 8A949E|Green 00A6A0|Black 000000|Red E02928|White FFFAF2`),
			series("ASA Aero", `White F5F1DD`),
			series("ASA-CF", `Black 000000`),
		},
		"PA": {
			series("PA6-CF", `Black 000000`),
			series("PA6-GF", `Blue 75AED8|White EAEAE4|Gray 353533|Lime C5ED48|Black 000000|Brown 5B492F|Orange FF4800|Yellow FFCE00`),
			series("PAHT-CF", `Black 000000`),
		},
		"PC": {
			series("PC", `Clear Black 686865|Transparent F0F0F0|Black 000000|White FFFFFF`),
			series("PC FR", `Gray A8A8AA|Black 000000|White FFFFFF`),
		},
		"PET": {
			series("PET-CF", `Black 000000`),
		},
		"PPA": {
			series("PPA-CF", `Black 000000`),
		},
		"PPS": {
			series("PPS-CF", `Black 000000`),
		},
		"PVA": {
			series("PVA", `Clear F0F1A8`),
		},
		"Support": {
			series("Support for ABS", `White FFFFFF`),
			series("Support for PA/PET", `Green C0DF16`),
			series("Support for PLA", `White FFFFFF`),
			series("Support for PLA/PETG", `Nature F0F0F0|Black 000000`),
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
	name = strings.TrimSuffix(name, " ≈")
	// "PLA Matte" → "Matte", "PLA-CF" → "CF", aber "PA6-CF" bleibt ganz.
	if rest, ok := strings.CutPrefix(name, material); ok && (rest == "" || rest[0] == ' ' || rest[0] == '-') {
		return rest[min(1, len(rest)):]
	}
	return name
}

// colorsFor: die Farbreihen einer Marke zu einem Material (kann leer sein).
func colorsFor(brand, material string) []colorSeries {
	return manufacturerColors[brand][material]
}
