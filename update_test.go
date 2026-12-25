package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestUpdate(t *testing.T) {
	data := []byte("MZneu")
	sum := sha256.Sum256(data)
	m := Manifest{Version: 2, File: "app-2.exe", SHA256: hex.EncodeToString(sum[:])}
	if verifyUpdate(data, m) != nil || verifyUpdate([]byte("MZkaputt"), m) == nil {
		t.Fatal("Prüfsumme")
	}
	if _, err := parseManifest([]byte(`{"version":2,"file":"../x.exe","sha256":"` + m.SHA256 + `"}`)); err == nil {
		t.Fatal("Pfad")
	}
	exe := filepath.Join(t.TempDir(), "a.exe")
	os.WriteFile(exe, []byte("MZalt"), 0o755)
	if err := replaceProgram(exe, data); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(exe)
	old, _ := os.ReadFile(exe + ".alt")
	if string(got) != "MZneu" || string(old) != "MZalt" {
		t.Fatal("Austausch")
	}
}
