// "Farben aus Bild": Datei wählen, hineinziehen oder mit Strg+V einfügen.
package main

import (
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"maps"
	"os"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var (
	openClipboard    = user32.NewProc("OpenClipboard")
	closeClipboard   = user32.NewProc("CloseClipboard")
	getClipboardData = user32.NewProc("GetClipboardData")
	getKeyState      = user32.NewProc("GetKeyState")
	getObject        = gdi32.NewProc("GetObjectW")
	getDIBitsProc    = gdi32.NewProc("GetDIBits")
	dragAccept       = shell32.NewProc("DragAcceptFiles")
	dragQuery        = shell32.NewProc("DragQueryFileW")
	dragFinish       = shell32.NewProc("DragFinish")
)

const (
	rowImage  = 2        // dritte Zeile der Seite "Farben"
	maxPixels = 40 << 20 // größere Bilder würden zu viel Speicher brauchen
)

var imported struct {
	pending bool // noch nicht mit "Behalten" bestätigt
	before  map[string]string
	added   [colorCount]bool // Zeilen mit dem Hinweis "ergänzt"
}

func forgetImport() {
	imported.pending, imported.before, imported.added = false, nil, [colorCount]bool{}
}

func drawImageRow(dc uintptr, card func(rect, string)) {
	r := prefRow(rowImage)
	if !imported.pending {
		card(r, "Farben aus Bild  (Strg+V)")
		greyButton(dc, rightButton(r, 0), "Bild wählen …", fontBold)
		return
	}
	n := 0
	for _, i := range appColors {
		if imported.added[i] {
			n++
		}
	}
	label := "Aus Bild übernommen"
	if n > 0 {
		label += "  •  " + plural(n, "Farbe ergänzt", "Farben ergänzt")
	}
	card(r, label)
	button(dc, rightButton(r, 1), "Behalten")
	greyButton(dc, rightButton(r, 0), "Verwerfen", fontBold)
}

// drawAdded kennzeichnet eine Farbzeile, deren Farbe nicht aus dem Bild stammt.
func drawAdded(dc uintptr, r rect, i int) {
	left := int(r.L) + px(190)
	if !imported.added[i] || left+px(80) > int(hexRect(r).L) {
		return
	}
	tag := rc(left, int(r.T)+px(9), left+px(72), int(r.B)-px(9))
	roundBox(dc, tag, ref(mix(theme[cCard], theme[cAccent], 25)), px(6))
	roundFrame(dc, tag, int32(max(1, px(1))), col(cAccent), px(6))
	label := "ergänzt"
	if i == cPreview { // aus dem Bild, aber für die Vorschaubilder nachgestellt
		label = "angepasst"
	}
	text(dc, label, tag, font, on(mix(theme[cCard], theme[cAccent], 25)), centered)
}

func clickImageRow(x, y int) bool {
	r := prefRow(rowImage)
	if !inside(x, y, r) {
		return false
	}
	switch {
	case !imported.pending && inside(x, y, rightButton(r, 0)):
		chooseImage()
	case imported.pending && inside(x, y, rightButton(r, 1)): // Markierungen bleiben sichtbar
		imported.pending, imported.before = false, nil
		invalidate.Call(prefsWindow, 0, 0)
	case imported.pending && inside(x, y, rightButton(r, 0)):
		config.Colors = imported.before
		forgetImport()
		colorsChanged()
	}
	return true
}

func applyImage(img image.Image, err error) {
	var t, added = [colorCount]uint32{}, [colorCount]bool{}
	ok := false
	if err == nil {
		t, added, ok = imageColors(img)
	}
	if !ok {
		notice("Farben aus Bild", "Das Bild konnte nicht gelesen werden. Es gehen PNG, JPG und GIF sowie Bildschirmfotos aus der Zwischenablage.")
		return
	}
	endPrefsEdit(false)
	if !imported.pending { // "Verwerfen" führt immer zum Stand vor dem ersten Bild
		imported.before = maps.Clone(config.Colors)
	}
	colors := maps.Clone(config.Colors)
	if colors == nil {
		colors = map[string]string{}
	}
	for _, i := range appColors {
		if i >= cOk { // Meldefarben folgen aus den übernommenen
			delete(colors, colorInfo[i].key)
			continue
		}
		colors[colorInfo[i].key] = hexText(t[i])
	}
	config.Colors = colors
	for i := range colorOpen { // die ergänzten Farben sollen zu sehen sein
		colorOpen[i] = true
	}
	imported.pending, imported.added = true, added
	prefsScroll = 0
	colorsChanged()
}

func readImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	head, _, err := image.DecodeConfig(f)
	if err != nil || head.Width*head.Height > maxPixels {
		return nil, errors.New("kein passendes Bild")
	}
	if _, err := f.Seek(0, 0); err != nil {
		return nil, err
	}
	img, _, err := image.Decode(f)
	return img, err
}

