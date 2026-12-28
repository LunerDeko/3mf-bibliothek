// Fenster "Verschieben nach": Ordnerbaum mit Suche statt verschachtelter Untermenüs.
package main

import (
	"path/filepath"
	"unsafe"
)

var (
	enableWindow  = user32.NewProc("EnableWindow")
	getWindowRect = user32.NewProc("GetWindowRect")

	moveDialog uintptr // das Fenster, 0: zu
	moveEdit   uintptr // Suchfeld darin
	moveHover  = hoverArea{at: point{-1, -1}}
	mover      struct {
		file     File
		expanded map[string]bool
		rows     []Row
		target   string
		chosen   bool // target gilt
		top      int  // erste sichtbare Zeile
		double   bool // zweiter Klick eines Doppelklicks
		visible  int  // Zeilen, die ins Fenster passen
	}
)

const (
	moveWidth = 640
	moveStyle = 0x00C80000 // feste Größe, nur Titelleiste und Schließen
)

// moveHeight: richtet sich nach der Zahl der Zeilen.
func moveHeight() int { return 56 + mover.visible*28 + 72 }

func moveRowRect(i int) rect {
	top := px(56) + i*px(28)
	return rc(px(12), top, px(moveWidth-22), top+px(28))
}

func moveArrow(r rect, row Row) rect {
	l := int(r.L) + px(4) + row.Depth*px(18)
	return rc(l, int(r.T), l+px(22), int(r.B))
}

func moveButtons() (ok, cancel rect) {
	top := px(moveHeight() - 52)
	cancel = rc(px(moveWidth-142), top, px(moveWidth-12), top+px(36))
	ok = rc(int(cancel.L)-px(150), top, int(cancel.L)-px(10), top+px(36))
	return ok, cancel
}

func moveAllowed() bool { return mover.chosen && mover.target != mover.file.Sub }

// refreshMove baut die Liste neu auf; bei einer Suche ist der erste Treffer markiert.
func refreshMove() {
	term := editText(moveEdit)
	rows, hit := moveRows(dirs, mover.expanded, term)
	mover.rows, mover.top = rows, 0
	if len(hit) > 0 || term != "" {
		mover.chosen = false
		for i, r := range rows {
			if hit[r.Rel] && r.Rel != mover.file.Sub {
				mover.target, mover.chosen = r.Rel, true
				scrollMove(i - mover.visible + 1)
				break
			}
		}
	}
	invalidate.Call(moveDialog, 0, 0)
}

func scrollMove(top int) {
	mover.top = max(0, min(top, len(mover.rows)-mover.visible))
}

func openMoveWindow(f File) {
	if moveDialog != 0 {
		return
	}
	mover.file, mover.chosen, mover.top, mover.double = f, false, 0, false
	// Der Weg zum jetzigen Ordner ist schon aufgeklappt.
	mover.expanded = openOnly(f.Sub, "")
	var main rect // mittig über der Anwendung, so hoch wie sie Platz lässt
	getWindowRect.Call(window, uintptr(unsafe.Pointer(&main)))
	mover.visible = max(12, min(24, (int(main.B-main.T)-px(200))/px(28)))
	size := rc(0, 0, px(moveWidth), px(moveHeight()))
	adjustRect.Call(uintptr(unsafe.Pointer(&size)), moveStyle, 0)
	w, h := int(size.R-size.L), int(size.B-size.T)
	x, y := (int(main.L)+int(main.R)-w)/2, (int(main.T)+int(main.B)-h)/2
	moveDialog, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u("ThreeMFVerschieben"))), uintptr(unsafe.Pointer(u("Verschieben nach"))),
		moveStyle|0x10000000|0x02000000, uintptr(x), uintptr(y), uintptr(w), uintptr(h), window, 0, appInstance, 0)
	if moveDialog == 0 {
		return
	}
	moveEdit, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u("EDIT"))), 0, 0x40000000|0x10000000|0x80,
		uintptr(px(76)), uintptr(px(18)), uintptr(px(moveWidth-92)), uintptr(px(22)), moveDialog, 0, appInstance, 0)
	sendMessage.Call(moveEdit, wmSetFont, font, 1)
	applyTheme()
	refreshMove()
	for i, r := range mover.rows {
		if r.Rel == f.Sub {
			scrollMove(i - mover.visible/2)
		}
	}
	enableWindow.Call(window, 0)
	setForeground.Call(moveDialog)
	setFocus.Call(moveEdit)
}

func closeMove() {
	enableWindow.Call(window, 1) // zuerst, damit der Fokus zurückkommt
	destroyWindow.Call(moveDialog)
}

// confirmMove schließt das Fenster und verschiebt dann.
func confirmMove() {
	if !moveAllowed() {
		return
	}
	f, target := mover.file, mover.target
	closeMove()
	moveFile(f, target)
}

