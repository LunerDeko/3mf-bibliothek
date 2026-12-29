package main

import "testing"

func TestPlaceWindow(t *testing.T) {
	// mittig über dem maximierten Hauptfenster
	if x, y, w, h := placeWindow(800, 600, 0, 0, 1920, 1032, 0, 0, 1920, 1032); x != 560 || y != 216 || w != 800 || h != 600 {
		t.Fatal(x, y, w, h)
	}
	// zu hoch: gekürzt, nichts hinter der Taskleiste
	if _, y, _, h := placeWindow(960, 1200, 0, 0, 1920, 1032, 0, 0, 1920, 1032); y != 0 || h != 1032 {
		t.Fatal(y, h)
	}
	// Hauptfenster am Rand des zweiten Bildschirms
	if x, y, _, _ := placeWindow(800, 600, 3600, 900, 4000, 1100, 1920, 0, 3840, 1040); x != 3040 || y != 440 {
		t.Fatal(x, y)
	}
}
