package main

// Farben, Slicer-Erkennung und die Fenster "Slicer wählen" und "Präferenzen".

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var (
	extractIcon   = shell32.NewProc("ExtractIconExW")
	drawIcon      = user32.NewProc("DrawIconEx")
	destroyIcon   = user32.NewProc("DestroyIcon")
	createSection = gdi32.NewProc("CreateDIBSection")
)

type chooseColor struct {
	Size            uint32
	Owner, Instance uintptr
	Result          uint32
	Custom          *uint32
	Flags           uint32
	Data, Hook      uintptr
	Template        *uint16
}
type openName struct {
	Size                  uint32
	Owner, Instance       uintptr
	Filter, CustomFilter  *uint16
	MaxCustFilter, Index  uint32
	File                  *uint16
	MaxFile               uint32
	FileTitle             *uint16
	MaxFileTitle          uint32
	InitialDir, Title     *uint16
	Flags                 uint32
	FileOffset, ExtOffset uint16
	DefExt                *uint16
	CustData, Hook        uintptr
	Template              *uint16
	Reserved              uintptr
	DwReserved, FlagsEx   uint32
}

// ---- Farben (0xRRGGBB)

const (
	cBack = iota
	cSide
	cCard
	cPreview
	cAccent
	cText
	cExternal // nicht direkt herunterladbar
	cForeign  // "Nicht Meine"
	cHidden   // ausgeblendete Ordner
)

var colorInfo = []struct {
	key, label string
	def        uint32
}{
	{"hintergrund", "Hintergrund", 0x242428},
	{"seitenleiste", "Seitenleiste", 0x2D2D31},
	{"kachel", "Kacheln", 0x303035},
	{"vorschau", "Vorschau", 0x5A5A5E},
	{"knopf", "Knöpfe", 0x00AE42},
	{"schrift", "Schrift", 0xEFEFF0},
	{"extern", "Nicht direkt ladbar", 0x2F6FD0},
	{"fremd", "Nicht Meine", 0x7B4FC9},
	{"ausgeblendet", "Ausgeblendete Ordner", 0x151517},
}

var (
	theme                     [9]uint32
	editBrush                 uintptr
	prefsWindow, slicerWindow uintptr
	thresholdEdit             uintptr
	customColors              [16]uint32
)

func rgb(r, g, b int) uintptr { return uintptr(r | g<<8 | b<<16) }
func ref(c uint32) uintptr    { return rgb(int(c>>16&255), int(c>>8&255), int(c&255)) }
func col(i int) uintptr       { return ref(theme[i]) }
func dark(c uint32) bool      { return (c>>16&255)*3+(c>>8&255)*6+(c&255) < 1400 }
func on(c uint32) uintptr {
	if dark(c) {
		return ref(0xFFFFFF)
	}
	return ref(0x111111)
}
func mix(a, b uint32, p uint32) uint32 {
	var out uint32
	for s := 0; s <= 16; s += 8 {
		out |= (((a>>s&255)*(100-p) + (b>>s&255)*p) / 100) << s
	}
	return out
}
func muted() uintptr { return ref(mix(theme[cText], theme[cBack], 35)) }

func loadTheme() {
	for i, info := range colorInfo {
		theme[i] = info.def
		var v uint32
		if _, err := fmt.Sscanf(config.Colors[info.key], "#%06x", &v); err == nil {
			theme[i] = v & 0xFFFFFF
		}
	}
}

func applyTheme() {
	if editBrush != 0 {
		deleteObject.Call(editBrush)
	}
	editBrush, _, _ = createBrush.Call(col(cCard))
	for _, h := range []uintptr{window, prefsWindow, slicerWindow} {
		if h == 0 {
			continue
		}
		on := int32(0)
		if dark(theme[cBack]) {
			on = 1
		}
		if dwmAttribute.Find() == nil {
			dwmAttribute.Call(h, 20, uintptr(unsafe.Pointer(&on)), 4)
		}
		if windowTheme.Find() == nil {
			name := "Explorer"
			if on == 1 {
				name = "DarkMode_Explorer"
			}
			windowTheme.Call(h, uintptr(unsafe.Pointer(u(name))), 0)
		}
		invalidate.Call(h, 0, 0)
	}
	if search != 0 {
		invalidate.Call(search, 0, 1)
	}
}