func drawMove(dc uintptr) {
	moveHover.begin()
	box(dc, rc(0, 0, px(2000), px(2000)), col(cBack))
	text(dc, "Suche", rc(px(14), px(12), px(68), px(46)), font, on(theme[cBack]), leftLine)
	roundBox(dc, rc(px(70), px(12), px(moveWidth-12), px(46)), col(cCard), smallRadius())
	for i := 0; i < mover.visible && mover.top+i < len(mover.rows); i++ {
		row, r := mover.rows[mover.top+i], moveRowRect(i)
		fill, color, faint := theme[cBack], on(theme[cBack]), muted()
		selected := mover.chosen && row.Rel == mover.target
		if selected {
			fill, color, faint = theme[cAccent], on(theme[cAccent]), on(theme[cAccent])
		}
		hoverFill(dc, r, fill)
		arrow := moveArrow(r, row)
		if row.HasKids {
			glyph := "\uE76C"
			if row.Open {
				glyph = "\uE70D"
			}
			text(dc, glyph, arrow, iconFont, color, centered)
		}
		right := r.R - int32(px(8))
		if row.Rel == mover.file.Sub {
			text(dc, "liegt hier", rect{right - int32(px(70)), r.T, right, r.B}, font, faint, 0x2|0x4|0x20)
			right -= int32(px(78))
			if !selected {
				color = muted()
			}
		}
		text(dc, row.Name, rect{arrow.R + int32(px(4)), r.T, right, r.B}, font, color, leftLine)
	}
	if len(mover.rows) == 0 {
		text(dc, "Kein Ordner gefunden.", moveRowRect(0), font, muted(), centered)
	}
	if n := len(mover.rows); n > mover.visible { // Rollbalken
		top, height := int(moveRowRect(0).T), mover.visible*px(28)
		y := top + height*mover.top/n
		box(dc, rc(px(moveWidth-18), y, px(moveWidth-12), y+height*mover.visible/n), ref(mix(theme[cCard], theme[cText], 30)))
	}
	ok, cancel := moveButtons()
	if moveAllowed() {
		button(dc, ok, "Verschieben")
	} else {
		roundBox(dc, ok, col(cCard), smallRadius())
		text(dc, "Verschieben", ok, font, muted(), centered)
	}
	greyButton(dc, cancel, "Abbrechen", fontBold)
	// Datei und darunter das Ziel, auch wenn es gerade weggerollt ist.
	right := int(ok.L) - px(10)
	text(dc, filepath.Base(mover.file.Path), rc(px(14), int(ok.T)-px(8), right, int(ok.T)+px(16)), font, muted(), leftLine)
	target := "Noch kein Ziel gewählt"
	if mover.chosen {
		target = "→ " + mover.target
		if mover.target == "" {
			target = "→ " + mainFolder
		}
	}
	// 0x4000: bei langen Pfaden in der Mitte kürzen, der Zielordner bleibt lesbar.
	text(dc, target, rc(px(14), int(ok.T)+px(18), right, int(ok.T)+px(44)), fontBold, on(theme[cBack]), 0x4|0x20|0x4000)
}

func clickMove(x, y int) {
	double := mover.double
	mover.double = false
	ok, cancel := moveButtons()
	switch {
	case inside(x, y, ok):
		confirmMove()
		return
	case inside(x, y, cancel):
		closeMove()
		return
	}
	for i := 0; i < mover.visible && mover.top+i < len(mover.rows); i++ {
		row, r := mover.rows[mover.top+i], moveRowRect(i)
		if !inside(x, y, r) {
			continue
		}
		if row.HasKids && editText(moveEdit) == "" && inside(x, y, moveArrow(r, row)) {
			if row.Open {
				delete(mover.expanded, row.Rel)
			} else {
				mover.expanded = openOnly(mover.file.Sub, row.Rel)
			}
			mover.rows, _ = moveRows(dirs, mover.expanded, "")
			// Der angeklickte Ordner bleibt unter der Maus stehen.
			top := mover.top
			for j, other := range mover.rows {
				if other.Rel == row.Rel {
					top = j - i
				}
			}
			scrollMove(top)
		} else {
			mover.target, mover.chosen = row.Rel, true
			if double {
				confirmMove()
				return
			}
		}
		invalidate.Call(moveDialog, 0, 0)
		return
	}
}

func moveProc(hwnd, msg, w, l uintptr) uintptr {
	switch msg {
	case wmPaint:
		paintBuffered(hwnd, drawMove)
		return 0
	case wmEraseBkgnd:
		return 1
	case wmCtlColorEdit:
		setTextColor.Call(w, on(theme[cCard]))
		setBkColor.Call(w, col(cCard))
		return editBrush
	case wmCommand:
		if l == moveEdit && moveEdit != 0 && w>>16 == 0x300 {
			refreshMove()
		}
		return 0
	case wmMouseWheel:
		if int16(w>>16) > 0 {
			scrollMove(mover.top - 3)
		} else {
			scrollMove(mover.top + 3)
		}
		invalidate.Call(hwnd, 0, 0)
		return 0
	case wmMouseMove:
		trackLeave(hwnd)
		x, y := xy(l)
		moveHover.move(hwnd, x, y)
		return 0
	case 0x2A3: // Maus hat das Fenster verlassen
		moveHover.move(hwnd, -1, -1)
		return 0
	case wmLButtonDblClk:
		mover.double = true // erst beim Loslassen handeln, sonst trifft es das Hauptfenster
		return 0
	case wmLButtonUp:
		clickMove(xy(l))
		return 0
	case wmClose:
		closeMove()
		return 0
	case wmDestroy:
		moveDialog, moveEdit = 0, 0
		return 0
	}
	r, _, _ := defWindowProc.Call(hwnd, msg, w, l)
	return r
}
