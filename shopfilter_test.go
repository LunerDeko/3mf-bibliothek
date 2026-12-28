package main

import (
	"strings"
	"testing"
)

func TestDesignShown(t *testing.T) {
	d := Design{Slug: "a", Entitled: true, Profiles: []Profile{{"AMS", "ams"}, {"X - One", "split"}, {"X - Two", "split"}, {"C", "community"}}}
	free := Design{Slug: "f", Entitled: true, Round: "free", Profiles: d.Profiles}
	link := map[string]string{strings.ToLower(fileName("a", "ams")): "https://makerworld.com/x"}
	for filter, want := range map[int][2]bool{
		profileAll: {true, true}, profileSplit: {true, false}, profileMC: {false, false},
		profileAMS: {true, false}, profileMakerWorld: {false, true},
	} {
		if got := designShown(filter, d, nil); got != want[0] {
			t.Error(profileNames[filter], got)
		}
		if got := designShown(filter, free, nil); got != want[1] {
			t.Error("frei", profileNames[filter], got)
		}
	}
	if !designShown(profileMakerWorld, d, link) {
		t.Error("MakerWorld-Profil")
	}
}