// pickColor zeigt den Windows-Farbwähler.
func pickColor(owner uintptr, current uint32) (uint32, bool) {
	cc := chooseColor{Owner: owner, Result: uint32(ref(current)), Custom: &customColors[0], Flags: 0x1 | 0x2}
	cc.Size = uint32(unsafe.Sizeof(cc))
	if ok, _, _ := chooseColorW.Call(uintptr(unsafe.Pointer(&cc))); ok == 0 {
		return 0, false
	}
	r := cc.Result
	return (r&255)<<16 | r&0xFF00 | r>>16&255, true
}

// ---- Slicer finden

func isFile(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

var slicerWords = []string{"slicer", "studio", "orca", "cura", "prusa", "creality", "anycubic", "qidi", "elegoo", "snapmaker", "bambu", "flashforge", "ultimaker"}

// installDirs liest Installationsordner aus der Windows-Liste der Programme.
func installDirs() []string {
	var out []string
	read := func(key syscall.Handle, name string) string {
		buf := make([]uint16, 2048)
		size, kind := uint32(len(buf)*2), uint32(0)
		if syscall.RegQueryValueEx(key, u(name), nil, &kind, (*byte)(unsafe.Pointer(&buf[0])), &size) != nil || (kind != syscall.REG_SZ && kind != syscall.REG_EXPAND_SZ) {
			return ""
		}
		return syscall.UTF16ToString(buf)
	}
	const uninstall = `\Microsoft\Windows\CurrentVersion\Uninstall`
	for _, place := range []struct {
		root syscall.Handle
		path string
	}{
		{syscall.HKEY_LOCAL_MACHINE, `SOFTWARE` + uninstall},
		{syscall.HKEY_LOCAL_MACHINE, `SOFTWARE\WOW6432Node` + uninstall},
		{syscall.HKEY_CURRENT_USER, `SOFTWARE` + uninstall},
	} {
		var list syscall.Handle
		if syscall.RegOpenKeyEx(place.root, u(place.path), 0, syscall.KEY_READ, &list) != nil {
			continue
		}
		for i := uint32(0); ; i++ {
			name := make([]uint16, 256)
			n := uint32(len(name))
			if syscall.RegEnumKeyEx(list, i, &name[0], &n, nil, nil, nil, nil) != nil {
				break
			}
			var key syscall.Handle
			if syscall.RegOpenKeyEx(list, &name[0], 0, syscall.KEY_READ, &key) != nil {
				continue
			}
			if dir := strings.Trim(read(key, "InstallLocation"), `" `); dir != "" {
				out = append(out, dir)
			}
			icon, _, _ := strings.Cut(read(key, "DisplayIcon"), ",")
			if icon = strings.Trim(icon, `" `); icon != "" {
				out = append(out, filepath.Dir(icon))
			}
			syscall.RegCloseKey(key)
		}
		syscall.RegCloseKey(list)
	}
	return out
}

func detectSlicers() []string {
	var found []string
	check := func(dir string) {
		if !filepath.IsAbs(dir) {
			return
		}
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if _, known := slicerExes[strings.ToLower(e.Name())]; known && !e.IsDir() {
				found = append(found, filepath.Join(dir, e.Name()))
			}
		}
	}
	for _, dir := range installDirs() {
		check(dir)
	}
	local := os.Getenv("LOCALAPPDATA")
	roots := []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), local}
	if local != "" {
		roots = append(roots, filepath.Join(local, "Programs"))
	}
	for _, root := range roots {
		if root == "" {
			continue
		}
		entries, _ := os.ReadDir(root)
		for _, e := range entries {
			name := strings.ToLower(e.Name())
			for _, word := range slicerWords {
				if e.IsDir() && strings.Contains(name, word) {
					dir := filepath.Join(root, e.Name())
					check(dir)
					subs, _ := os.ReadDir(dir) // z. B. Prusa3D\PrusaSlicer
					for _, s := range subs {
						if s.IsDir() {
							check(filepath.Join(dir, s.Name()))
						}
					}
					break
				}
			}
		}
	}
	return found
}

