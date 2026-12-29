package main

import "testing"

func TestMixedColors(t *testing.T) {
	data := []byte(`{"filament_colour":["#56B7E6","#DE4343","#8E867B"],"filament_type":["PLA","PLA","PLA"],
		"filament_is_mixed":["0","0","1"],"filament_mixed_components":["","","1,2"],
		"filament_mixed_sublayer_ratios":["","","0.7500,0.2500"]}`)
	n := realFirst(projectNeeds(data))
	if len(n) != 3 || n[2].Mix != "#56B7E6:75,#DE4343:25" || n[0].Mix != "" {
		t.Fatal(n)
	}
	if r := panelRows(n, false); len(r) != 3 || r[2] != mixHeader {
		t.Fatal(r)
	}
	if r := panelRows(n, true); len(r) != 4 {
		t.Fatal(r)
	}
	// Geslict nur mit der Mischfarbe: die echten Spulen kommen trotzdem dazu.
	slice := []byte(`<config><plate><filament id="3" type="PLA" color="#8E867B" used_g="4"/></plate></config>`)
	s := realFirst(sliceNeeds(slice, mixes(data), nil))
	if len(s) != 3 || s[0].Hex != "#56B7E6" || s[2].Grams != 4 || mixCount(s) != 1 {
		t.Fatal(s)
	}
	if p := mixParts(n[2].Mix); len(p) != 2 || p[1].Percent != 25 {
		t.Fatal(p)
	}
}
