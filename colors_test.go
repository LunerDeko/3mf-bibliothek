package main

import "testing"

func TestDerivedColors(t *testing.T) {
	c := themeColors(map[string]string{"knopf": "#000000", "schrift": "#FFFFFF", "aehnlich": "#112233"})
	if c[cOk] != mix(0, 0xFFFFFF, 20) || c[cSimilar] != 0x112233 || c[cRestLow] != 0xF07B24 {
		t.Fatalf("%06X %06X %06X", c[cOk], c[cSimilar], c[cRestLow])
	}
	if int(colorCount) != len(colorInfo) {
		t.Fatal("Farbliste unvollständig")
	}
	shareColors(c)
	if sharedColors.Load().(map[string]string)["aehnlich"] != "#112233" {
		t.Fatal("nicht geteilt")
	}
}
