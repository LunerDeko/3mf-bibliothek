package main

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestApplyColors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Modell.3mf")
	f, _ := os.Create(path)
	z := zip.NewWriter(f)
	for name, body := range map[string]string{
		"Metadata/project_settings.config": `{"filament_colour": ["#43403DFF", "#0080FF"], "filament_type": ["PLA", "TPU"]}`,
		"Metadata/slice_info.config":       `<config><plate><filament id="1" type="PLA" color="#43403D" used_g="3"/><filament id="2" type="TPU" color="#0080FF" used_g="1"/></plate></config>`,
		"3D/3dmodel.model":                 "<model/>",
	} {
		w, _ := z.Create(name)
		w.Write([]byte(body))
	}
	z.Close()
	f.Close()
	before, _ := os.ReadFile(path)
	stockList := []Spool{{Material: "PLA", Color: "Dunkelgrau", Hex: "#545454", Count: 1}}
	colors := similarSwaps(stockList, readNeeds(path))
	if len(colors) != 1 {
		t.Fatalf("nur die ähnliche Farbe: %v", colors)
	}
	target, _, err := applyColors(path, colors, nil)
	if err != nil || filepath.Base(target) != "Modell (angepasst).3mf" {
		t.Fatal(target, err)
	}
	got := readNeeds(target)
	if len(got) != 2 || got[0].Hex != "#545454" || got[0].Grams != 3 || got[1].Hex != "#0080FF" {
		t.Fatalf("%+v", got)
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) {
		t.Fatal("Original verändert")
	}
	if second, _, _ := applyColors(path, colors, nil); filepath.Base(second) != "Modell (angepasst 2).3mf" {
		t.Fatal(second)
	}
}

func TestApplyProfile(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"base":                   `{"nozzle_temperature":["200"],"filament_density":["1.32"]}`,
		"tpl":                    `{"filament_extruder_variant":["High","Std"],"nozzle_temperature":["231","221"]}`,
		"Bambu PLA Matte @BBL X": `{"inherits":"base","include":["tpl"],"filament_id":"GFA01"}`,
	} {
		os.WriteFile(filepath.Join(dir, name+".json"), []byte(body), 0o644)
	}
	data := `{"filament_colour":["#111111","#222222"],"filament_settings_id":["Bambu PLA Basic @BBL X","Bambu PLA Basic @BBL X"],
	"filament_ids":["GFA00","GFA00"],"filament_self_index":["1","1","2","2"],"filament_extruder_variant":["Std","High","Std","High"],
	"nozzle_temperature":["1","2","3","4"],"filament_density":["1.24","1.24"],"different_settings_to_system":["p","a","b",""]}`
	out, ids, skipped, err := patchProject([]byte(data), map[int]swap{2: {"#333333", "Bambu PLA Matte"}, 1: {"#444444", "Bambu PLA Glow"}}, loadProfiles([]string{dir}))
	if err != nil || len(skipped) != 1 || ids[2] != "GFA01" {
		t.Fatal(err, skipped, ids)
	}
	var got map[string][]string
	json.Unmarshal(out, &got)
	want := map[string]string{"filament_colour": "#444444,#333333", "nozzle_temperature": "1,2,221,231",
		"filament_density": "1.24,1.32", "filament_ids": "GFA00,GFA01",
		"filament_settings_id": "Bambu PLA Basic @BBL X,Bambu PLA Matte @BBL X", "different_settings_to_system": "p,a,,"}
	for k, v := range want {
		if strings.Join(got[k], ",") != v {
			t.Fatal(k, got[k])
		}
	}
}
