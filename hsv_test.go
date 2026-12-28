package main

import "testing"

func TestHexHSV(t *testing.T) {
	for in, want := range map[string]uint32{"#EAC26A": 0xEAC26A, " eac26a ": 0xEAC26A, "#fff": 0xFFFFFF} {
		if got, ok := parseHex(in); !ok || got != want {
			t.Fatal(in, got)
		}
	}
	for _, bad := range []string{"", "#12345", "#GGGGGG", "1234567"} {
		if _, ok := parseHex(bad); ok {
			t.Fatal("angenommen:", bad)
		}
	}
	for c := uint32(0); c <= 0xFFFFFF; c += 4099 {
		if got := fromHSV(toHSV(c)); got != c {
			t.Fatalf("%06X -> %06X", c, got)
		}
	}
	list := []string{}
	for i := range 14 {
		list = addRecent(list, uint32(i))
	}
	list = addRecent(list, 5)
	if len(list) != recentLimit || list[0] != "#000005" {
		t.Fatal(list)
	}
}
