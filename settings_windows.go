package main

// Farben, Slicer-Erkennung und Gemeinsames für Zusatzfenster.

import (
	"os"
	"os/exec"
	"path/filepath"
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

var (
	theme         [colorCount]uint32
	editBrush     uintptr
	prefsWindow   uintptr
	thresholdEdit uintptr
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
func muted() uintptr { return ref(mix(theme[cText], theme[cBack], 35)) }

func loadTheme() {
	theme = themeColors(config.Colors)
	shareColors(theme)
	shareBars(config)
}

func applyTheme() {
	paintFrames()
	for _, h := range themedWindows() {
		if h == 0 || windowTheme.Find() != nil {
			continue
		}
		name := "Explorer"
		if dark(theme[cBack]) {
			name = "DarkMode_Explorer"
		}
		windowTheme.Call(h, uintptr(unsafe.Pointer(u(name))), 0)
	}
}

func themedWindows() []uintptr {
	return []uintptr{window, prefsWindow, pickerWindow, dialogWindow, moveDialog, colorWindow, spoolWindow, mixWindow, arrivalWindow}
}

// paintFrames: der schnelle Teil von applyTheme, auch für die Live-Vorschau.
func paintFrames() {
	if editBrush != 0 {
		deleteObject.Call(editBrush)
	}
	editBrush, _, _ = createBrush.Call(col(cCard))
	on := int32(0)
	if dark(theme[cBack]) {
		on = 1
	}
	for _, h := range themedWindows() {
		if h == 0 {
			continue
		}
		if dwmAttribute.Find() == nil {
			dwmAttribute.Call(h, 20, uintptr(unsafe.Pointer(&on)), 4)
			caption := uint32(col(cBack)) // Titelleiste in der Hintergrundfarbe (ab Windows 11)
			dwmAttribute.Call(h, 35, uintptr(unsafe.Pointer(&caption)), 4)
		}
		invalidate.Call(h, 0, 0)
	}
	if search != 0 {
		invalidate.Call(search, 0, 1)
	}
	if barcodeEdit != 0 {
		invalidate.Call(barcodeEdit, 0, 1)
	}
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
	syncPrefs()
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

// Titelleiste mit Schließen- und Maximieren-Knopf, ziehbarer Rahmen, Bildlaufleiste.
const toolStyle = 0x00C80000 | 0x00040000 | 0x00010000 | 0x00200000

func windowRect(w, h int) rect {
	r := rc(0, 0, w, h)
	adjustRect.Call(uintptr(unsafe.Pointer(&r)), toolStyle, 0)
	return r
}

type monitorInfo struct {
	Size          uint32
	Monitor, Work rect
	Flags         uint32
}

var (
	monitorFromWindow = user32.NewProc("MonitorFromWindow")
	getMonitorInfo    = user32.NewProc("GetMonitorInfoW")
)

// onScreen: Lage für ein neues Fenster über dem Hauptfenster, auf dessen Bildschirm.
func onScreen(w, h int) (x, y, width, height int) {
	var main rect
	getWindowRect.Call(window, uintptr(unsafe.Pointer(&main)))
	screen, _, _ := monitorFromWindow.Call(window, 2) // der nächstgelegene
	info := monitorInfo{}
	info.Size = uint32(unsafe.Sizeof(info))
	if ok, _, _ := getMonitorInfo.Call(screen, uintptr(unsafe.Pointer(&info))); ok == 0 {
		info.Work = main
	}
	a := info.Work
	return placeWindow(w, h, int(main.L), int(main.T), int(main.R), int(main.B), int(a.L), int(a.T), int(a.R), int(a.B))
}

func openTool(handle *uintptr, class, title string, w, h int) {
	if *handle != 0 {
		showWindow.Call(*handle, 9)
		setForeground.Call(*handle)
		return
	}
	r := windowRect(w, h)
	x, y, width, height := onScreen(int(r.R-r.L), int(r.B-r.T))
	*handle, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u(class))), uintptr(unsafe.Pointer(u(title))),
		toolStyle|0x10000000|0x02000000, uintptr(x), uintptr(y), uintptr(width), uintptr(height), window, 0, appInstance, 0)
	applyTheme()
}

// ---- Slicer wählen (Teil der Einstellungen)

func openSlicerWindow() { openSettings(pageSlicers) }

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
		prefsPage = pageSlicerColors
		syncPrefs()
		alert("Für " + s.Name + " konnte ich keine Logofarbe ermitteln.\n\nMein Vorschlag ist " + name + ". Du kannst ihn hier unter Farben → Slicer ändern.")
	}
}

func searchSlicer() {
	buf := make([]uint16, 32768)
	pattern := utf16.Encode([]rune("Programme (*.exe)\x00*.exe\x00\x00"))
	o := openName{Owner: prefsWindow, Filter: &pattern[0], File: &buf[0], MaxFile: uint32(len(buf)),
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
	syncPrefs()
	for i, s := range list {
		if samePath(s.Path, path) && !s.Selected {
			toggleSlicer(i) // hinzugefügt und gleich ausgewählt
			return
		}
	}
}
