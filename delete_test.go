package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDeleteQuestion(t *testing.T) {
	names := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"}
	got := deleteQuestion(names, false)
	if !strings.HasPrefix(got, "10 Dateien in den Papierkorb") || !strings.HasSuffix(got, "und 2 weitere") || strings.Contains(got, "•  i") {
		t.Fatal(got)
	}
	if got := deleteQuestion(names[:1], true); !strings.HasPrefix(got, "1 Datei endgültig") {
		t.Fatal(got)
	}
}

func TestFolderQuestion(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Ordner")
	os.MkdirAll(filepath.Join(root, "tief"), 0o755)
	if got := folderQuestion(filepath.Join(root, "tief"), false); !strings.Contains(got, "ist leer") {
		t.Fatal(got)
	}
	os.WriteFile(filepath.Join(root, "tief", "x.txt"), nil, 0o644)
	if got := folderQuestion(root, false); !strings.Contains(got, "1 Datei und 1 Unterordner") {
		t.Fatal(got)
	}
}
