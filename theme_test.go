package main

import "testing"

func TestSchemes(t *testing.T) {
	var c Config
	initScheme(&c)
	if c.Scheme != schemeModern || schemeChanged(c) || themeColors(c.Colors)[cAccent] != 0xEAC26A {
		t.Fatal("neu: Modern", c.Scheme)
	}
	useScheme(&c, schemeClassic)
	if themeColors(c.Colors)[cAccent] != 0x00AE42 {
		t.Fatal("Klassisch")
	}
	c.Colors = map[string]string{"knopf": "#123456"}
	if !schemeChanged(c) {
		t.Fatal("geändert")
	}
	name := nextSchemeName(c)
	saveScheme(&c, name)
	useScheme(&c, schemeModern)
	useScheme(&c, name)
	if themeColors(c.Colors)[cAccent] != 0x123456 || nextSchemeName(c) == name {
		t.Fatal("gespeichert")
	}
	c.Colors["knopf"] = "#000000" // darf das gespeicherte Schema nicht ändern
	if c.Schemes[0].Colors["knopf"] != "#123456" {
		t.Fatal("Kopie")
	}
	saveScheme(&c, "modern")
	if c.Scheme != "modern (eigen)" || len(c.Schemes) != 2 {
		t.Fatal("fester Name", c.Scheme)
	}
	deleteScheme(&c, c.Scheme)
	if c.Scheme != schemeModern || len(c.Schemes) != 1 {
		t.Fatal("löschen")
	}
	old := Config{Colors: map[string]string{"knopf": "#FF0000"}}
	initScheme(&old)
	if old.Scheme != schemeOwn || old.Colors["knopf"] != "#FF0000" || len(old.Schemes) != 1 {
		t.Fatal("eigene Farben behalten", old)
	}
}

func TestCornerAlpha(t *testing.T) {
	if cornerAlpha(0, 0, 8, 0, false) != 0 || cornerAlpha(7, 7, 8, 0, false) != 255 || cornerAlpha(0, 0, 8, 0, true) != 255 {
		t.Fatal("Ecke")
	}
	if cornerAlpha(7, 7, 8, 2, false) != 0 || cornerAlpha(0, 7, 8, 2, false) == 0 {
		t.Fatal("Rahmen")
	}
}
