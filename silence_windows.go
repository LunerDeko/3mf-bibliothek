package main

// silent schluckt Tastendrücke, die Windows mit einem Ton beantworten würde.
func silent(m *msgT) bool {
	if editMenu(m) {
		return true
	}
	switch {
	case m.Message == 0x106: // Alt+Zeichen ohne Funktion (Alt+Leertaste bleibt)
		return m.W != ' '
	case m.Message == 0x102 && beepingChar(m.W):
		if m.W == 1 { // Strg+A markiert alles
			sendMessage.Call(m.Hwnd, 0xB1, 0, ^uintptr(0))
		}
		return true
	}
	return false
}

// quiet verhindert den Ton beim Klick auf ein gesperrtes Fenster und bei
// unbekannten Tasten in Menüs.
func quiet(msg, l uintptr) (uintptr, bool) {
	switch {
	case msg == 0x120: // WM_MENUCHAR: Menü schließen
		return 1 << 16, true
	case msg == 0x20 && int16(l) == -2: // WM_SETCURSOR auf gesperrtem Fenster
		if button := l >> 16 & 0xFFFF; button == 0x201 || button == 0x204 || button == 0x207 || button == 0xA1 {
			for _, h := range []uintptr{dialogWindow, colorWindow, spoolWindow, mixWindow, moveDialog, pickerWindow} {
				if h != 0 {
					setForeground.Call(h)
					break
				}
			}
		}
		return 1, true
	}
	return 0, false
}
