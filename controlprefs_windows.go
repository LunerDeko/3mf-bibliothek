// Einstellungen → Bedienung.
package main

func drawControlsPage(dc uintptr) {
	r := prefRow(0)
	hoverFill(dc, r, theme[cCard])
	check := rc(int(r.L)+px(12), int(r.T)+px(9), int(r.L)+px(32), int(r.T)+px(29))
	if config.BackCloses {
		roundBox(dc, check, col(cAccent), px(5))
		text(dc, "\uE73E", check, iconFont, on(theme[cAccent]), centered)
	} else {
		roundFrame(dc, check, int32(max(1, px(2))), muted(), px(5))
	}
	text(dc, "Zurück schließt zuerst Farbanzeige und Auswahl", rc(int(r.L)+px(44), int(r.T), int(r.R), int(r.B)), fontBold, on(theme[cCard]), leftLine)
	for i, line := range []string{
		"Hintere Daumentaste oder Alt + ← : zurück zur letzten Ansicht.",
		"Vordere Daumentaste oder Alt + → : wieder vor.",
	} {
		t := prefRow(1 + i)
		text(dc, line, rc(int(t.L)+px(12), int(t.T), int(t.R), int(t.B)), font, muted(), leftLine)
	}
}

func clickControlsPage(x, y int) {
	if inside(x, y, prefRow(0)) {
		config.BackCloses = !config.BackCloses
		store()
		syncPrefs()
	}
}
