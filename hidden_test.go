package main

import (
	"path/filepath"
	"testing"
)

func TestHidden(t *testing.T) {
	sub := filepath.Join("N3D", "Alt")
	h := toggleHidden(nil, "N3D")
	if visibleIn("N3D", "", h) || visibleIn(sub, "", h) || !visibleIn("Andere", "", h) || !visibleIn("", "", h) || !visibleIn("N3DX", "", h) {
		t.Fatal("Gesamtansicht")
	}
	if !visibleIn(sub, "N3D", h) || !visibleIn(sub, sub, h) {
		t.Fatal("direkt angeklickt")
	}
	// Ausgeblendeter Unterordner bleibt im gewählten Oberordner verborgen.
	if visibleIn(sub, "N3D", []string{sub}) {
		t.Fatal("Unterordner")
	}
	if len(toggleHidden(h, "N3D")) != 0 {
		t.Fatal("einblenden")
	}
}
