package main

import "testing"

func TestAPIs(t *testing.T) {
	l := apiList(nil, false)
	a := newAPI(l)
	b := newAPI(append(l, a))
	if len(l) != 1 || a.ID != "api1" || b.ID != "api2" || len(apiList(append(l, a), false)) != 2 {
		t.Fatal(l, a, b)
	}
	if cleanTitle("0006 Mega Charizard Y") != "0006 - Mega Charizard Y" || cleanTitle("0359 - Absol") != "0359 - Absol" || cleanTitle("Stand") != "Stand" {
		t.Fatal("Titel")
	}
	d := []Design{{Title: "Stand"}, {Title: "0359 - Absol"}, {Title: "0006 Mega Charizard Y"}}
	order := func(mode int, want ...string) {
		sortDesigns(d, mode)
		for i, w := range want {
			if d[i].Title != w {
				t.Fatal(mode, d)
			}
		}
	}
	order(sortNumberUp, "0006 Mega Charizard Y", "0359 - Absol", "Stand")
	order(sortNumberDown, "0359 - Absol", "0006 Mega Charizard Y", "Stand")
	order(sortNameUp, "0359 - Absol", "0006 Mega Charizard Y", "Stand")
}

func TestProfilesAndMarks(t *testing.T) {
	d := Design{Slug: "0025-pikachu", Profiles: []Profile{
		{"Pikachu - AMS Profile - V3", "ams"}, {"Pikachu - SPLIT Profile - V3", "split"},
		{"x (community)", "community"}, {"y", "add-on"},
	}}
	p := officialProfiles(d)
	if len(p) != 2 || p[0].Label != "AMS" || p[0].File != "ams" || p[1].Query != "Pikachu - SPLIT Profile - V3" {
		t.Fatal(p)
	}
	marks := map[string]Mark{}
	original := File{Name: "0025-pikachu-ams.3mf", Size: 5, Modified: 9}
	if !rememberByName(marks, []Design{d}, []File{original}) {
		t.Fatal("nicht gemerkt")
	}
	renamed := File{Name: "Mein Pika.3mf", Size: 5, Modified: 9}
	if !owned(marks, []File{renamed})["0025-pikachu-ams.3mf"] || owned(marks, nil)["0025-pikachu-ams.3mf"] {
		t.Fatal("Wiedererkennung")
	}
}

func TestLinksAndMine(t *testing.T) {
	if pageURL("0092-gastly") != "https://www.n3dmelbourne.com/design/0092-gastly" {
		t.Fatal(pageURL("0092-gastly"))
	}
	if !safeLink("https://makerworld.com/en/models/1") || safeLink("http://makerworld.com/x") || safeLink("https://boese.de/") || safeLink("file:///c:/x.exe") {
		t.Fatal("Linkprüfung")
	}
	d := []Design{{Slug: "a", Entitled: true}, {Slug: "b"}}
	if m, n := splitMine(d, false), splitMine(d, true); len(m) != 1 || m[0].Slug != "a" || len(n) != 1 || n[0].Slug != "b" {
		t.Fatal(m, n)
	}
}

func TestN3DRemovable(t *testing.T) {
	if len(apiList(nil, true)) != 0 || len(apiList(nil, false)) != 1 {
		t.Fatal("N3D entfernbar")
	}
}

func TestFreshDesigns(t *testing.T) {
	old := []Design{{Slug: "a", Title: "0001 A", Updated: "2026-08-01T00:00:00.000Z"}, {Slug: "b", Title: "0002 B", Updated: "2026-08-01T00:00:00.000Z"}, {Slug: "c", Title: "0003 C"}}
	list := []Design{old[0], {Slug: "b", Title: "0002 B", Updated: "2026-09-01T00:00:00.000Z"}, {Slug: "c", Title: "0003 C", Updated: "2026-09-02T00:00:00.000Z"}, {Slug: "d", Title: "0004 D", Updated: "2026-07-01T00:00:00.000Z"}}
	fresh := freshDesigns(old, list)
	if len(fresh) != 2 || fresh["b"] != "Geändert" || fresh["d"] != "Neu" {
		t.Fatal(fresh)
	}
	if len(freshDesigns(nil, list)) != 0 {
		t.Fatal("erstes Laden")
	}
	order := func() (s string) {
		for _, d := range list {
			s += d.Slug
		}
		return
	}
	sortDesigns(list, sortNewest)
	if order() != "cbad" {
		t.Fatal("neueste:", order())
	}
	sortDesigns(list, sortNumberUp)
	pinFresh(list, fresh)
	if order() != "bdac" {
		t.Fatal("vorne:", order())
	}
}