// iconColor bestimmt die Logofarbe aus dem Programmsymbol.
func iconColor(path string) (uint32, bool) {
	var icon uintptr
	extractIcon.Call(uintptr(unsafe.Pointer(u(path))), 0, uintptr(unsafe.Pointer(&icon)), 0, 1)
	if icon == 0 {
		return 0, false
	}
	defer destroyIcon.Call(icon)
	head := bitmapHeader{Size: 40, Width: 32, Height: -32, Planes: 1, Bits: 32}
	var bits unsafe.Pointer
	bmp, _, _ := createSection.Call(0, uintptr(unsafe.Pointer(&head)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		return 0, false
	}
	defer deleteObject.Call(bmp)
	dc, _, _ := createDC.Call(0)
	defer deleteDC.Call(dc)
	old, _, _ := selectObject.Call(dc, bmp)
	drawIcon.Call(dc, 0, 0, icon, 32, 32, 0, 0, 3)
	color, ok := dominantColor(unsafe.Slice((*byte)(bits), 32*32*4))
	selectObject.Call(dc, old)
	return color, ok
}

var proposals = []struct {
	name  string
	color uint32
}{{"Violett", 0x7B4FC9}, {"Magenta", 0xB83A7E}, {"Petrol", 0x2E6F7E}, {"Bernstein", 0xB7791F}}

func setLogo(s *Slicer, n int) {
	if c, ok := logoColor(s.Name); ok {
		s.Logo = c
	} else if c, ok := iconColor(s.Path); ok {
		s.Logo = c
	} else {
		s.Logo, s.Proposed = proposals[n%len(proposals)].color, true
	}
}

// refreshSlicers sucht neu; Auswahl und Farben bleiben erhalten.
func refreshSlicers() {
	first := config.Slicers == nil
	found := detectSlicers()
	// Früher gewählten Pfad übernehmen.
	if first && config.Slicer != "" && isFile(config.Slicer) {
		found = append([]string{config.Slicer}, found...)
	}
	list, added := mergeSlicers(config.Slicers, found, isFile)
	for _, i := range added {
		setLogo(&list[i], i)
	}
	config.Slicers = list
	if first && len(list) > 0 {
		pick := 0
		for i, s := range list {
			if config.Slicer != "" && samePath(s.Path, config.Slicer) {
				pick = i
				break
			}
			if s.Name == "Bambu Studio" {
				pick = i
			}
		}
		list[pick].Selected, config.Default = true, list[pick].Path
	}
	config.Threshold = clampThreshold(config.Threshold)
	store()
	slicersChanged()
}

func slicersChanged() {
	if window != 0 {
		updateScroll()
		repaint()
	}
	for _, h := range []uintptr{slicerWindow, prefsWindow} {
		if h != 0 {
			var r rect
			if h == slicerWindow {
				r = windowRect(px(660), slicerHeight())
			} else {
				r = windowRect(px(880), prefsHeight())
			}
			setWindowPos.Call(h, 0, 0, 0, uintptr(r.R-r.L), uintptr(r.B-r.T), 0x2|0x4|0x10)
			invalidate.Call(h, 0, 0)
		}
	}
}

func openWith(s Slicer, f File) {
	if _, err := os.Stat(f.Path); err != nil {
		alert("Die Datei gibt es nicht mehr. Bitte auf „Aktualisieren“ klicken.")
		return
	}
	if !isFile(s.Path) {
		alert(s.Name + " wurde nicht mehr gefunden.")
		refreshSlicers()
		return
	}
	cmd := exec.Command(s.Path, f.Path)
	cmd.Dir = filepath.Dir(s.Path)
	if err := cmd.Start(); err != nil {
		alert(s.Name + " konnte nicht gestartet werden: " + err.Error())
		return
	}
	go cmd.Wait()
}

// ---- Gemeinsames für die Zusatzfenster

const toolStyle = 0x00C80000 // Titelleiste mit Schließen-Knopf

func windowRect(w, h int) rect {
	r := rc(0, 0, w, h)
	adjustRect.Call(uintptr(unsafe.Pointer(&r)), toolStyle, 0)
	return r
}

func openTool(handle *uintptr, class, title string, w, h int) {
	if *handle != 0 {
		showWindow.Call(*handle, 9)
		setForeground.Call(*handle)
		return
	}
	r := windowRect(w, h)
	*handle, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u(class))), uintptr(unsafe.Pointer(u(title))),
		toolStyle|0x10000000|0x02000000, 0x80000000, 0x80000000, uintptr(r.R-r.L), uintptr(r.B-r.T), window, 0, appInstance, 0)
	applyTheme()
}

