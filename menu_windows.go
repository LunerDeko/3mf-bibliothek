// Aufklappmenüs in den Farben der Anwendung: Windows führt sie, gezeichnet werden sie selbst.
package main

import (
	"strings"
	"syscall"
	"unsafe"
)

var (
	setMenuInfo    = user32.NewProc("SetMenuInfo")
	excludeClip    = gdi32.NewProc("ExcludeClipRect")
	getProcAddress = kernel32.NewProc("GetProcAddress")
)

const (
	wmDrawItem    = 0x2B
	wmMeasureItem = 0x2C
)

type menuItem struct {
	label   string // leer: Trennlinie; nach \t rechtsbündiger Zusatz
	detail  string // zweite Spalte, durch einen Strich vom Namen getrennt
	column  int    // Breite der Namensspalte, setzt popup
	action  func()
	sub     []menuItem
	disable bool
	swatch  string // Farbcode: Quadrat vor dem Namen
	breaks  bool   // neue Spalte
}

type measureItem struct {
	ctlType, ctlID, itemID, width, height uint32
	data                                  uintptr
}

type drawItem struct {
	ctlType, ctlID, itemID, action, state uint32
	hwnd, dc                              uintptr
	area                                  rect
	data                                  uintptr
}

// menuEntries: die Einträge des gerade offenen Menüs; itemData ist der Platz + 1.
var menuEntries []menuItem

// darkMenus stellt auch den Rahmen der Menüs dunkel oder hell. Windows bietet
// dafür nur unbenannte Funktionen (Nummer 135 und 136) ab Windows 10 1903.
func darkMenus() {
	lib, err := syscall.LoadLibrary("uxtheme.dll")
	if err != nil {
		return
	}
	mode := uintptr(3) // hell
	if dark(theme[cCard]) {
		mode = 2
	}
	if set, _, _ := getProcAddress.Call(uintptr(lib), 135); set != 0 {
		syscall.SyscallN(set, mode)
	}
	if flush, _, _ := getProcAddress.Call(uintptr(lib), 136); flush != 0 {
		syscall.SyscallN(flush)
	}
}

// popup zeigt ein Menü an der Maus und führt den gewählten Eintrag aus.
func popup(list []menuItem) { popupAt(window, list) }

func popupAt(owner uintptr, list []menuItem) {
	darkMenus()
	menuEntries = menuEntries[:0]
	var actions []func()
	var build func([]menuItem) uintptr
	build = func(list []menuItem) uintptr {
		m, _, _ := createMenu.Call()
		column := nameColumn(list)
		for _, it := range list {
			it.column = column
			menuEntries = append(menuEntries, it)
			data := uintptr(len(menuEntries))
			const ownerDraw = 0x100
			switch {
			case it.label == "":
				appendMenu.Call(m, ownerDraw|0x800, 0, data)
			case it.sub != nil:
				appendMenu.Call(m, ownerDraw|0x10, build(it.sub), data)
			default:
				flags := uintptr(ownerDraw)
				if it.disable {
					flags |= 1
				}
				if it.breaks {
					flags |= 0x40
				}
				actions = append(actions, it.action)
				appendMenu.Call(m, flags, uintptr(len(actions)), data)
			}
		}
		return m
	}
	m := build(list)
	brush, _, _ := createBrush.Call(col(cCard))
	defer deleteObject.Call(brush)
	defer destroyMenu.Call(m) // entfernt auch die Untermenüs
	info := struct {
		size, mask, style, maxHeight uint32
		back                         uintptr
		help                         uint32
		data                         uintptr
	}{mask: 0x2 | 0x80000000, back: brush} // Hintergrund, auch in Untermenüs
	info.size = uint32(unsafe.Sizeof(info))
	setMenuInfo.Call(m, uintptr(unsafe.Pointer(&info)))
	var at point
	getCursorPos.Call(uintptr(unsafe.Pointer(&at)))
	id, _, _ := trackMenu.Call(m, 0x100|0x2, uintptr(at.X), uintptr(at.Y), 0, owner, 0)
	if id > 0 && int(id) <= len(actions) && actions[id-1] != nil {
		actions[id-1]()
	}
}

