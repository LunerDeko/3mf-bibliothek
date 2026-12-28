// Eigenes Rückfragefenster im Aussehen der Anwendung, ohne Signalton.
package main

import (
	"unsafe"
)

var (
	dialogWindow uintptr
	dialogHover  = hoverArea{at: point{-1, -1}}
	dialog       struct {
		text, yes, no string
		height        int // Höhe des Textes
		answer        bool
		locked        []uintptr
	}
)

const dialogWidth = 460

func dialogButtons() (yes, no rect) {
	top := px(20) + dialog.height + px(22)
	right := px(dialogWidth - 20)
	if dialog.no == "" { // Hinweis mit nur einem Knopf
		return rc(right-px(130), top, right, top+px(36)), rect{}
	}
	no = rc(right-px(130), top, right, top+px(36))
	yes = rc(int(no.L)-px(140), top, int(no.L)-px(10), top+px(36))
	return yes, no
}

// notice zeigt einen Hinweis im selben Fenster.
func notice(title, message string) { confirm(title, message, "OK", "") }

// confirm fragt wie ein Meldungsfenster und wartet auf die Antwort.
func confirm(title, message, yes, no string) bool {
	if dialogWindow != 0 {
		return false
	}
	dialog.text, dialog.yes, dialog.no, dialog.answer = message, yes, no, false
	// Höhe des umbrochenen Textes messen (0x10 Umbruch, 0x400 nur rechnen).
	dc, _, _ := createDC.Call(0)
	selectObject.Call(dc, font)
	r := rc(0, 0, px(dialogWidth-40), 0)
	drawText.Call(dc, uintptr(unsafe.Pointer(u(message))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), 0x10|0x400|0x800)
	deleteDC.Call(dc)
	dialog.height = int(r.B)

	button, _ := dialogButtons() // den ersten Knopf gibt es immer
	size := rc(0, 0, px(dialogWidth), int(button.B)+px(18))
	adjustRect.Call(uintptr(unsafe.Pointer(&size)), pickerStyle, 0)
	w, h := int(size.R-size.L), int(size.B-size.T)
	owner := window // aus den Einstellungen heraus gehört das Fenster zu ihnen
	if prefsWindow != 0 {
		owner = prefsWindow
	}
	var main rect // Fenster mittig über dem aufrufenden Fenster
	getWindowRect.Call(owner, uintptr(unsafe.Pointer(&main)))
	x, y := (int(main.L)+int(main.R)-w)/2, (int(main.T)+int(main.B)-h)/2
	dialogWindow, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u("ThreeMFHinweis"))), uintptr(unsafe.Pointer(u(title))),
		pickerStyle|0x10000000, uintptr(x), uintptr(y), uintptr(w), uintptr(h), owner, 0, appInstance, 0)
	if dialogWindow == 0 {
		if no == "" {
			alert(message)
			return true
		}
		return ask(title, message, 0x4) == 6
	}
	applyTheme()
	// Aufrufer sperren; nur wieder freigeben, was vorher frei war.
	dialog.locked = nil
	for _, h := range []uintptr{owner, window} {
		if was, _, _ := enableWindow.Call(h, 0); was == 0 {
			dialog.locked = append(dialog.locked, h)
		}
	}
	setForeground.Call(dialogWindow)
	setFocus.Call(dialogWindow)

	var m msgT
	for dialogWindow != 0 {
		r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			postQuit.Call(0) // Programmende an die Hauptschleife weitergeben
			break
		}
		translateMsg.Call(uintptr(unsafe.Pointer(&m)))
		dispatchMsg.Call(uintptr(unsafe.Pointer(&m)))
	}
	return dialog.answer
}

func closeDialog(answer bool) {
	dialog.answer = answer
	for _, h := range dialog.locked {
		enableWindow.Call(h, 1) // zuerst, damit der Fokus zurückkommt
	}
	destroyWindow.Call(dialogWindow)
}

func drawDialog(dc uintptr) {
	dialogHover.begin()
	box(dc, rc(0, 0, px(2000), px(2000)), col(cBack))
	text(dc, dialog.text, rc(px(20), px(20), px(dialogWidth-20), px(20)+dialog.height), font, on(theme[cBack]), 0x10)
	yes, no := dialogButtons()
	button(dc, yes, dialog.yes)
	if dialog.no != "" {
		greyButton(dc, no, dialog.no, fontBold)
	}
}

func dialogProc(hwnd, msg, w, l uintptr) uintptr {
	switch msg {
	case wmPaint:
		paintBuffered(hwnd, drawDialog)
		return 0
	case wmEraseBkgnd:
		return 1
	case wmMouseMove:
		trackLeave(hwnd)
		x, y := xy(l)
		dialogHover.move(hwnd, x, y)
		return 0
	case 0x2A3: // Maus hat das Fenster verlassen
		dialogHover.move(hwnd, -1, -1)
		return 0
	case wmLButtonUp:
		x, y := xy(l)
		yes, no := dialogButtons()
		if inside(x, y, yes) {
			closeDialog(true)
		} else if dialog.no != "" && inside(x, y, no) {
			closeDialog(false)
		}
		return 0
	case 0x100: // Enter: bestätigen, Esc: abbrechen
		if w == 13 || w == 27 {
			closeDialog(w == 13)
		}
		return 0
	case wmClose:
		closeDialog(false)
		return 0
	case wmDestroy:
		dialogWindow = 0
		return 0
	}
	r, _, _ := defWindowProc.Call(hwnd, msg, w, l)
	return r
}
