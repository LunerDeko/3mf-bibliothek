package main

import (
	"archive/zip"
	"os"
	"path/filepath"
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
	colors := similarColors(stockList, readNeeds(path))
	if len(colors) != 1 {
		t.Fatalf("nur die ähnliche Farbe: %v", colors)
	}
	target, err := applyColors(path, colors)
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
	if second, _ := applyColors(path, colors); filepath.Base(second) != "Modell (angepasst 2).3mf" {
		t.Fatal(second)
	}
}