// ---- Fenster "Slicer wählen"

func slicerRow(i int) rect {
	y := px(16 + i*54)
	return rc(px(16), y, px(644), y+px(48))
}
func slicerListEnd() int { return int(slicerRow(max(1, len(config.Slicers))).T) }
func slicerHeight() int  { return slicerListEnd() + px(56) }
func slicerButton(i int) rect {
	l := px(16 + i*320)
	return rc(l, slicerListEnd()+px(6), l+px(308), slicerListEnd()+px(42))
}

func openSlicerWindow() {
	refreshSlicers()
	openTool(&slicerWindow, "ThreeMFSlicer", "Slicer wählen", px(660), slicerHeight())
}

func toggleSlicer(i int) {
	config.Slicers[i].Selected = !config.Slicers[i].Selected
	s := config.Slicers[i]
	store()
	slicersChanged()
	if s.Selected && s.Proposed {
		name := "Violett"
		for _, p := range proposals {
			if p.color == s.Logo {
				name = p.name
			}
		}
		alert("Für " + s.Name + " konnte ich keine Logofarbe ermitteln.\n\nMein Vorschlag ist " + name + ". Bitte sieh ihn dir in den Präferenzen an und ändere ihn, wenn er dir nicht gefällt.")
		openPrefs()
	}
}

func searchSlicer() {
	buf := make([]uint16, 32768)
	pattern := utf16.Encode([]rune("Programme (*.exe)\x00*.exe\x00\x00"))
	o := openName{Owner: slicerWindow, Filter: &pattern[0], File: &buf[0], MaxFile: uint32(len(buf)),
		Title: u("Programmdatei des Slicers auswählen"), Flags: 0x1000 | 0x800 | 0x8}
	o.Size = uint32(unsafe.Sizeof(o))
	if ok, _, _ := openFileName.Call(uintptr(unsafe.Pointer(&o))); ok == 0 {
		return
	}
	path := syscall.UTF16ToString(buf)
	list, added := mergeSlicers(config.Slicers, []string{path}, isFile)
	for _, i := range added {
		setLogo(&list[i], i)
	}
	config.Slicers = list
	for i, s := range list {
		if samePath(s.Path, path) && !s.Selected {
			toggleSlicer(i) // hinzugefügt und gleich ausgewählt
			return
		}
	}
}

func slicerProc(hwnd, msg, w, l uintptr) uintptr {
	switch msg {
	case wmPaint:
		paintBuffered(hwnd, func(dc uintptr) {
			box(dc, rc(0, 0, px(2000), px(4000)), col(cBack))
			for i, s := range config.Slicers {
				r := slicerRow(i)
				box(dc, r, col(cCard))
				check := rc(int(r.L)+px(12), int(r.T)+px(14), int(r.L)+px(32), int(r.T)+px(34))
				if s.Selected {
					box(dc, check, col(cAccent))
					text(dc, "\uE73E", check, iconFont, on(theme[cAccent]), centered)
				} else {
					frame(dc, check, int32(max(1, px(2))), muted())
				}
				left, right := int(r.L)+px(44), int(r.R)-px(8)
				text(dc, s.Name, rc(left, int(r.T)+px(4), right, int(r.T)+px(26)), fontBold, on(theme[cCard]), leftLine)
				text(dc, s.Path, rc(left, int(r.T)+px(25), right, int(r.T)+px(45)), font, muted(), 0x4|0x20|0x4000)
			}
			if len(config.Slicers) == 0 {
				text(dc, "Kein Slicer gefunden. Nutze „Slicer suchen …“.", slicerRow(0), font, on(theme[cBack]), centered)
			}
			button(dc, slicerButton(0), "Slicer suchen …")
			greyButton(dc, slicerButton(1), "Aktualisieren", fontBold)
		})
		return 0
	case wmLButtonUp:
		x, y := xy(l)
		for i := range config.Slicers {
			if inside(x, y, slicerRow(i)) {
				toggleSlicer(i)
				return 0
			}
		}
		if inside(x, y, slicerButton(0)) {
			searchSlicer()
		} else if inside(x, y, slicerButton(1)) {
			refreshSlicers()
		}
		return 0
	case wmKeyDown:
		if w == 0x74 {
			refreshSlicers()
		}
		return 0
	case wmDestroy:
		slicerWindow = 0
		return 0
	}
	r, _, _ := defWindowProc.Call(hwnd, msg, w, l)
	return r
}