func chooseImage() {
	buf := make([]uint16, 32768)
	pattern := utf16.Encode([]rune("Bilder (*.png;*.jpg;*.gif)\x00*.png;*.jpg;*.jpeg;*.gif\x00\x00"))
	o := openName{Owner: prefsWindow, Filter: &pattern[0], File: &buf[0], MaxFile: uint32(len(buf)),
		Title: u("Bildschirmfoto als Farbvorlage wählen"), Flags: 0x1000 | 0x800 | 0x8}
	o.Size = uint32(unsafe.Sizeof(o))
	if ok, _, _ := openFileName.Call(uintptr(unsafe.Pointer(&o))); ok != 0 {
		applyImage(readImage(syscall.UTF16ToString(buf)))
	}
}

// droppedFile liefert die erste Datei einer Ablage (hineingezogen oder kopiert).
func droppedFile(drop uintptr) string {
	buf := make([]uint16, 32768)
	dragQuery.Call(drop, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf)
}

func dropImage(drop uintptr) {
	path := droppedFile(drop)
	dragFinish.Call(drop)
	if prefsPage != pageColors {
		prefsPage = pageColors
		syncPrefs()
	}
	applyImage(readImage(path))
}

// pasteKey: Strg+V auf der Seite "Farben" (in Eingabefeldern bleibt es beim Einfügen von Text).
func pasteKey(m *msgT) bool {
	if m.Message != wmKeyDown || m.W != 'V' || prefsWindow == 0 || m.Hwnd != prefsWindow || prefsPage != pageColors {
		return false
	}
	if ctrl, _, _ := getKeyState.Call(0x11); int16(ctrl) >= 0 {
		return false
	}
	pasteImage()
	return true
}

func pasteImage() {
	if ok, _, _ := openClipboard.Call(prefsWindow); ok == 0 {
		return
	}
	var img image.Image
	var path string
	if drop, _, _ := getClipboardData.Call(15); drop != 0 { // kopierte Datei
		path = droppedFile(drop)
	} else if bitmap, _, _ := getClipboardData.Call(2); bitmap != 0 { // Bildschirmfoto
		img = bitmapImage(bitmap)
	}
	closeClipboard.Call()
	switch {
	case path != "":
		applyImage(readImage(path))
	case img != nil:
		applyImage(img, nil)
	default:
		notice("Farben aus Bild", "In der Zwischenablage ist kein Bild.\n\nMach zuerst ein Bildschirmfoto, zum Beispiel mit Windows + Umschalt + S.")
	}
}

func bitmapImage(bitmap uintptr) image.Image {
	var info struct {
		kind, width, height, widthBytes int32
		planes, bits                    uint16
		data                            uintptr
	}
	getObject.Call(bitmap, unsafe.Sizeof(info), uintptr(unsafe.Pointer(&info)))
	w, h := int(info.width), int(info.height)
	if w < 1 || h < 1 || w > maxPixels/h {
		return nil
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	head := struct {
		bitmapHeader
		masks [3]uint32 // Platz, falls Windows Farbmasken mitschreibt
	}{bitmapHeader: bitmapHeader{Size: 40, Width: int32(w), Height: int32(-h), Planes: 1, Bits: 32}}
	dc, _, _ := createDC.Call(0)
	defer deleteDC.Call(dc)
	lines, _, _ := getDIBitsProc.Call(dc, bitmap, 0, uintptr(h), uintptr(unsafe.Pointer(&img.Pix[0])),
		uintptr(unsafe.Pointer(&head)), 0)
	if int(lines) != h {
		return nil
	}
	for i := 0; i < len(img.Pix); i += 4 { // Windows liefert Blau, Grün, Rot
		img.Pix[i], img.Pix[i+2], img.Pix[i+3] = img.Pix[i+2], img.Pix[i], 255
	}
	return img
}
