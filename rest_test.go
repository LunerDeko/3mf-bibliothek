package main

import "testing"

func TestRestbalken(t *testing.T) {
	s := Config{}.steps()
	for rest, want := range map[int]int{1000: cBarGreen, 750: cBarGreen, 749: cBarYellow, 400: cBarYellow, 150: cBarOrange, 149: cRestLow} {
		if got := barColor(rest, s); got != want {
			t.Error(rest, got, want)
		}
	}
	if moveStep(s, 0, 1000)[0] != 350 || moveStep(s, 2, -1000)[2] != 450 {
		t.Error("Grenzen dürfen sich nicht überholen")
	}
}

func TestBedarf(t *testing.T) {
	needs := []Need{{Material: "PLA", Hex: "#000000"}, {Material: "PLA", Hex: "#FFFFFF"}}
	use := []plateUse{{Plate: 1, Needs: []Need{{Material: "PLA", Hex: "#000000", Grams: 7}}}, {Plate: 2, Needs: []Need{{Material: "PLA", Hex: "#000000", Grams: 8}}}}
	if got := withUse(needs, use); got[0].Grams != 15 || got[1].Grams != 0 || needs[0].Grams != 0 {
		t.Error(got)
	}
	if suffixName("_plate_13") != "" || suffixName("_Straight Cable Mounts - Large") != "Straight Cable Mounts - Large" {
		t.Error("Plattenname")
	}
}
