// Eigener Farbwähler im Aussehen der Anwendung.
package main

import (
	"time"
	"unsafe"
)

var (
	colorWindow, colorEdit uintptr
	colorHover             = hoverArea{at: point{-1, -1}}
	picker                 struct {
		h, s, v  float64
		old      uint32
		drag     int // 1: Farbfeld, 2: Farbton
		accepted bool
		syncing  bool // Feld wird gerade vom Programm gefüllt
		locked   []uintptr
		live     func(uint32) // zeigt die Farbe sofort in der Anwendung
		shown    uint32       // zuletzt gezeigte Farbe
		painted  time.Time
	}
)

const colorW, colorH = 380, 448

func fieldRect() rect   { return rc(px(16), px(16), px(colorW-16), px(216)) }
func hueRect() rect     { return rc(px(16), px(228), px(colorW-16), px(248)) }
func compareRect() rect { return rc(px(16), px(264), px(144), px(300)) }
func codeRect() rect    { return rc(px(160), px(264), px(colorW-16), px(300)) }
func recentRect(i int) rect {
	l := px(16 + i*35)
	return rc(l, px(340), l+px(29), px(369))
}
func colorButtons() (ok, cancel rect) {
	return rc(px(colorW-236), px(396), px(colorW-132), px(432)), rc(px(colorW-120), px(396), px(colorW-16), px(432))
}

func pickedColor() uint32 { return fromHSV(picker.h, picker.s, picker.v) }

// pickColor zeigt den Farbwähler und wartet auf die Antwort.
// live wird bei jeder Änderung aufgerufen, undo nimmt die Vorschau wieder zurück.
func pickColor(owner uintptr, current uint32, live func(uint32), undo func()) (uint32, bool) {
	if colorWindow != 0 {
		return 0, false
	}
	picker.old, picker.accepted, picker.drag = current, false, 0
	picker.h, picker.s, picker.v = toHSV(current)
	picker.live, picker.shown = live, current
	size := rc(0, 0, px(colorW), px(colorH))
	adjustRect.Call(uintptr(unsafe.Pointer(&size)), pickerStyle, 0)
	w, h := int(size.R-size.L), int(size.B-size.T)
	var main rect
	getWindowRect.Call(owner, uintptr(unsafe.Pointer(&main)))
	x, y := (int(main.L)+int(main.R)-w)/2, max(0, (int(main.T)+int(main.B)-h)/2)
	colorWindow, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u("ThreeMFFarbe"))), uintptr(unsafe.Pointer(u("Farbe wählen"))),
		pickerStyle|0x10000000|0x02000000, uintptr(x), uintptr(y), uintptr(w), uintptr(h), owner, 0, appInstance, 0)
	if colorWindow == 0 {
		return 0, false
	}
	applyTheme()
	f := codeRect()
	picker.syncing = true
	colorEdit, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u("EDIT"))), uintptr(unsafe.Pointer(u(hexText(current)))),
		0x40000000|0x10000000|0x80, uintptr(int(f.L)+px(10)), uintptr(int(f.T)+px(7)), uintptr(int(f.R-f.L)-px(20)), uintptr(px(22)), colorWindow, 0, appInstance, 0)
	picker.syncing = false
	sendMessage.Call(colorEdit, wmSetFont, fontBold, 1)
	picker.locked = nil
	for _, h := range []uintptr{owner, window} {
		if was, _, _ := enableWindow.Call(h, 0); was == 0 {
			picker.locked = append(picker.locked, h)
		}
	}
	setForeground.Call(colorWindow)
	setFocus.Call(colorWindow)

	var m msgT
	for colorWindow != 0 {
		r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			postQuit.Call(0)
			break
		}
		if m.Message == 0x100 && (m.W == 13 || m.W == 27) && (m.Hwnd == colorWindow || m.Hwnd == colorEdit) {
			closeColor(m.W == 13)
			continue
		}
		if silent(&m) {
			continue
		}
		translateMsg.Call(uintptr(unsafe.Pointer(&m)))
		dispatchMsg.Call(uintptr(unsafe.Pointer(&m)))
	}
	undo() // übernommen wird erst mit OK, und zwar vom Aufrufer
	applyTheme()
	repaint()
	if !picker.accepted {
		return 0, false
	}
	c := pickedColor()
	config.Recent = addRecent(config.Recent, c)
	store()
	return c, true
}

