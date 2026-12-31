// Eigenes Rechtsklick-Menü für Textfelder im Aussehen der Anwendung. Das von
// Windows bringt zusätzlich Schreibrichtung, Steuerzeichen und IME mit.
package main

import "unsafe"

var (
	getClassName       = user32.NewProc("GetClassNameW")
	getAncestor        = user32.NewProc("GetAncestor")
	clipboardAvailable = user32.NewProc("IsClipboardFormatAvailable")
)

func isEdit(hwnd uintptr) bool {
	var name [8]uint16
	n, _, _ := getClassName.Call(hwnd, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)))
	if n != 4 {
		return false
	}
	s := string([]rune{rune(name[0]), rune(name[1]), rune(name[2]), rune(name[3])})
	return s == "Edit" || s == "EDIT"
}

// editMenu fängt ab, womit Windows sein Menü öffnen würde (Rechtsklick,
// Menütaste, Umschalt+F10), und zeigt stattdessen das eigene.
func editMenu(m *msgT) bool {
	const rightUp, keyDown, keyUp, sysKeyDown, menuKey, f10 = 0x205, 0x100, 0x101, 0x104, 0x5D, 0x79
	open := false
	switch {
	case m.Message == rightUp, m.Message == keyUp && m.W == menuKey:
		open = true
	case m.Message == keyDown && m.W == menuKey:
	case m.Message == sysKeyDown && m.W == f10:
		if shift, _, _ := getKeyState.Call(0x10); int16(shift) >= 0 {
			return false
		}
		open = true
	default:
		return false
	}
	if !isEdit(m.Hwnd) {
		return false
	}
	if open {
		showEditMenu(m.Hwnd)
	}
	return true
}

func showEditMenu(edit uintptr) {
	setFocus.Call(edit)
	send := func(msg, w, l uintptr) uintptr {
		r, _, _ := sendMessage.Call(edit, msg, w, l)
		return r
	}
	sel := send(0xB0, 0, 0) // EM_GETSEL: Anfang und Ende der Markierung
	marked := sel&0xFFFF != sel>>16&0xFFFF
	secret := send(0xD2, 0, 0) != 0 // Passwortfeld: nichts herauskopieren
	paste, _, _ := clipboardAvailable.Call(13)
	item := func(label string, ok bool, msg, w, l uintptr) menuItem {
		return menuItem{label: label, disable: !ok, action: func() { send(msg, w, l) }}
	}
	owner, _, _ := getAncestor.Call(edit, 2) // das Fenster, in dem das Feld sitzt
	popupAt(owner, []menuItem{
		item("Rückgängig\tStrg+Z", send(0xC6, 0, 0) != 0, 0x304, 0, 0),
		{},
		item("Ausschneiden\tStrg+X", marked && !secret, 0x300, 0, 0),
		item("Kopieren\tStrg+C", marked && !secret, 0x301, 0, 0),
		item("Einfügen\tStrg+V", paste != 0, 0x302, 0, 0),
		item("Löschen\tEntf", marked, 0x303, 0, 0),
		{},
		item("Alles auswählen\tStrg+A", send(0x0E, 0, 0) > 0, 0xB1, 0, ^uintptr(0)),
	})
}
