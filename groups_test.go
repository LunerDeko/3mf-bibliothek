package main

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestFolderGroups(t *testing.T) {
	dirs := []string{"a", "b", "b/x", "b/x/y", "b/z", "c", "d", "d/e"}
	for i := range dirs {
		dirs[i] = filepath.FromSlash(dirs[i])
	}
	open := map[string]bool{"b": true, filepath.FromSlash("b/x"): true, "d": true}
	rows := append([]Row{{Name: "Alle Dateien"}}, buildTree(dirs, open)...)
	if got := folderGroups(rows); !reflect.DeepEqual(got, [][2]int{{2, 5}, {7, 8}}) {
		t.Fatal(got, rows)
	}
	if got := folderGroups(append([]Row{{}}, buildTree(dirs, map[string]bool{})...)); got != nil {
		t.Fatal("zugeklappt", got)
	}
}
