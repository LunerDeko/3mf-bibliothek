package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestPickUpdate(t *testing.T) {
	stable := Manifest{Version: 13}
	preview := &Manifest{Version: 13, Beta: 2}
	for _, c := range []struct {
		want     bool
		v, b     int
		to, beta int
		back, ok bool
	}{
		{false, 12, 0, 13, 0, false, true},
		{true, 12, 0, 13, 2, false, true},
		{false, 13, 0, 13, 0, false, false},
		{true, 13, 0, 13, 2, false, true},
		{true, 13, 1, 13, 2, false, true},
		{true, 13, 2, 13, 2, false, false},
		{false, 13, 2, 13, 0, true, true},
		{false, 14, 1, 13, 0, false, false},
	} {
		m, back, ok := pickUpdate(stable, preview, c.want, c.v, c.b)
		if ok != c.ok || back != c.back || (ok && (m.Version != c.to || m.Beta != c.beta)) {
			t.Fatal(c, m, back, ok)
		}
	}
}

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
