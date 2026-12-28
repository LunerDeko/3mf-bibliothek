package main

import "testing"

func TestBeepingChar(t *testing.T) {
	for c, want := range map[uintptr]bool{13: true, 27: true, 1: true, 19: true, 3: false, 22: false, 8: false, 'a': false} {
		if beepingChar(c) != want {
			t.Fatal(c)
		}
	}
}