func closeColor(accept bool) {
	if colorWindow == 0 {
		return
	}
	picker.accepted = accept
	if accept { // auch die Kurzform im Feld gilt
		if c, ok := parseHex(editText(colorEdit)); ok && c != pickedColor() {
			picker.h, picker.s, picker.v = toHSV(c)
		}
	}
	for _, h := range picker.locked {
		enableWindow.Call(h, 1)
	}
	destroyWindow.Call(colorWindow)
}

// previewColor zeigt die gewählte Farbe in den Fenstern dahinter.
func previewColor() {
	invalidate.Call(colorWindow, 0, 0)
	c := pickedColor()
	if c == picker.shown {
		return
	}
	picker.shown = c
	picker.live(c)
	paintFrames()
	repaint()
	// Beim Ziehen kämen die Fenster sonst erst beim Anhalten zum Zeichnen.
	if time.Since(picker.painted) > 40*time.Millisecond {
		for _, h := range themedWindows() {
			if h != 0 {
				updateWindow.Call(h)
			}
		}
		picker.painted = time.Now()
	}
}

// showCode schreibt die gewählte Farbe ins Feld.
func showCode() {
	picker.syncing = true
	setWindowText.Call(colorEdit, uintptr(unsafe.Pointer(u(hexText(pickedColor())))))
	picker.syncing = false
}

// gradient zeichnet eine Fläche Pixel für Pixel.
func gradient(dc uintptr, r rect, at func(x, y float64) uint32) {
	w, h := int(r.R-r.L), int(r.B-r.T)
	if w < 2 || h < 2 {
		return
	}
	pixels := make([]uint32, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			pixels[y*w+x] = at(float64(x)/float64(w-1), float64(y)/float64(h-1))
		}
	}
	head := bitmapHeader{Size: 40, Width: int32(w), Height: int32(-h), Planes: 1, Bits: 32}
	setDIBits.Call(dc, uintptr(r.L), uintptr(r.T), uintptr(w), uintptr(h), 0, 0, 0, uintptr(h),
		uintptr(unsafe.Pointer(&pixels[0])), uintptr(unsafe.Pointer(&head)), 0)
}

// marker: weißer Ring mit dunklem Rand, auf jeder Farbe sichtbar.
func marker(dc uintptr, x, y int) {
	n := px(8)
	roundFrame(dc, rc(x-n, y-n, x+n, y+n), int32(px(4)), ref(0x111111), n)
	roundFrame(dc, rc(x-n+px(1), y-n+px(1), x+n-px(1), y+n-px(1)), int32(px(2)), ref(0xFFFFFF), n-px(1))
}