// ---- Fenster "Präferenzen": links App-Farben, rechts Slicer.

func prefRow(column, i int) rect {
	x, y := px(16+column*440), px(16+i*46)
	return rc(x, y, x+px(408), y+px(38))
}
func resetRect(r rect) rect {
	return rect{r.R - int32(px(116)), r.T + int32(px(5)), r.R - int32(px(6)), r.B - int32(px(5))}
}

func chosen() []int {
	var list []int
	for i, s := range config.Slicers {
		if s.Selected {
			list = append(list, i)
		}
	}
	return list
}
func prefsHeight() int { return int(prefRow(0, max(len(colorInfo)+3, len(chosen())+2)).T) + px(8) }

func thresholdRect() rect {
	r := prefRow(1, 1)
	return rc(int(r.L)+px(180), int(r.T)+px(7), int(r.L)+px(240), int(r.B)-px(7))
}

func openPrefs() {
	if prefsWindow != 0 {
		openTool(&prefsWindow, "", "", 0, 0)
		return
	}
	openTool(&prefsWindow, "ThreeMFPraeferenzen", "Präferenzen", px(880), prefsHeight())
	r := thresholdRect()
	thresholdEdit, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u("EDIT"))), uintptr(unsafe.Pointer(u(strconv.Itoa(clampThreshold(config.Threshold))))),
		0x40000000|0x10000000|0x00800000|0x2000|0x1, uintptr(r.L), uintptr(r.T), uintptr(r.R-r.L), uintptr(r.B-r.T), prefsWindow, 0, appInstance, 0)
	sendMessage.Call(thresholdEdit, wmSetFont, fontBold, 1)
	sendMessage.Call(thresholdEdit, 0xC5, 2, 0)
}

// commitThreshold übernimmt die Zahl; zu kleine Werte werden auf das Minimum gesetzt.
func commitThreshold() {
	if thresholdEdit == 0 {
		return
	}
	n, _ := strconv.Atoi(strings.TrimSpace(editText(thresholdEdit)))
	n = clampThreshold(n)
	if editText(thresholdEdit) != strconv.Itoa(n) {
		setWindowText.Call(thresholdEdit, uintptr(unsafe.Pointer(u(strconv.Itoa(n)))))
	}
	if n != config.Threshold {
		config.Threshold = n
		store()
		slicersChanged()
	}
}

func drawPrefs(dc uintptr) {
	box(dc, rc(0, 0, px(2000), px(4000)), col(cBack))
	colorRow := func(r rect, label string, color uint32) {
		box(dc, r, col(cCard))
		text(dc, label, rect{r.L + int32(px(12)), r.T, r.R - int32(px(194)), r.B}, font, on(theme[cCard]), leftLine)
		s := rect{r.R - int32(px(186)), r.T + int32(px(7)), r.R - int32(px(128)), r.B - int32(px(7))}
		greyButton(dc, resetRect(r), "Zurücksetzen", font)
		box(dc, rect{s.L - 1, s.T - 1, s.R + 1, s.B + 1}, on(theme[cCard]))
		box(dc, s, ref(color))
	}
	for i, info := range colorInfo {
		colorRow(prefRow(0, i), info.label, theme[i])
	}
	button(dc, prefRow(0, len(colorInfo)), "Alle Farben zurücksetzen")
	greyButton(dc, prefRow(0, len(colorInfo)+1), "+  API hinzufügen", fontBold)
	greyButton(dc, prefRow(0, len(colorInfo)+2), fmt.Sprintf("Nach Update suchen (Version %d)", currentVersion()), fontBold)

	r := prefRow(1, 0)
	box(dc, r, col(cCard))
	text(dc, "Standard-Slicer", rect{r.L + int32(px(12)), r.T, r.R, r.B}, font, on(theme[cCard]), leftLine)
	name := "keiner ausgewählt"
	if s, ok := defaultSlicer(config); ok {
		name = s.Name
	}
	greyButton(dc, rect{r.L + int32(px(180)), r.T + int32(px(5)), r.R - int32(px(6)), r.B - int32(px(5))}, name+"  ▾", fontBold)
	r = prefRow(1, 1)
	box(dc, r, col(cCard))
	text(dc, "Zusammenfassen ab", rect{r.L + int32(px(12)), r.T, r.R, r.B}, font, on(theme[cCard]), leftLine)
	text(dc, "Slicern (mind. 3)", rect{r.L + int32(px(250)), r.T, r.R, r.B}, font, on(theme[cCard]), leftLine)
	for n, i := range chosen() {
		s := config.Slicers[i]
		label := s.Name
		if s.Proposed {
			label += " (Vorschlag)"
		}
		colorRow(prefRow(1, n+2), label, s.color())
	}
}

