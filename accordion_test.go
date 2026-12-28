package main

import (
	"maps"
	"path/filepath"
	"testing"
)

func TestAccordion(t *testing.T) {
	sub := filepath.FromSlash("a/b")
	deep := filepath.FromSlash("a/b/c")
	for _, c := range []struct {
		rel  string
		open bool
		want map[string]bool
	}{
		{"a", true, map[string]bool{"a": true}},
		{"a", false, map[string]bool{}},
		{deep, true, map[string]bool{"a": true, sub: true, deep: true}},
		{sub, false, map[string]bool{"a": true}},
		{"", true, map[string]bool{}},
	} {
		if got := accordion(c.rel, c.open); !maps.Equal(got, c.want) {
			t.Fatal(c.rel, c.open, got)
		}
	}
}