func drawColor(dc uintptr) {
	colorHover.begin()
	box(dc, rc(0, 0, px(2000), px(2000)), col(cBack))
	f := fieldRect()
	gradient(dc, f, func(x, y float64) uint32 { return fromHSV(picker.h, x, 1-y) })
	cutCorners(dc, f, col(cBack), smallRadius())
	hue := hueRect()
	gradient(dc, hue, func(x, y float64) uint32 { return fromHSV(x*359.9, 1, 1) })
	cutCorners(dc, hue, col(cBack), int(hue.B-hue.T)/2)
	marker(dc, int(f.L)+int(picker.s*float64(f.R-f.L-1)), int(f.T)+int((1-picker.v)*float64(f.B-f.T-1)))
	marker(dc, int(hue.L)+int(picker.h/360*float64(hue.R-hue.L-1)), int(hue.T+hue.B)/2)

	// Vorschau: links die bisherige, rechts die neue Farbe
	c := compareRect()
	roundBox(dc, c, ref(picker.old), smallRadius())
	half := rect{(c.L + c.R) / 2, c.T, c.R, c.B}
	roundBox(dc, half, ref(pickedColor()), smallRadius())
	box(dc, rect{half.L, half.T, half.L + int32(px(8)), half.B}, ref(pickedColor()))
	text(dc, "alt", rect{c.L, c.T, half.L, c.B}, fontBold, on(picker.old), centered)
	text(dc, "neu", half, fontBold, on(pickedColor()), centered)
	code := codeRect()
	roundBox(dc, code, col(cCard), smallRadius())
	roundFrame(dc, code, int32(max(1, px(1))), ref(mix(theme[cCard], theme[cText], 22)), smallRadius())

	text(dc, "Zuletzt benutzt", rc(px(16), px(312), px(colorW-16), px(336)), font, muted(), leftLine)
	for i := range recentLimit {
		r := recentRect(i)
		if i < len(config.Recent) {
			if v, ok := parseHex(config.Recent[i]); ok {
				zone(r)
				roundBox(dc, r, ref(v), smallRadius())
				roundFrame(dc, r, int32(max(1, px(1))), ref(mix(theme[cBack], theme[cText], 40)), smallRadius())
				continue
			}
		}
		roundFrame(dc, r, int32(max(1, px(1))), ref(mix(theme[cBack], theme[cText], 14)), smallRadius())
	}
	ok, cancel := colorButtons()
	button(dc, ok, "OK")
	greyButton(dc, cancel, "Abbrechen", fontBold)
}

func dragColor(x, y int) {
	part := func(v int, from, to int32) float64 {
		return max(0, min(1, float64(v-int(from))/float64(to-from-1)))
	}
	switch picker.drag {
	case 1:
		f := fieldRect()
		picker.s, picker.v = part(x, f.L, f.R), 1-part(y, f.T, f.B)
	case 2:
		hue := hueRect()
		picker.h = part(x, hue.L, hue.R) * 359.9
	default:
		return
	}
	showCode()
	previewColor()
}

func colorProc(hwnd, msg, w, l uintptr) uintptr {
	switch msg {
	case wmPaint:
		paintBuffered(hwnd, drawColor)
		return 0
	case wmEraseBkgnd:
		return 1
	case wmLButtonDown:
		x, y := xy(l)
		setFocus.Call(hwnd)
		switch {
		case inside(x, y, fieldRect()):
			picker.drag = 1
		case inside(x, y, hueRect()):
			picker.drag = 2
		default:
			return 0
		}
		setCapture.Call(hwnd)
		dragColor(x, y)
		return 0
	case wmMouseMove:
		trackLeave(hwnd)
		x, y := xy(l)
		colorHover.move(hwnd, x, y)
		dragColor(x, y)
		return 0
	case 0x2A3:
		colorHover.move(hwnd, -1, -1)
		return 0
	case wmLButtonUp:
		if picker.drag != 0 {
			picker.drag = 0
			releaseCapture.Call()
			return 0
		}
		x, y := xy(l)
		ok, cancel := colorButtons()
		switch {
		case inside(x, y, ok):
			closeColor(true)
		case inside(x, y, cancel):
			closeColor(false)
		default:
			for i, name := range config.Recent {
				if v, valid := parseHex(name); valid && i < recentLimit && inside(x, y, recentRect(i)) {
					picker.h, picker.s, picker.v = toHSV(v)
					showCode()
					previewColor()
				}
			}
		}
		return 0
	case wmCommand:
		if l == colorEdit && w>>16 == 0x300 && !picker.syncing { // Eingabe: ab sechs Stellen übernehmen
			s := editText(colorEdit)
			if c, ok := parseHex(s); ok && (len(s) == 7 || len(s) == 6 && s[0] != '#') {
				picker.h, picker.s, picker.v = toHSV(c)
				previewColor()
			}
		}
		return 0
	case wmCtlColorEdit:
		setTextColor.Call(w, on(theme[cCard]))
		setBkColor.Call(w, col(cCard))
		return editBrush
	case wmClose:
		closeColor(false)
		return 0
	case wmDestroy:
		colorWindow, colorEdit = 0, 0
		return 0
	}
	r, _, _ := defWindowProc.Call(hwnd, msg, w, l)
	return r
}