// nameColumn: so breit wie der längste Name mit zweiter Spalte.
func nameColumn(list []menuItem) int {
	dc, _, _ := createDC.Call(0)
	defer deleteDC.Call(dc)
	width := 0
	for _, it := range list {
		if it.detail != "" {
			name, _, _ := strings.Cut(it.label, "\t")
			width = max(width, textWidth(dc, name, font))
		}
	}
	return width
}

func menuEntry(data uintptr) (menuItem, bool) {
	if data < 1 || int(data) > len(menuEntries) {
		return menuItem{}, false
	}
	return menuEntries[data-1], true
}

func measureMenuItem(l uintptr) {
	m := (*measureItem)(*(*unsafe.Pointer)(unsafe.Pointer(&l)))
	it, ok := menuEntry(m.data)
	if !ok {
		return
	}
	if it.label == "" {
		m.width, m.height = 0, uint32(px(9))
		return
	}
	dc, _, _ := createDC.Call(0)
	defer deleteDC.Call(dc)
	label, extra, _ := strings.Cut(it.label, "\t")
	width := textWidth(dc, label, font) + px(24)
	if it.detail != "" {
		width = it.column + px(26) + textWidth(dc, it.detail, font) + px(24)
	}
	if extra != "" {
		width += textWidth(dc, extra, font) + px(28)
	}
	if it.sub != nil {
		width += px(24)
	}
	if it.swatch != "" {
		width += px(22)
	}
	m.width, m.height = uint32(width), uint32(px(30))
}

func drawMenuItem(l uintptr) {
	d := (*drawItem)(*(*unsafe.Pointer)(unsafe.Pointer(&l)))
	it, ok := menuEntry(d.data)
	if !ok {
		return
	}
	r := d.area
	roundBox(d.dc, r, col(cCard), smallRadius())
	if it.label == "" {
		y := (r.T + r.B) / 2
		box(d.dc, rect{r.L + int32(px(10)), y, r.R - int32(px(10)), y + int32(max(1, px(1)))}, ref(mix(theme[cCard], theme[cText], 30)))
		return
	}
	textColor, extraColor := on(theme[cCard]), ref(mix(theme[cText], theme[cCard], 35))
	switch {
	case d.state&(0x2|0x4) != 0: // gesperrt: dunkler, ohne Hervorhebung
		textColor = ref(mix(theme[cText], theme[cCard], 60))
		extraColor = textColor
	case d.state&0x1 != 0: // unter der Maus
		roundBox(d.dc, r, col(cAccent), smallRadius())
		textColor, extraColor = on(theme[cAccent]), on(theme[cAccent])
	}
	setBkMode.Call(d.dc, 1)
	label, extra, _ := strings.Cut(it.label, "\t")
	left, right := r.L+int32(px(12)), r.R-int32(px(12))
	if c, ok := parseHex(it.swatch); ok {
		drawSwatch(d.dc, rect{left, (r.T+r.B)/2 - int32(px(7)), left + int32(px(14)), (r.T+r.B)/2 + int32(px(7))}, c)
		left += int32(px(22))
	}
	text(d.dc, label, rect{left, r.T, right, r.B}, font, textColor, leftLine)
	if it.detail != "" {
		line := left + int32(it.column+px(12))
		mixed := mix(theme[cCard], theme[cText], 30)
		if d.state&0x1 != 0 && d.state&(0x2|0x4) == 0 {
			mixed = mix(theme[cAccent], theme[cText], 45)
		}
		box(d.dc, rect{line, r.T + int32(px(7)), line + int32(max(1, px(1))), r.B - int32(px(7))}, ref(mixed))
		text(d.dc, it.detail, rect{line + int32(px(14)), r.T, right, r.B}, font, textColor, leftLine)
	}
	if extra != "" {
		text(d.dc, extra, rect{left, r.T, right, r.B}, font, extraColor, 0x2|0x4|0x20) // rechtsbündig
	}
	if it.sub != nil {
		text(d.dc, "\uE76C", rect{r.R - int32(px(26)), r.T, r.R - int32(px(4)), r.B}, iconFont, textColor, centered)
		// Sonst malt Windows seinen eigenen Pfeil darüber.
		excludeClip.Call(d.dc, uintptr(r.L), uintptr(r.T), uintptr(r.R), uintptr(r.B))
	}
}
