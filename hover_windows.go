// Hover: alles Anklickbare wird unter der Maus passend zu seiner Farbe aufgehellt oder abgedunkelt.
package main

// hoverArea merkt sich je Fenster die anklickbaren Flächen des letzten Zeichnens.
type hoverArea struct {
	zones []rect
	at    point
	hot   rect // Fläche unter der Maus (leer: keine)
}

var (
	mainHover  = hoverArea{at: point{-1, -1}}
	prefsHover = hoverArea{at: point{-1, -1}}
	painting   = &mainHover
	hoverOff   bool // z. B. beim Ziehen oder für verdeckte Flächen
)

func shade(c uint32) uint32 {
	if dark(c) {
		return mix(c, 0xFFFFFF, 18)
	}
	return mix(c, 0x000000, 14)
}

func (h *hoverArea) begin() {
	h.zones, painting, hoverOff = h.zones[:0], h, false
}

func (h *hoverArea) move(hwnd uintptr, x, y int) {
	h.at = point{int32(x), int32(y)}
	found := rect{}
	for _, r := range h.zones {
		if inside(x, y, r) {
			found = r // die zuletzt gezeichnete liegt oben
		}
	}
	if found != h.hot {
		h.hot = found
		invalidate.Call(hwnd, 0, 0)
	}
}

// zone meldet eine anklickbare Fläche an und sagt, ob die Maus darüber steht.
func zone(r rect) bool {
	painting.zones = append(painting.zones, r)
	return !hoverOff && inside(int(painting.at.X), int(painting.at.Y), r)
}

func hoverFill(dc uintptr, r rect, c uint32) {
	if zone(r) {
		c = shade(c)
	}
	roundBox(dc, r, ref(c), smallRadius())
}
