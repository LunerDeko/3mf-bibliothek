// Lage neu geöffneter Fenster.
package main

// placeWindow legt ein w×h großes Fenster mittig über den Aufrufer (ml…mb),
// aber ganz in den freien Bildschirmbereich (al…ab, ohne Taskleiste).
func placeWindow(w, h, ml, mt, mr, mb, al, at, ar, ab int) (x, y, width, height int) {
	width, height = min(w, ar-al), min(h, ab-at)
	x = max(al, min((ml+mr-width)/2, ar-width))
	y = max(at, min((mt+mb-height)/2, ab-height))
	return x, y, width, height
}
