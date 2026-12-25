package main

import "testing"

func TestMatch(t *testing.T) {
	cases := []struct{ file, title, kind string }{
		{"#0006 Mega Charizard X - SPLIT Profile.3mf", "0006 Mega Charizard X", "split"},
		{"#0025 Pikachu - SPLIT Profile - 5 PLATE V2.3mf", "0025 - Pikachu", "split"},
		{"#0026 Mega Raichu Y - SPLIT - V1.3mf", "0026 Mega Raichu Y", "split"},
		{"#0031 - Nidoqueen - AMS - 2 Plate.3mf", "0031 - Nidoqueen", "ams"},
		{"#0032 - Nidoran♂ - AMS Profile - 3 Plate.3mf", "0032 - Nidoran♂", "ams"},
		{"#0046 - Paras - AMS - V1.3mf", "0046 - Paras", "ams"},
	}
	for _, c := range cases {
		d := Design{Slug: "x", Title: c.title}
		p := ProfileButton{Label: "X", File: c.kind}
		if !hasProfile(owned(nil, []File{{Name: c.file}}), d, p) {
			t.Error("nicht erkannt:", c.file)
		}
	}
	have := owned(nil, []File{{Name: "#0006 Mega Charizard X - SPLIT Profile.3mf"}})
	for _, d := range []Design{{Title: "0006 Mega Charizard Y"}, {Title: "0006 Charizard"}} {
		if hasProfile(have, d, ProfileButton{File: "split"}) {
			t.Error("falsch erkannt:", d.Title)
		}
	}
	if hasProfile(have, Design{Title: "0006 Mega Charizard X"}, ProfileButton{File: "ams"}) {
		t.Error("AMS ist nicht SPLIT")
	}
	d := Design{Title: "0025 Pikachu"}
	p := ProfileButton{Label: "AMS", File: "ams"}
	if saveName(d, p) != "#0025 - Pikachu - AMS.3mf" {
		t.Error(saveName(d, p))
	}
}
