package main

import (
	"testing"
	"time"
)

func TestMarquee(t *testing.T) {
	if marqueeOffset(0, 80, 40) != 0 || marqueeOffset(1800*time.Millisecond, 80, 40) != 40 || marqueeOffset(3*time.Second, 80, 40) != 80 {
		t.Fatal("Lauftext")
	}
}