func clickPrefs(x, y int) {
	for i := range colorInfo {
		r := prefRow(0, i)
		if inside(x, y, resetRect(r)) {
			delete(config.Colors, colorInfo[i].key)
		} else if inside(x, y, r) {
			v, ok := pickColor(prefsWindow, theme[i])
			if !ok {
				return
			}
			if config.Colors == nil {
				config.Colors = map[string]string{}
			}
			config.Colors[colorInfo[i].key] = fmt.Sprintf("#%06X", v)
		} else {
			continue
		}
		loadTheme()
		store()
		applyTheme()
		return
	}
	if inside(x, y, prefRow(0, len(colorInfo))) {
		config.Colors = nil
		for i := range config.Slicers {
			config.Slicers[i].Color = ""
		}
		loadTheme()
		store()
		applyTheme()
		repaint()
		return
	}
	if inside(x, y, prefRow(0, len(colorInfo)+1)) {
		a := newAPI(config.APIs)
		config.APIs = append(config.APIs, a)
		store()
		clampSide()
		repaint()
		alert("„" + a.Name + "“ steht jetzt in der Seitenleiste.\nUmbenennen über den Stift, Entfernen per Rechtsklick.")
		return
	}
	if inside(x, y, prefRow(0, len(colorInfo)+2)) {
		startUpdate()
		return
	}
	if inside(x, y, prefRow(1, 0)) {
		var list []menuItem
		for _, i := range chosen() {
			s := config.Slicers[i]
			list = append(list, menuItem{label: s.Name, action: func() {
				config.Default = s.Path
				store()
				slicersChanged()
			}})
		}
		if list != nil {
			popup(list)
		}
		return
	}
	for n, i := range chosen() {
		r := prefRow(1, n+2)
		if inside(x, y, resetRect(r)) {
			config.Slicers[i].Color = ""
		} else if inside(x, y, r) {
			v, ok := pickColor(prefsWindow, config.Slicers[i].color())
			if !ok {
				return
			}
			config.Slicers[i].Color, config.Slicers[i].Proposed = fmt.Sprintf("#%06X", v), false
		} else {
			continue
		}
		store()
		slicersChanged()
		return
	}
}

func prefsProc(hwnd, msg, w, l uintptr) uintptr {
	switch msg {
	case wmPaint:
		paintBuffered(hwnd, drawPrefs)
		return 0
	case wmLButtonUp:
		setFocus.Call(hwnd) // Zahlenfeld verlassen übernimmt den Wert
		clickPrefs(xy(l))
		return 0
	case wmCommand:
		if l == thresholdEdit && w>>16 == 0x200 {
			commitThreshold()
		}
		return 0
	case wmCtlColorEdit:
		setTextColor.Call(w, on(theme[cCard]))
		setBkColor.Call(w, col(cCard))
		return editBrush
	case wmClose:
		commitThreshold()
	case wmDestroy:
		commitThreshold()
		prefsWindow, thresholdEdit = 0, 0
		return 0
	}
	r, _, _ := defWindowProc.Call(hwnd, msg, w, l)
	return r
}
