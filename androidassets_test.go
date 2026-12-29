package main

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

// Die Handy-App liest dieselben Herstellerfarben. Neu schreiben:
// UPDATE_ASSETS=1 go test -run AndroidColors
func TestAndroidColors(t *testing.T) {
	const path = "android/app/src/main/assets/colors.json"
	want, err := json.Marshal(manufacturerColors)
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("UPDATE_ASSETS") != "" {
		if err := os.WriteFile(path, want, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatal("colors.json ist veraltet: UPDATE_ASSETS=1 go test -run AndroidColors")
	}
}
