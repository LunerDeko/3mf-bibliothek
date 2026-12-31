package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	registerClass  = user32.NewProc("RegisterClassExW")
	loadIcon       = user32.NewProc("LoadIconW")
	createWindow   = user32.NewProc("CreateWindowExW")
	defWindowProc  = user32.NewProc("DefWindowProcW")
	getMessage     = user32.NewProc("GetMessageW")
	translateMsg   = user32.NewProc("TranslateMessage")
	dispatchMsg    = user32.NewProc("DispatchMessageW")
	postMessage    = user32.NewProc("PostMessageW")
	sendMessage    = user32.NewProc("SendMessageW")
	postQuit       = user32.NewProc("PostQuitMessage")
	beginPaint     = user32.NewProc("BeginPaint")
	endPaint       = user32.NewProc("EndPaint")
	invalidate     = user32.NewProc("InvalidateRect")
	getClientRect  = user32.NewProc("GetClientRect")
	setScrollInfo  = user32.NewProc("SetScrollInfo")
	getScrollInfo  = user32.NewProc("GetScrollInfo")
	fillRect       = user32.NewProc("FillRect")
	drawText       = user32.NewProc("DrawTextW")
	loadCursor     = user32.NewProc("LoadCursorW")
	setCursor      = user32.NewProc("SetCursor")
	getWindowText  = user32.NewProc("GetWindowTextW")
	setWindowText  = user32.NewProc("SetWindowTextW")
	messageBox     = user32.NewProc("MessageBoxW")
	setDPIAware    = user32.NewProc("SetProcessDPIAware")
	getDC          = user32.NewProc("GetDC")
	releaseDC      = user32.NewProc("ReleaseDC")
	setFocus       = user32.NewProc("SetFocus")
	trackMouse     = user32.NewProc("TrackMouseEvent")
	setCapture     = user32.NewProc("SetCapture")
	releaseCapture = user32.NewProc("ReleaseCapture")
	createMenu     = user32.NewProc("CreatePopupMenu")
	appendMenu     = user32.NewProc("AppendMenuW")
	trackMenu      = user32.NewProc("TrackPopupMenu")
	destroyMenu    = user32.NewProc("DestroyMenu")
	getCursorPos   = user32.NewProc("GetCursorPos")
	screenToClient = user32.NewProc("ScreenToClient")
	moveWindow     = user32.NewProc("MoveWindow")
	setWindowPos   = user32.NewProc("SetWindowPos")
	destroyWindow  = user32.NewProc("DestroyWindow")
	showWindow     = user32.NewProc("ShowWindow")
	setForeground  = user32.NewProc("SetForegroundWindow")
	adjustRect     = user32.NewProc("AdjustWindowRect")
	createBrush    = gdi32.NewProc("CreateSolidBrush")
	createFont     = gdi32.NewProc("CreateFontW")
	selectObject   = gdi32.NewProc("SelectObject")
	deleteObject   = gdi32.NewProc("DeleteObject")
	createDC       = gdi32.NewProc("CreateCompatibleDC")
	createBitmap   = gdi32.NewProc("CreateCompatibleBitmap")
	deleteDC       = gdi32.NewProc("DeleteDC")
	bitBlt         = gdi32.NewProc("BitBlt")
	setBkMode      = gdi32.NewProc("SetBkMode")
	setBkColor     = gdi32.NewProc("SetBkColor")
	setTextColor   = gdi32.NewProc("SetTextColor")
	setDIBits      = gdi32.NewProc("SetDIBitsToDevice")
	getDeviceCaps  = gdi32.NewProc("GetDeviceCaps")
	shellExecute   = shell32.NewProc("ShellExecuteW")
	fileOperation  = shell32.NewProc("SHFileOperationW")
	updateWindow   = user32.NewProc("UpdateWindow")
	getDriveType   = kernel32.NewProc("GetDriveTypeW")
	browseFolder   = shell32.NewProc("SHBrowseForFolderW")
	pathFromIDList = shell32.NewProc("SHGetPathFromIDListW")
	openFileName   = comdlg32.NewProc("GetOpenFileNameW")
	coInitialize   = ole32.NewProc("CoInitializeEx")
	coTaskMemFree  = ole32.NewProc("CoTaskMemFree")
	moduleHandle   = kernel32.NewProc("GetModuleHandleW")
	dwmAttribute   = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	windowTheme    = syscall.NewLazyDLL("uxtheme.dll").NewProc("SetWindowTheme")
)

type rect struct{ L, T, R, B int32 }
type point struct{ X, Y int32 }
type msgT struct {
	Hwnd    uintptr
	Message uint32
	W, L    uintptr
	Time    uint32
	X, Y    int32
	Private uint32
}
type wndClass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Class                        *uint16
	IconSm                             uintptr
}
type paintStruct struct {
	DC       uintptr
	Erase    int32
	Paint    rect
	Restore  int32
	Update   int32
	Reserved [32]byte
}
type scrollInfo struct {
	Size, Mask uint32
	Min, Max   int32
	Page       uint32
	Pos, Track int32
}
type browseInfo struct {
	Owner, Root    uintptr
	Display, Title *uint16
	Flags          uint32
	Fn, Param      uintptr
	Image          int32
}
type bitmapHeader struct {
	Size            uint32
	Width, Height   int32
	Planes, Bits    uint16
	Compression     uint32
	ImageSize       uint32
	XPPM, YPPM      int32
	Used, Important uint32
}
type fileOp struct {
	Owner    uintptr
	Func     uint32
	From, To *uint16
	Flags    uint16
	Aborted  int32
	Mappings uintptr
	Title    *uint16
}

const (
	wmDestroy, wmSize, wmPaint, wmClose, wmEraseBkgnd, wmSetFont = 0x2, 0x5, 0xF, 0x10, 0x14, 0x30
	wmKeyDown, wmCommand, wmVScroll, wmCtlColorEdit              = 0x100, 0x111, 0x115, 0x133
	wmMouseMove, wmLButtonDown, wmLButtonUp, wmLButtonDblClk     = 0x200, 0x201, 0x202, 0x203
	wmRButtonUp, wmMouseWheel, wmCaptureChanged                  = 0x205, 0x20A, 0x215
	wmScanned, wmThumb, wmRenameDone, wmRun                      = 0x8001, 0x8002, 0x8003, 0x8004
)

type thumb struct{ pixels []byte } // pixels == nil: keine Vorschau

type job struct {
	file File
	bg   uint32
	tint uint32 // Farbe für STL
	key  string
}

var (
	window, search, renameEdit uintptr
	appInstance, appCursor     uintptr
	config                     Config
	all, shown                 []File
	dirs                       []string // alle Unterordner, auch leere
	scanning                   bool
	scroll, sideScroll         int
	selected                   string // Ordner in der Seitenleiste
	expanded                   = map[string]bool{}
	selPath                    string // ausgewählte Datei
	armed                      string // Datei, deren Löschen bestätigt werden muss
	skipRelease                bool
	renaming                   File
	renamingFolder             string

	apiView     = n3dID // aktiver API-Bereich
	renamingAPI string
	mouse       = point{-1, -1}

	dragFile      *File
	dragging      bool
	dragFrom, pos point

	dpi                      = 96
	font, fontBold, iconFont uintptr
	imageSize                int

	mu                               sync.Mutex
	thumbs                           = map[string]*thumb{} // nil-Eintrag: wird gerade geladen
	queue                            = make(chan job, 64)
	scanResult                       []File
	scanTwins, twins                 map[string]File // STEP-Pfad → Datei mit Vorschau
	scanDirs                         []string
	scanGeneration, resultGeneration int
)

func px(v int) int { return v * dpi / 96 }
func u(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	return p
}
func repaint() {
	rowCache = 0
	updatePanel()
	invalidate.Call(window, 0, 0)
}

// clientSize: die Fläche unter der Kopfleiste; dort beginnt auch die Zählung von y.
func clientSize() (int, int) {
	var r rect
	getClientRect.Call(window, uintptr(unsafe.Pointer(&r)))
	return int(r.R), max(0, int(r.B)-topBar())
}
func rc(l, t, r, b int) rect { return rect{int32(l), int32(t), int32(r), int32(b)} }
func inside(x, y int, r rect) bool {
	return x >= int(r.L) && x < int(r.R) && y >= int(r.T) && y < int(r.B)
}
func editText(h uintptr) string {
	buf := make([]uint16, 256)
	getWindowText.Call(h, uintptr(unsafe.Pointer(&buf[0])), 256)
	return syscall.UTF16ToString(buf)
}

// ask zeigt ein Meldungsfenster ohne Symbol und damit ohne Signalton.
func ask(title, text string, flags uintptr) int {
	r, _, _ := messageBox.Call(window, uintptr(unsafe.Pointer(u(text))), uintptr(unsafe.Pointer(u(title))), flags)
	return int(r)
}
func alert(text string) {
	if window == 0 { // vor dem Start gibt es noch kein eigenes Fenster
		ask(appName, text, 0)
		return
	}
	notice(appName, text)
}

func store() {
	if err := saveConfig(config); err != nil {
		alert("Einstellungen konnten nicht gespeichert werden: " + err.Error())
	}
}

// ---- Anordnung

// Die Knöpfe unter den Reitern sind so hoch wie diese.
func toolTop() int    { return px(14) }
func toolBottom() int { return px(54) }

func headerHeight() int {
	if shop {
		return px(140)
	}
	return px(92)
}
func items() int {
	if shop {
		return len(shopShown)
	}
	return len(shown)
}
func sideWidth() int { return px(300) }
func cardWidth() int { return imageSize + px(16) }

// slicerRows: Anzahl der Slicer-Knöpfe je Kachel.
func slicerRows() int {
	single, grouped := cardSlicers(config)
	n := len(single)
	if grouped != nil {
		n++
	}
	return max(1, n)
}
func cardHeight() int {
	if shop {
		return imageSize + px(92) + profileRows()*px(36)
	}
	if checking() { // beim Ankreuzen ohne Slicer-Knöpfe
		return imageSize + px(78)
	}
	return imageSize + px(80) + slicerRows()*px(36)
}
func columns() (int, int) {
	w, _ := clientSize()
	n := max(1, (w-panelReserve()-sideWidth()-px(16))/(cardWidth()+px(16)))
	return n, sideWidth() + px(16)
}

// columnGap verteilt den übrigen Platz zwischen den Kacheln. Das Raster beginnt
// bündig unter dem Reiter "Modelle" und endet mit demselben Rand rechts.
func columnGap(n int) int {
	w, _ := clientSize()
	if n < 2 {
		return px(16)
	}
	return max(px(16), (w-panelReserve()-sideWidth()-px(32)-n*cardWidth())/(n-1))
}

// gridLeft, gridRight: Ränder der Kachelspalten, daran richtet sich die Kopfzeile aus.
func gridLeft() int {
	_, left := columns()
	return left
}
func gridRight() int {
	n, left := columns()
	return left + n*cardWidth() + (n-1)*columnGap(n)
}
func cardPos(i int) (int, int) { return slotPos(cardSlot(i)) }

func slotPos(i int) (int, int) {
	n, left := columns()
	return left + (i%n)*(cardWidth()+columnGap(n)), headerHeight() + px(16) + (i/n)*(cardHeight()+px(16)) - scroll
}
func nameRect(x, y int) rect {
	ty := y + px(8) + imageSize + px(6)
	return rc(x+px(8), ty, x+px(8)+imageSize, ty+px(40))
}

func onFileButton(x, y, cx, cy int) bool {
	for row := 0; row < 2; row++ {
		for side := 0; side < 2; side++ {
			if inside(x, y, half(cx, cy, row, side)) {
				return true
			}
		}
	}
	return false
}

// cardActive: Maus über der Kachel (dann erscheinen die Dateiknöpfe).
func cardActive(f File, x, y int) bool {
	return !hoverOff && inside(int(mouse.X), int(mouse.Y), rc(x, y, x+cardWidth(), y+cardHeight()))
}

// half liefert eine Hälfte der Aktionszeile 0 (Verschieben/Dateipfad) oder 1 (Umbenennen/Löschen).
func half(x, y, row, side int) rect {
	top := y + px(8) + imageSize - px(68) + row*px(34) // unten auf der Vorschau
	wd := (imageSize - px(6)) / 2
	left := x + px(8) + side*(wd+px(6))
	return rc(left, top, left+wd, top+px(28))
}
func slicerRect(x, y, i int) rect {
	top := y + px(8) + imageSize + px(68) + i*px(36)
	return rc(x+px(8), top, x+px(8)+imageSize, top+px(32))
}

var sideLabels = []string{"Ordner wählen"}

func buttonRect(i int) rect {
	y := px(16 + i*48)
	return rc(px(10), y, sideWidth()-px(10), y+px(40))
}

// Kopfzeile: erst Sortieren und Filter, dahinter die Suche bis zur letzten Kachel.
func sortButton() rect {
	l := gridLeft()
	return rc(l, toolTop(), l+px(140), toolBottom())
}

// filtersEnd: rechter Rand der sichtbaren Knöpfe vor der Suche.
func filtersEnd() int {
	switch {
	case shop && apiView != n3dID:
		return gridLeft() - px(16) // ohne Knöpfe beginnt "Suche" an der ersten Kachel
	case shop:
		return int(profileFilterRect(len(profileNames) - 1).R)
	}
	return int(selectButton().R) // davor die Filter und "3MF Datei erstellen"
}

// searchBox: das Feld endet bündig mit der rechten Kachelspalte.
func searchBox() rect {
	if filamentView {
		return spoolSearchBox()
	}
	l := filtersEnd() + px(76)
	right := gridRight()
	if !shop { // Platz für "Aktualisieren"
		right -= px(150)
	}
	return rc(l, toolTop(), max(l+px(144), right), toolBottom())
}
func placeSearch() {
	r := searchBox()
	moveWindow.Call(search, uintptr(int(r.L)+px(12)), uintptr(int(r.T)+px(8)+topBar()), uintptr(int(r.R-r.L)-px(24)), uintptr(px(24)), 1)
}

// ---- Seitenleiste: Zeile 0 ist "Alle Dateien", danach der Ordnerbaum.

// Unter den Einstellungen: Trennstrich, API-Knöpfe, Trennstrich, Ordner.
func apiRect(i int) rect {
	y := px(80 + i*48)
	return rc(px(10), y, sideWidth()-px(10), y+px(40))
}
func apiEditButton(i int) rect {
	r := apiRect(i)
	return rc(int(r.R)-px(36), int(r.T)+px(6), int(r.R)-px(6), int(r.B)-px(6))
}

// folderTop: ohne API-Einträge entfällt der zweite Trennstrich.
func folderTop() int {
	if len(config.APIs) == 0 {
		return px(80)
	}
	return int(apiRect(len(config.APIs)-1).B) + px(24)
}

func sideRows() []Row {
	rows := []Row{{Name: "Alle Dateien"}}
	if config.Folder == "" {
		return nil
	}
	if dragging { // beim Verschieben alle Ordner zeigen, auch leere
		rows[0].Name = "Hauptordner"
		return append(rows, buildTree(dirs, nil)...)
	}
	return append(rows, buildTree(dirsWithFiles(all), expanded)...)
}
func folderRow(i int) rect {
	y := folderTop() + i*px(36) - sideScroll
	return rc(px(10), y, sideWidth()-px(10), y+px(32))
}
func indent(row Row) int { return px(16) * min(row.Depth, 7) }
func arrowRect(i int, row Row) rect {
	r := folderRow(i) // Pfeil ganz rechts
	return rc(int(r.R)-px(26), int(r.T), int(r.R)-px(2), int(r.B))
}

// rowButton: 0 = umbenennen (ganz rechts), 1 = Ordnerpfad öffnen, 2 = aus-/einblenden.
func rowButton(i, n int) rect {
	r := folderRow(i)
	right := int(r.R) - px(28) - n*px(32) // rechts daneben sitzt der Pfeil
	return rc(right-px(28), int(r.T)+px(2), right, int(r.B)-px(2))
}
func clampSide() {
	sideScroll = max(0, min(sideScroll, len(sideRows())*px(36)-(sideBottom()-folderTop())))
}

func updateScroll() {
	rowCache = 0
	updatePanel()
	defer navTrack()
	if filamentView {
		updateSpoolScroll()
		return
	}
	n, _ := columns()
	_, h := clientSize()
	content := px(16) + (items()+panelSlots()+n-1)/n*(cardHeight()+px(16))
	page := max(1, h-headerHeight())
	scroll = max(0, min(scroll, content-page))
	si := scrollInfo{Mask: 0x1 | 0x2 | 0x4 | 0x8, Max: int32(max(0, content-1)), Page: uint32(page), Pos: int32(scroll)}
	si.Size = uint32(unsafe.Sizeof(si))
	setScrollInfo.Call(window, 1, uintptr(unsafe.Pointer(&si)), 1)
}

var hiddenCount, hiddenHits int // Dateien in ausgeblendeten Ordnern

func showAllButton() rect {
	r := gridRight()
	return rc(r-px(160), px(58), r, px(88))
}

func filter() {
	if filamentView { // die Suche gehört gerade zum Filament
		filterModels(librarySearch)
		refreshSpools()
		return
	}
	filterModels(editText(search))
}

func filterModels(search string) {
	placeSearch() // die Kopfzeile ändert sich mit Ansicht und Filtern
	term := strings.ToLower(search)
	shown = shown[:0]
	hiddenCount, hiddenHits = 0, 0
	gcodeOf = pairGcode(all)
	joined := map[string]bool{} // geslicte Dateien ohne eigene Kachel
	for _, list := range gcodeOf {
		for _, g := range list {
			joined[g.Path] = true
		}
	}
	for _, f := range all {
		both := combined(f.Path)
		if joined[f.Path] || !inFolder(f.Sub, selected) ||
			!(typeMatches(f.Name, config.TypeFilter) || both && config.TypeFilter == typeGcode) {
			continue
		}
		found := slices.ContainsFunc(group(f), func(g File) bool {
			return strings.Contains(strings.ToLower(filepath.Join(g.Sub, g.Name)), term)
		})
		switch {
		case !visibleIn(f.Sub, selected, config.Hidden):
			hiddenCount++
			if found && term != "" {
				hiddenHits++
			}
		case found:
			shown = append(shown, f)
		}
	}
	sortFiles(shown, config.SortDesc)
	filterShop(term)
	updateScroll()
	repaint()
}

// refreshView aktualisiert die Ansicht nach Änderungen an Dateien oder Ordnern.
func refreshView() {
	if selected != "" && !slices.Contains(dirsWithFiles(all), selected) {
		selected = ""
	}
	clampSide()
	filter()
}

func rescan() {
	mu.Lock()
	scanGeneration++
	generation, folder, kinds := scanGeneration, config.Folder, config
	mu.Unlock()
	scanning = true
	repaint()
	go func() {
		result, folders := scan(folder), allDirs(folder)
		found := stepTwins(result) // vor dem Ausblenden: auch versteckte Arten liefern Bilder
		result = slices.DeleteFunc(result, func(f File) bool { return !typeShown(kinds, fileType(f.Name)) })
		mu.Lock()
		if generation == scanGeneration {
			scanResult, scanDirs, resultGeneration = result, folders, generation
			scanTwins = found
		}
		mu.Unlock()
		postMessage.Call(window, wmScanned, 0, 0)
	}()
}

// refreshAll: Knopf "Aktualisieren" und F5.
func refreshAll() {
	refreshSlicers()
	rescan()
}

// ---- Vorschaubilder

func loader() {
	for j := range queue {
		t := &thumb{}
		func() {
			defer func() { _ = recover() }() // defekte Datei darf das Programm nicht beenden
			if img := preview(j.file.Path); img != nil {
				t.pixels = render(img, imageSize, j.bg)
			}
		}()
		mu.Lock()
		thumbs[j.key] = t
		mu.Unlock()
		postMessage.Call(window, wmThumb, 0, 0)
	}
}

func getThumb(f File) *thumb {
	mu.Lock()
	defer mu.Unlock()
	if isSTEP(f.Name) { // STEP hat kein eigenes Bild
		twin, ok := twins[f.Path]
		if !ok {
			return &thumb{}
		}
		f = twin
	}
	k := thumbKey(f)
	t, known := thumbs[k]
	if !known {
		target := queue
		if isSTL(f.Name) {
			target = stlQueue
		}
		select {
		case target <- job{file: f, bg: theme[cPreview], tint: theme[cSTL], key: k}:
			thumbs[k] = nil
		default: // Warteschlange voll: beim nächsten Zeichnen erneut
		}
	}
	return t
}

// ---- Zeichnen

func box(dc uintptr, r rect, color uintptr) {
	brush, _, _ := createBrush.Call(color)
	fillRect.Call(dc, uintptr(unsafe.Pointer(&r)), brush)
	deleteObject.Call(brush)
}

func frame(dc uintptr, r rect, width int32, color uintptr) {
	box(dc, rect{r.L, r.T, r.R, r.T + width}, color)
	box(dc, rect{r.L, r.B - width, r.R, r.B}, color)
	box(dc, rect{r.L, r.T, r.L + width, r.B}, color)
	box(dc, rect{r.R - width, r.T, r.R, r.B}, color)
}

func text(dc uintptr, s string, r rect, f, color, flags uintptr) {
	selectObject.Call(dc, f)
	setTextColor.Call(dc, color)
	drawText.Call(dc, uintptr(unsafe.Pointer(u(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), flags|0x800) // ohne &-Kürzel
}

const (
	centered = 0x1 | 0x4 | 0x20 // zentriert, eine Zeile
	leftLine = 0x4 | 0x20 | 0x8000
)

func button(dc uintptr, r rect, label string) {
	hoverFill(dc, r, theme[cAccent])
	text(dc, label, r, fontBold, on(theme[cAccent]), centered)
}
func greyButton(dc uintptr, r rect, label string, f uintptr) {
	hoverFill(dc, r, mix(theme[cCard], theme[cText], 9))
	roundFrame(dc, r, int32(max(1, px(1))), ref(mix(theme[cCard], theme[cText], 22)), smallRadius())
	text(dc, label, r, f, on(theme[cCard]), centered)
}

func drawImage(dc uintptr, x, y int, pixels []byte) {
	head := bitmapHeader{Size: 40, Width: int32(imageSize), Height: int32(-imageSize), Planes: 1, Bits: 32}
	setDIBits.Call(dc, uintptr(x), uintptr(y), uintptr(imageSize), uintptr(imageSize), 0, 0, 0, uintptr(imageSize),
		uintptr(unsafe.Pointer(&pixels[0])), uintptr(unsafe.Pointer(&head)), 0)
}

// fileButtons: die Dateiaktionen auf einem Streifen unten über der Vorschau.
func fileButtons(dc uintptr, f File, x, y int) {
	top := half(x, y, 0, 0)
	roundBox(dc, rc(x+px(8), int(top.T)-px(6), x+px(8)+imageSize, y+px(8)+imageSize), col(cCard), smallRadius())
	greyButton(dc, half(x, y, 0, 0), "Verschieben", fontBold)
	greyButton(dc, half(x, y, 0, 1), "Dateipfad", fontBold)
	white := on(theme[cDelete])
	if armed == f.Path {
		hoverFill(dc, half(x, y, 1, 0), theme[cDelete])
		label := "Bestätigen"
		if combined(f.Path) {
			label = "Alle löschen"
		}
		text(dc, label, half(x, y, 1, 0), fontBold, white, centered)
		greyButton(dc, half(x, y, 1, 1), "Abbrechen", fontBold)
	} else {
		greyButton(dc, half(x, y, 1, 0), "Umbenennen", fontBold)
		hoverFill(dc, half(x, y, 1, 1), theme[cDelete])
		text(dc, "Löschen", half(x, y, 1, 1), fontBold, white, centered)
	}
}

func drawCard(dc uintptr, f File, x, y int) {
	card := rc(x, y, x+cardWidth(), y+cardHeight())
	roundBox(dc, card, col(cCard), cardRadius())
	zone(card) // beim Betreten neu zeichnen
	active := cardActive(f, x, y)
	if f.Path == selPath && !checking() { // beim Ankreuzen zählen nur die Haken
		roundFrame(dc, card, int32(px(3)), col(cSelect), cardRadius())
	}
	ix, iy := x+px(8), y+px(8)
	area := rc(ix, iy, ix+imageSize, iy+imageSize)
	roundBox(dc, area, col(cPreview), smallRadius())
	switch t := getThumb(f); {
	case t == nil:
		text(dc, "Lädt …", area, font, on(theme[cPreview]), centered)
	case t.pixels == nil:
		text(dc, "Keine Vorschau", area, font, on(theme[cPreview]), centered)
	default:
		drawImage(dc, ix, iy, t.pixels)
		cutCorners(dc, area, col(cCard), smallRadius())
	}
	drawBadge(dc, f.Name, ix, iy, combined(f.Path))
	drawPick(dc, f, x, y)
	drawMark(dc, f, x, y)
	name := nameRect(x, y)
	if renameEdit != 0 && renamingFolder == "" && f.Path == renaming.Path {
		// Die Endung steht fest neben dem Eingabefeld.
		text(dc, fullExt(f.Name), rect{name.R - int32(extWidth(f.Name)), name.T, name.R, name.T + int32(px(26))}, fontBold, muted(), leftLine)
	} else {
		text(dc, f.Name, name, fontBold, on(theme[cCard]), 0x1|0x10|0x2000|0x8000)
	}
	if f.Sub != "" {
		sub := rect{name.L, name.B, name.R, name.B + int32(px(16))}
		scrollText(dc, "pfad|"+f.Path, f.Sub, sub, font, muted(), active)
	}
	// Beim Ankreuzen gehört die Vorschau ganz der Auswahl.
	if (active || armed == f.Path) && !selecting && !(picking && isSTL(f.Name)) {
		fileButtons(dc, f, x, y)
	}
	if !checking() {
		single, grouped := cardSlicers(config)
		for i, s := range single {
			r := slicerRect(x, y, i)
			fill := mix(theme[cCard], s.color(), 24)
			hoverFill(dc, r, fill)
			roundFrame(dc, r, int32(max(1, px(1))), ref(mix(theme[cCard], s.color(), 85)), smallRadius())
			text(dc, "In "+s.Name+" öffnen", r, fontBold, on(fill), centered|0x8000)
		}
		if grouped != nil {
			greyButton(dc, slicerRect(x, y, len(single)), "Slicer wählen  ▾", fontBold)
		}
		if len(single) == 0 {
			button(dc, slicerRect(x, y, 0), "Slicer wählen")
		}
	}
	if active { // Rahmen um die ganze Kachel: zeigt, wozu die Knöpfe gehören
		roundFrame(dc, card, int32(px(3)), col(cHover), cardRadius())
	}
}

func draw(dc uintptr) {
	// Alles unter der Kopfleiste rechnet ab deren Unterkante.
	setViewport.Call(dc, 0, uintptr(topBar()), 0)
	defer setViewport.Call(dc, 0, 0, 0)
	w, h := clientSize()
	side := sideWidth()
	setBkMode.Call(dc, 1)
	box(dc, rc(0, 0, w, h), col(cBack))
	mainHover.begin()
	defer drawTopBar(dc)
	if filamentView {
		drawStock(dc)
		return
	}
	// Unter Kopf- und Seitenleiste liegende Kacheln reagieren nicht.
	hoverOff = dragging || int(mouse.X) < side || int(mouse.Y) < headerHeight()
	if shop {
		drawShop(dc)
	} else {
		marqueeSeen = false
		defer marqueeDone()
		for i, f := range shown {
			if x, y := cardPos(i); y+cardHeight() >= headerHeight() && y <= h {
				drawCard(dc, f, x, y)
			}
		}
		drawInlinePanel(dc)
	}
	if filled := filledFolders(all, config.TypeFilter); !shop && !scanning && len(shown) == 0 && filled != nil && !filled[selected] {
		text(dc, "Hier sind keine "+typeNames[config.TypeFilter]+"-Dateien.", rc(side, headerHeight(), w, headerHeight()+px(120)), font, muted(), centered)
	}
	// Kopfleiste und Seitenleiste zuletzt, damit sie die Kacheln verdecken.
	box(dc, rc(side, 0, w, headerHeight()), col(cBack))
	box(dc, rc(0, 0, side, h), col(cSide))
	hoverOff = dragging || int(mouse.Y) < folderTop()
	filled := filledFolders(all, config.TypeFilter)
	rows := sideRows()
	groups := folderGroups(rows)
	groupOf := func(i int) int {
		return slices.IndexFunc(groups, func(g [2]int) bool { return i >= g[0] && i <= g[1] })
	}
	groupFill := mix(theme[cSide], theme[cText], 4)
	groupLine := ref(mix(theme[cSide], theme[cText], 16))
	groupRect := func(g [2]int) rect {
		top, bottom := folderRow(g[0]), folderRow(g[1])
		return rect{top.L, top.T - int32(px(2)), top.R, bottom.B + int32(px(2))}
	}
	for _, g := range groups {
		roundBox(dc, groupRect(g), ref(groupFill), smallRadius())
	}
	for i, row := range rows {
		r := folderRow(i)
		if int(r.B) < folderTop() || int(r.T) > h {
			continue
		}
		_, isHidden := hiddenBy(row.Rel, config.Hidden)
		base, group := theme[cSide], groupOf(i)
		if group >= 0 {
			base = groupFill
			if i > groups[group][0] { // Trennlinie über jedem Unterordner
				box(dc, rc(int(r.L)+px(10), int(r.T)-px(2), int(r.R)-px(10), int(r.T)-px(2)+max(1, px(1))), groupLine)
			}
		}
		rowColor := base // erst Hover und Auswahl heben die Zeile ab
		textColor := on(theme[cSide])
		if isHidden {
			rowColor = theme[cHidden]
			light := uint32(0x111111)
			if dark(rowColor) {
				light = 0xFFFFFF
			}
			textColor = ref(mix(light, rowColor, 45))
		}
		// Ohne passende Dateien: blass, ohne Hover und nicht anwählbar.
		empty := filled != nil && !filled[row.Rel] && !isHidden && !dragging
		if empty {
			rowColor = base
			textColor = ref(mix(theme[cText], theme[cSide], 65))
		}
		background, marked := rowColor, false
		if dragging && inside(int(pos.X), int(pos.Y), r) && int(pos.Y) >= folderTop() {
			background = mix(theme[cSide], theme[cAccent], 60)
		} else if row.Rel == selected && !shop && !dragging {
			marked = true
			if !isHidden { // ausgeblendete behalten ihre Farbe
				background = mix(theme[cSide], theme[cAccent], 24)
			}
		}
		if empty {
			roundBox(dc, r, ref(background), smallRadius())
		} else {
			hoverFill(dc, r, background)
		}
		zone(r) // beim Betreten die Ordnersymbole zeigen
		if marked {
			roundFrame(dc, r, int32(max(1, px(1))), ref(mix(theme[cSide], theme[cAccent], 60)), smallRadius())
		}
		nameColor, nameFont := textColor, font
		if group >= 0 && i == groups[group][0] && !isHidden && !empty { // Name des offenen Ordners
			nameColor, nameFont = col(cAccent), fontBold
		}
		if row.HasKids {
			glyph := "\uE76C"
			if row.Open {
				glyph = "\uE70D"
			}
			a := arrowRect(i, row)
			if hovered(a) {
				roundBox(dc, a, ref(mix(theme[cSide], theme[cAccent], 60)), px(6))
			}
			text(dc, glyph, a, iconFont, textColor, centered)
		}
		// Symbole erst beim Draufzeigen; bei ausgeblendeten Ordnern bleiben sie sichtbar.
		icons := isHidden || !hoverOff && inside(int(mouse.X), int(mouse.Y), r)
		left := int(r.L) + px(14) + indent(row)
		right := int(r.R) - px(30)
		if icons && i == 0 {
			right = int(r.R) - px(62)
		} else if icons {
			right = int(r.R) - px(126)
		}
		text(dc, row.Name, rc(left, int(r.T), right, int(r.B)), nameFont, nameColor, leftLine)
		if !dragging && icons {
			if i == 0 {
				iconButton(dc, rowButton(i, 0), "\uE838") // Ordner öffnen
			} else {
				iconButton(dc, rowButton(i, 0), "\uE70F") // Stift
				iconButton(dc, rowButton(i, 1), "\uE838")
				eye := "\uE890" // sichtbar
				if isHidden {
					eye = "\uED1A" // durchgestrichen
				}
				iconButton(dc, rowButton(i, 2), eye)
			}
		}
	}
	for _, g := range groups {
		roundFrame(dc, groupRect(g), int32(max(1, px(1))), groupLine, smallRadius())
	}
	hoverOff = dragging
	box(dc, rc(0, 0, side, folderTop()), col(cSide))
	line := func(y int) {
		box(dc, rc(px(14), y, side-px(14), y+max(1, px(1))), ref(mix(theme[cSide], theme[cText], 30)))
	}
	sideButton := func(r rect, label string, active bool) {
		fill, border := mix(theme[cSide], theme[cText], 5), mix(theme[cSide], theme[cText], 18)
		if active {
			fill, border = theme[cAccent], theme[cAccent]
		}
		hoverFill(dc, r, fill)
		roundFrame(dc, r, int32(max(1, px(1))), ref(border), smallRadius())
		text(dc, label, rect{r.L + int32(px(16)), r.T, r.R - int32(px(40)), r.B}, fontBold, on(fill), leftLine)
	}
	for i, label := range sideLabels {
		sideButton(buttonRect(i), label, false)
	}
	line(px(68))
	for i, a := range config.APIs {
		if renameEdit != 0 && renamingAPI == a.ID {
			continue
		}
		sideButton(apiRect(i), a.Name, shop && apiView == a.ID)
		iconButton(dc, apiEditButton(i), "\uE70F")
	}
	if len(config.APIs) > 0 {
		line(int(apiRect(len(config.APIs)-1).B) + px(11))
	}
	field := searchBox()
	text(dc, "Suche", rc(int(field.L)-px(60), toolTop(), int(field.L)-px(6), toolBottom()), font, on(theme[cBack]), leftLine)
	roundBox(dc, field, col(cCard), smallRadius())
	roundFrame(dc, field, int32(max(1, px(1))), ref(mix(theme[cCard], theme[cText], 18)), smallRadius())
	order := "Name: A–Z"
	if config.SortDesc {
		order = "Name: Z–A"
	}
	if shop {
		order = shopSortNames[config.ShopSort] + "  ▾"
	}
	if !shop || apiView == n3dID {
		greyButton(dc, sortButton(), order, fontBold)
	}
	drawTypeButtons(dc)
	if !shop {
		greyButton(dc, refreshButton(), "Aktualisieren", fontBold)
	}
	status := fmt.Sprintf("%d von %d Dateien   •   %s", len(shown), len(all), config.Folder)
	if config.Folder == "" {
		status = "Bitte links über „Ordner wählen“ deinen Ordner mit 3MF-, STL- oder STEP-Dateien auswählen."
	} else if scanning {
		status = "Ordner wird durchsucht …"
	}
	right := w - panelReserve() - px(12)
	if shop {
		status = drawShopHeader(dc)
	} else if len(config.Hidden) > 0 && config.Folder != "" && !scanning {
		status = fmt.Sprintf("%d von %d Dateien   •   %d ausgeblendet", len(shown), len(all), hiddenCount)
		if hiddenHits > 0 {
			status += fmt.Sprintf("   •   %d Treffer in ausgeblendeten Ordnern", hiddenHits)
		}
		status += "   •   " + config.Folder
		greyButton(dc, showAllButton(), "Alle einblenden", fontBold)
		right = int(showAllButton().L) - px(8)
	}
	text(dc, status, rc(gridLeft(), px(60), right, px(88)), font, muted(), leftLine)
	drawPlateBar(dc)
	drawSelectBar(dc)
	drawSidePanel(dc) // über den Leisten, sie reichen sonst hinein
	drawLeftPanel(dc) // über dem Ordnerbaum
	if dragging && dragFile != nil {
		r := rc(int(pos.X)+px(14), int(pos.Y)+px(10), int(pos.X)+px(274), int(pos.Y)+px(42))
		roundBox(dc, r, col(cAccent), smallRadius())
		text(dc, "Verschieben: "+dragFile.Name, rect{r.L + int32(px(8)), r.T, r.R - int32(px(8)), r.B}, fontBold, on(theme[cAccent]), leftLine)
	}
}

// paintBuffered zeichnet ohne Flackern in einen Zwischenspeicher.
func paintBuffered(hwnd uintptr, content func(dc uintptr)) {
	var ps paintStruct
	dc, _, _ := beginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	var r rect
	getClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	w, h := uintptr(max(1, int(r.R))), uintptr(max(1, int(r.B)))
	mem, _, _ := createDC.Call(dc)
	bmp, _, _ := createBitmap.Call(dc, w, h)
	old, _, _ := selectObject.Call(mem, bmp)
	oldFont, _, _ := selectObject.Call(mem, font)
	setBkMode.Call(mem, 1)
	content(mem)
	bitBlt.Call(dc, 0, 0, w, h, mem, 0, 0, 0x00CC0020)
	selectObject.Call(mem, oldFont)
	selectObject.Call(mem, old)
	deleteObject.Call(bmp)
	deleteDC.Call(mem)
	endPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
}

// ---- Menüs

func cardMenu(f File) {
	var list []menuItem
	for _, s := range config.Slicers {
		if s.Selected {
			list = append(list, menuItem{label: "In " + s.Name + " öffnen", action: func() { openWith(s, f) }})
		}
	}
	for _, g := range gcodeOf[f.Path] {
		for _, s := range config.Slicers {
			if s.Selected {
				label := "GCODE in " + s.Name + " öffnen"
				if len(gcodeOf[f.Path]) > 1 { // welche Platte
					label = strings.TrimPrefix(plateSuffix(f.Path, g.Path), "_") + " in " + s.Name + " öffnen"
				}
				list = append(list, menuItem{label: label, action: func() { openWith(s, g) }})
			}
		}
	}
	if list != nil {
		list = append(list, menuItem{})
	}
	popup(append(list,
		menuItem{label: "Verschieben …", action: func() { openMoveWindow(f) }},
		menuItem{label: "Dateipfad öffnen", action: func() { showFile(f.Path) }},
		menuItem{},
		menuItem{label: "Umbenennen\tF2", action: func() { startRename(f.Path) }},
		menuItem{label: "Löschen\tEntf", action: func() { arm(f.Path) }},
	))
}

// ---- Dateien und Ordner

func showFile(path string) {
	if _, err := os.Stat(path); err != nil {
		alert("Die Datei gibt es nicht mehr. Bitte auf „Aktualisieren“ klicken.")
		return
	}
	shellExecute.Call(window, uintptr(unsafe.Pointer(u("open"))), uintptr(unsafe.Pointer(u("explorer.exe"))),
		uintptr(unsafe.Pointer(u(`/select,"`+path+`"`))), 0, 1)
}

func showFolder(rel string) {
	path := filepath.Join(config.Folder, rel)
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		alert("Diesen Ordner gibt es nicht mehr. Bitte auf „Aktualisieren“ klicken.")
		return
	}
	shellExecute.Call(window, uintptr(unsafe.Pointer(u("explore"))), uintptr(unsafe.Pointer(u(path+`\`))), 0, 0, 1)
}

// noBin: auf Netzlaufwerken und USB-Sticks gibt es keinen Papierkorb.
func noBin(path string) bool {
	kind, _, _ := getDriveType.Call(uintptr(unsafe.Pointer(u(filepath.VolumeName(path) + `\`))))
	return kind == 2 || kind == 4
}

// recycle verschiebt eine Datei in den Papierkorb.
func recycle(path string) bool {
	if noBin(path) && openDialog("Endgültig löschen", "Auf diesem Laufwerk gibt es keinen Papierkorb. „"+shortName(filepath.Base(path))+"“ wird endgültig gelöscht.",
		"Löschen", "Abbrechen", "", true, true) != 1 {
		return false
	}
	return len(remove([]string{path})) == 1
}

// remove löscht ohne Rückfrage von Windows und ohne Ton; liefert, was weg ist.
func remove(paths []string) (gone []string) {
	var from []uint16
	for _, p := range paths {
		name, err := syscall.UTF16FromString(p)
		if err == nil {
			from = append(from, name...)
		}
	}
	if len(from) == 0 {
		return nil
	}
	from = append(from, 0)                     // Liste endet mit zwei Nullzeichen
	flags := uint16(0x40 | 0x10 | 0x4 | 0x400) // Papierkorb, keine Fenster von Windows
	if !noBin(paths[0]) {
		flags |= 0x4000 // falls eine Datei nicht in den Papierkorb passt, warnt Windows
	}
	op := fileOp{Owner: window, Func: 3, From: &from[0], Flags: flags}
	fileOperation.Call(uintptr(unsafe.Pointer(&op)))
	for _, p := range paths {
		if _, err := os.Stat(p); err != nil {
			gone = append(gone, p)
		}
	}
	if left := len(paths) - len(gone); left > 0 && op.Aborted == 0 {
		alert(fmt.Sprintf("%d Datei(en) konnten nicht gelöscht werden. Sind sie noch geöffnet?", left))
	}
	return gone
}

func dropFromList(path string) {
	all = slices.DeleteFunc(all, func(f File) bool { return f.Path == path })
}

// arm: erster Druck auf "Löschen" bzw. Entf.
func arm(path string) {
	armed, selPath = path, path
	updatePanel()
	ensureVisible(path)
	repaint()
}

func deleteFile(path string) {
	armed = ""
	if _, err := os.Stat(path); err != nil {
		alert("Die Datei gibt es nicht mehr. Bitte auf „Aktualisieren“ klicken.")
		return
	}
	if combined(path) {
		deleteGroup(group(File{Path: path}))
		return
	}
	if recycle(path) {
		dropFromList(path)
		selPath = ""
		refreshView()
		if scanning {
			rescan()
		}
	}
}

// moveFile verschiebt in einen Unterordner ("" = Hauptordner), ohne ungefragt zu überschreiben.
func moveFile(f File, rel string) {
	if rel == f.Sub {
		return
	}
	if files := group(f); len(files) > 1 {
		moveGroup(files, rel)
		return
	}
	source, err := os.Stat(f.Path)
	if err != nil {
		alert("Die Datei gibt es nicht mehr. Bitte auf „Aktualisieren“ klicken.")
		return
	}
	target := filepath.Join(config.Folder, rel, f.Name)
	if other, err := os.Lstat(target); err == nil {
		if os.SameFile(source, other) {
			return
		}
		switch openDialog("Datei schon vorhanden", "Im Zielordner gibt es „"+f.Name+"“ schon.\n\n"+
			"Beim Ersetzen kommt die vorhandene Datei in den Papierkorb. Beim Behalten bekommt die neue eine Nummer.",
			"Ersetzen", "Beide behalten", "Abbrechen", false, true) {
		case 1:
			if !recycle(target) {
				return
			}
			dropFromList(target)
		case 2:
			target = freeName(target)
		default:
			return
		}
	}
	if _, err := moveTo(f.Path, target); err != nil {
		alert("Verschieben nicht möglich.\n\n" + err.Error())
		return
	}
	for i := range all {
		if all[i].Path == f.Path {
			all[i].Path, all[i].Name, all[i].Sub = target, filepath.Base(target), rel
		}
	}
	selPath = target
	refreshView()
	rescan()
}

func createRenameEdit(value string, r rect) {
	r.T, r.B = r.T+int32(topBar()), r.B+int32(topBar())
	renameEdit, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u("EDIT"))), uintptr(unsafe.Pointer(u(value))),
		0x40000000|0x10000000|0x00800000|0x80, uintptr(r.L), uintptr(r.T), uintptr(r.R-r.L), uintptr(r.B-r.T), window, 0, appInstance, 0)
	sendMessage.Call(renameEdit, wmSetFont, fontBold, 1)
	sendMessage.Call(renameEdit, 0xB1, 0, ^uintptr(0))
	setFocus.Call(renameEdit)
	repaint()
}

func indexOf(path string) int {
	return slices.IndexFunc(shown, func(f File) bool { return f.Path == path })
}

func ensureVisible(path string) {
	i := indexOf(path)
	if i < 0 {
		return
	}
	_, y := cardPos(i)
	name := nameRect(0, y)
	bottom := y + cardHeight()
	_, h := clientSize()
	if int(name.T) < headerHeight() {
		scrollTo(scroll - (headerHeight() - int(name.T)) - px(8))
	} else if bottom > h {
		scrollTo(scroll + min(bottom-h+px(8), int(name.T)-headerHeight()))
	}
}

// extWidth: Platz für die feste Endung neben dem Eingabefeld.
func extWidth(name string) int {
	if isGcode(name) {
		return px(84)
	}
	return px(42)
}

func startRename(path string) {
	finishRename(true)
	ensureVisible(path)
	i := indexOf(path)
	if i < 0 {
		return
	}
	armed, selPath = "", path
	updatePanel()
	renaming, renamingFolder = shown[i], ""
	r := nameRect(cardPos(i))
	createRenameEdit(stem(renaming.Name), rect{r.L, r.T, r.R - int32(extWidth(renaming.Name)+px(2)), r.T + int32(px(26))})
}

func startFolderRename(rel string) {
	finishRename(true)
	for i, row := range sideRows() {
		if i == 0 || row.Rel != rel {
			continue
		}
		h := sideBottom()
		if r := folderRow(i); int(r.T) < folderTop() {
			sideScroll -= folderTop() - int(r.T)
		} else if int(r.B) > h {
			sideScroll += int(r.B) - h
		}
		renaming, renamingFolder = File{}, rel
		r := folderRow(i)
		createRenameEdit(row.Name, rc(int(r.L)+px(10)+indent(row), int(r.T)+px(3), int(r.R)-px(6), int(r.B)-px(3)))
	}
}

func applyFolderRename(old, input string) {
	oldPath := filepath.Join(config.Folder, old)
	newPath, err := renameFolder(oldPath, input)
	if err != nil {
		alert(err.Error())
		return
	}
	next := filepath.Join(parentOf(old), filepath.Base(newPath))
	rel := func(s string) string {
		if s != "" && inFolder(s, old) {
			return next + s[len(old):]
		}
		return s
	}
	for i := range all {
		if inFolder(all[i].Sub, old) {
			all[i].Sub = rel(all[i].Sub)
			all[i].Path = newPath + all[i].Path[len(oldPath):]
		}
	}
	for i := range dirs {
		dirs[i] = rel(dirs[i])
	}
	for i := range config.Hidden {
		config.Hidden[i] = rel(config.Hidden[i])
	}
	store()
	moved := map[string]bool{}
	for k, v := range expanded {
		moved[rel(k)] = v
	}
	expanded, selected = moved, rel(selected)
	refreshView()
	rescan()
}

func startAPIRename(id string) {
	finishRename(true)
	for i, a := range config.APIs {
		if a.ID == id {
			renaming, renamingFolder, renamingAPI = File{}, "", id
			r := apiRect(i)
			createRenameEdit(a.Name, rc(int(r.L)+px(10), int(r.T)+px(8), int(r.R)-px(8), int(r.B)-px(8)))
		}
	}
}

func removeAPI(id string) {
	config.APIs = slices.DeleteFunc(config.APIs, func(a APIEntry) bool { return a.ID == id })
	if apiView == id {
		shop, apiView, scroll = false, n3dID, 0
	}
	if id == n3dID {
		config.NoN3D = true // Key und Katalog bleiben für später gespeichert
	}
	store()
	clampSide()
	filter()
}

func finishRename(save bool) {
	edit := renameEdit
	if edit == 0 {
		return
	}
	renameEdit = 0 // zuerst, damit beim Schließen nichts doppelt passiert
	value := editText(edit)
	destroyWindow.Call(edit)
	repaint()
	entry, api := keyEntry, renamingAPI
	keyEntry, renamingAPI = false, ""
	switch {
	case !save:
	case api != "":
		if name := strings.TrimSpace(value); name != "" {
			for i := range config.APIs {
				if config.APIs[i].ID == api {
					config.APIs[i].Name = name
				}
			}
			store()
		}
	case entry:
		saveKey(value)
	case renamingFolder != "":
		folder := renamingFolder
		renamingFolder = ""
		applyFolderRename(folder, value)
	default:
		f := renaming
		old := paths(group(f))
		target, err := renameGroup(old, value)
		if err != nil {
			alert(err.Error())
			return
		}
		setRenamed(old, target)
		selPath = target[0]
		filter()
		if scanning {
			rescan()
		}
	}
}

func chooseFolder() {
	display := make([]uint16, 260)
	info := browseInfo{Owner: window, Display: &display[0], Title: u("Ordner mit deinen 3D-Dateien wählen"), Flags: 0x1 | 0x40}
	list, _, _ := browseFolder.Call(uintptr(unsafe.Pointer(&info)))
	if list == 0 {
		return
	}
	defer coTaskMemFree.Call(list)
	buf := make([]uint16, 32768)
	if ok, _, _ := pathFromIDList.Call(list, uintptr(unsafe.Pointer(&buf[0]))); ok == 0 {
		alert("Dieser Ordner kann nicht verwendet werden.")
		return
	}
	if next := syscall.UTF16ToString(buf); next != config.Folder {
		config.Folder, config.Hidden = next, nil // Ausgeblendetes gehört zum alten Ordner
	}
	store()
	scroll, all, shown, dirs = 0, nil, nil, nil
	history = navHistory{} // der alte Verlauf gehört zum alten Ordner
	selected, selPath, armed, sideScroll = "", "", "", 0
	expanded = map[string]bool{}
	rescan()
}

// ---- Maus und Tastatur

// fileAt liefert die Kachel unter der Maus.
func fileAt(x, y int) (File, int, int, bool) {
	if filamentView || shop || x < sideWidth() || y < headerHeight() || panelHit(x, y) {
		return File{}, 0, 0, false
	}
	for i, f := range shown {
		cx, cy := cardPos(i)
		if inside(x, y, rc(cx, cy, cx+cardWidth(), cy+cardHeight())) {
			return f, cx, cy, true
		}
	}
	return File{}, 0, 0, false
}

func folderAt(x, y int) (int, Row, bool) {
	if filamentView || y < folderTop() || y >= sideBottom() {
		return 0, Row{}, false
	}
	for i, row := range sideRows() {
		if inside(x, y, folderRow(i)) {
			return i, row, true
		}
	}
	return 0, Row{}, false
}

func click(x, y int, double bool) {
	setFocus.Call(window)
	// Nach einem Doppelklick folgt noch ein "Loslassen": nicht erneut auswerten.
	if double {
		skipRelease = true
	} else if skipRelease {
		skipRelease = false
		return
	}
	finishRename(true)
	pending := armed
	if !double && armed != "" {
		armed = ""
		repaint()
	}
	if y < 0 {
		if !double {
			topClick(x, y)
		}
		return
	}
	if filamentView {
		if !double {
			stockClick(x, y)
		}
		return
	}
	if x < sideWidth() {
		if !double && !panelClick(x, y) {
			sideClick(x, y)
		}
		return
	}
	// Beim ersten Klick rücken die Kacheln für die Farbanzeige: der Doppelklick
	// meint trotzdem die zuerst getroffene Datei.
	if double && openClicked(x, y) {
		return
	}
	if !double {
		clicked = File{}
		if panelClick(x, y) {
			return
		}
	}
	if clickSelect(x, y, double) || clickPlates(x, y, double) {
		return
	}
	if !double && !shop && len(config.Hidden) > 0 && inside(x, y, showAllButton()) {
		config.Hidden = nil
		store()
		filter()
		return
	}
	if !double && !shop && inside(x, y, refreshButton()) {
		refreshAll()
		return
	}
	if !double && clickTypeButtons(x, y) {
		return
	}
	if !double && inside(x, y, sortButton()) {
		switch {
		case !shop:
			config.SortDesc = !config.SortDesc
			store()
			filter()
		case apiView == n3dID:
			var list []menuItem
			for mode, name := range shopSortNames {
				list = append(list, menuItem{label: name, action: func() {
					config.ShopSort, scroll = mode, 0
					freshState.Pinned = false // neu sortiert: alles an seinen Platz
					saveFresh()
					store()
					filter()
				}})
			}
			popup(list)
		}
		return
	}
	if shop {
		if renameEdit == 0 && apiView == n3dID {
			clickShop(x, y, double)
		}
		return
	}
	f, cx, cy, ok := fileAt(x, y)
	if !ok {
		selPath = ""
		updateScroll()
		repaint()
		return
	}
	// Noch einmal auf dasselbe Modell (Vorschau oder Name) schließt die Farben.
	again := !double && selPath == f.Path && y < cy+imageSize+px(72) && !onFileButton(x, y, cx, cy)
	selPath = f.Path
	if again {
		selPath = ""
	}
	if !double && y < cy+px(8)+imageSize && !onFileButton(x, y, cx, cy) {
		clicked, clickedAt = f, point{int32(x), int32(y)}
	}
	updateScroll()
	keepInView(f.Path, cy)
	repaint()
	if again {
		return
	}
	if double { // Vorschau: Doppelklick öffnet im Standard-Slicer
		if y < cy+px(8)+imageSize {
			if s, ok := defaultSlicer(config); ok {
				openWith(s, f)
			} else {
				openSlicerWindow()
			}
		}
		return
	}
	switch {
	case inside(x, y, half(cx, cy, 0, 0)):
		openMoveWindow(f)
	case inside(x, y, half(cx, cy, 0, 1)):
		showFile(f.Path)
	case inside(x, y, half(cx, cy, 1, 0)):
		if pending == f.Path {
			deleteFile(f.Path)
		} else {
			startRename(f.Path)
		}
	case inside(x, y, half(cx, cy, 1, 1)):
		if pending != f.Path { // sonst "Abbrechen"
			arm(f.Path)
		}
	default:
		if !picking {
			slicerClick(f, x, y, cx, cy)
		}
	}
}

func slicerClick(f File, x, y, cx, cy int) {
	single, grouped := cardSlicers(config)
	for i, s := range single {
		if inside(x, y, slicerRect(cx, cy, i)) {
			openWith(s, f)
			return
		}
	}
	if grouped != nil && inside(x, y, slicerRect(cx, cy, len(single))) {
		var list []menuItem
		for _, s := range grouped {
			list = append(list, menuItem{label: s.Name, action: func() { openWith(s, f) }})
		}
		popup(list)
	}
	if len(single) == 0 && inside(x, y, slicerRect(cx, cy, 0)) {
		openSlicerWindow()
	}
}

func sideClick(x, y int) {
	if inside(x, y, buttonRect(0)) {
		chooseFolder()
		return
	}
	for i, a := range config.APIs {
		switch {
		case inside(x, y, apiEditButton(i)):
			startAPIRename(a.ID)
			return
		case inside(x, y, apiRect(i)):
			shop, apiView, scroll = true, a.ID, 0
			filter()
			return
		}
	}
	i, row, ok := folderAt(x, y)
	switch {
	case !ok:
	case i == 0 && inside(x, y, rowButton(i, 0)):
		showFolder("")
	case i > 0 && inside(x, y, rowButton(i, 0)):
		startFolderRename(row.Rel)
	case i > 0 && inside(x, y, rowButton(i, 1)):
		showFolder(row.Rel)
	case i > 0 && inside(x, y, rowButton(i, 2)):
		toggleFolder(row.Rel)
	case row.HasKids && inside(x, y, arrowRect(i, row)):
		showBranch(i, row.Rel, !expanded[row.Rel])
		repaint()
	default:
		if filled := filledFolders(all, config.TypeFilter); filled != nil && !filled[row.Rel] {
			if _, hidden := hiddenBy(row.Rel, config.Hidden); !hidden {
				return
			}
		}
		open := shop || selected != row.Rel || !expanded[row.Rel]
		selected, shop, scroll = row.Rel, false, 0
		showBranch(i, row.Rel, open)
		filter()
	}
}

// showBranch klappt um; die angeklickte Zeile bleibt dabei unter der Maus.
func showBranch(i int, rel string, open bool) {
	expanded = accordion(rel, open)
	if now := slices.IndexFunc(sideRows(), func(r Row) bool { return r.Rel == rel }); now >= 0 {
		sideScroll += (now - i) * px(36)
	}
	clampSide()
}

func rightClick(x, y int) {
	setFocus.Call(window)
	finishRename(true)
	armed = ""
	if y < 0 {
		return
	}
	if filamentView {
		stockMenu(x, y)
		return
	}
	if f, _, _, ok := fileAt(x, y); ok {
		if !selecting {
			selPath = f.Path
			updateScroll()
			repaint()
			cardMenu(f)
		}
		return
	}
	repaint()
	for i, a := range config.APIs {
		if inside(x, y, apiRect(i)) {
			list := []menuItem{{label: "Umbenennen", action: func() { startAPIRename(a.ID) }}}
			list = append(list, menuItem{label: "Entfernen", action: func() { removeAPI(a.ID); syncPrefs() }})
			popup(list)
			return
		}
	}
	if i, row, ok := folderAt(x, y); ok && x < sideWidth() {
		list := []menuItem{{label: "Ordnerpfad öffnen", action: func() { showFolder(row.Rel) }}}
		if i > 0 {
			list = append(list, menuItem{label: "Umbenennen", action: func() { startFolderRename(row.Rel) }})
			label := "Ausblenden"
			if _, hidden := hiddenBy(row.Rel, config.Hidden); hidden {
				label = "Einblenden"
			}
			list = append(list, menuItem{label: label, action: func() { toggleFolder(row.Rel) }})
			list = append(list, menuItem{}, menuItem{label: "Ordner löschen …", action: func() { deleteFolder(row.Rel) }})
		}
		popup(list)
	}
}

func toggleFolder(rel string) {
	if h, ok := hiddenBy(rel, config.Hidden); ok && h != rel {
		alert("Dieser Ordner ist ausgeblendet, weil „" + h + "“ ausgeblendet ist.\nBlende zuerst den übergeordneten Ordner ein.")
		return
	}
	config.Hidden = toggleHidden(config.Hidden, rel)
	// War der Ordner gewählt, zurück zur Gesamtansicht, sonst bliebe er sichtbar.
	if selected != "" && inFolder(selected, rel) {
		selected = ""
	}
	scroll = 0
	store()
	filter()
}

func endDrag() {
	dragFile, dragging = nil, false
	clampSide()
	repaint()
}

func mouseDown(x, y int) {
	setFocus.Call(window)
	if filamentView {
		if len(printerViews()) > 0 {
			slotDragStart(x, y)
		}
		return
	}
	if f, cx, cy, ok := fileAt(x, y); ok && !checking() && y < int(nameRect(cx, cy).B) && !onFileButton(x, y, cx, cy) {
		dragFile, dragFrom = &f, point{int32(x), int32(y)}
		setCapture.Call(window)
	}
}

// hovered: liegt die Maus über diesem Symbol-Knopf?
func hovered(r rect) bool { return zone(r) }

func iconButton(dc uintptr, r rect, glyph string) {
	if hovered(r) {
		roundBox(dc, r, col(cAccent), px(6))
		text(dc, glyph, r, iconFont, on(theme[cAccent]), centered)
		return
	}
	roundBox(dc, r, ref(mix(theme[cCard], theme[cText], 16)), px(6))
	text(dc, glyph, r, iconFont, on(theme[cCard]), centered)
}

func setMouse(x, y int) {
	mouse = point{int32(x), int32(y)}
	mainHover.move(window, x, y)
}

func trackLeave(hwnd uintptr) {
	track := struct {
		Size, Flags uint32
		Hwnd        uintptr
		Time        uint32
	}{Flags: 2, Hwnd: hwnd} // Bescheid geben, wenn die Maus das Fenster verlässt
	track.Size = uint32(unsafe.Sizeof(track))
	trackMouse.Call(uintptr(unsafe.Pointer(&track)))
}

func mouseMove(x, y int) {
	trackLeave(window)
	setMouse(x, y)
	shopHover(x, y)
	slotDragMove(x, y)
	if dragFile == nil {
		return
	}
	pos = point{int32(x), int32(y)}
	if !dragging {
		dx, dy := x-int(dragFrom.X), y-int(dragFrom.Y)
		if dx*dx+dy*dy < px(8)*px(8) {
			return
		}
		finishRename(true)
		armed, dragging, sideScroll = "", true, 0
	}
	if x < sideWidth() { // am Rand der Seitenleiste mitrollen
		_, h := clientSize()
		if y > h-px(40) {
			sideScroll += px(14)
		} else if y > folderTop() && y < folderTop()+px(30) {
			sideScroll -= px(14)
		}
		clampSide()
	}
	setCursor.Call(appCursor)
	repaint()
}

func mouseUp(x, y int) {
	if slotDragEnd(x, y) {
		return
	}
	f, moving := dragFile, dragging
	var target Row
	hit := false
	if moving && x < sideWidth() {
		_, target, hit = folderAt(x, y)
	}
	dragFile, dragging = nil, false
	if f != nil {
		releaseCapture.Call()
	}
	if !moving {
		click(x, y, false)
		return
	}
	clampSide()
	repaint()
	if hit {
		moveFile(*f, target.Rel)
	}
}

// keyPress behandelt F5, F2, Entf und Esc; true = verarbeitet.
func keyPress(key, info uintptr) bool {
	if filamentView {
		switch {
		case slotDrag.id != 0 && key == 0x1B:
			slotDragCancel()
			releaseCapture.Call()
		case stockSelecting && key == 0x1B:
			setStockSelecting(false)
		case stockSelecting && key == 0x2E && info&(1<<30) == 0:
			deleteChecked()
		default:
			return false
		}
		return true
	}
	switch key {
	case 0x74: // F5
		finishRename(true)
		refreshAll()
	case 0x1B: // Esc
		armed, selPath = "", ""
		updateScroll()
		if picking && !building {
			stopPicking()
		}
		if selecting {
			setSelecting(false)
		}
		if dragFile != nil {
			endDrag()
			releaseCapture.Call()
		}
		repaint()
	case 0x71: // F2
		if !shop && !selecting && indexOf(selPath) >= 0 {
			startRename(selPath)
		}
	case 0x2E: // Entf: gedrückt halten zählt nicht als zweiter Druck
		if selectMode() && info&(1<<30) == 0 {
			deleteMarked()
			return true
		}
		if info&(1<<30) != 0 || shop || indexOf(selPath) < 0 {
			return true
		}
		if armed == selPath {
			deleteFile(selPath)
		} else {
			arm(selPath)
		}
	default:
		return false
	}
	return true
}

func scrollTo(p int) {
	finishRename(true)
	scroll = p
	updateScroll()
	repaint()
}

func xy(l uintptr) (int, int) { return int(int16(l)), int(int16(l >> 16)) }

// mainXY: wie xy, im Hauptfenster ab der Unterkante der Kopfleiste.
func mainXY(l uintptr) (int, int) {
	x, y := xy(l)
	return x, y - topBar()
}

func wndProc(hwnd, msg, w, l uintptr) uintptr {
	if window == 0 {
		r, _, _ := defWindowProc.Call(hwnd, msg, w, l)
		return r
	}
	if r, ok := quiet(msg, l); ok {
		return r
	}
	switch msg {
	case wmMeasureItem:
		measureMenuItem(l)
		return 1
	case wmDrawItem:
		drawMenuItem(l)
		return 1
	case wmPaint:
		paintBuffered(window, draw)
		return 0
	case wmEraseBkgnd:
		return 1
	case 0x7: // Fokus zurück: ein Barcode-Scanner tippt ins Barcode-Feld
		if filamentView && barcodeEdit != 0 {
			focusBarcode()
			return 0
		}
	case wmSize:
		if w != 1 && arrivalWindow == 0 && len(arrivals) > 0 {
			run(openArrivals) // kam, während das Fenster minimiert war
		}
		finishRename(true)
		if filamentView {
			scrollFilters(0)
		}
		placeSearch()
		clampSide()
		updateScroll()
		repaint()
		return 0
	case wmVScroll:
		si := scrollInfo{Mask: 0x17}
		si.Size = uint32(unsafe.Sizeof(si))
		getScrollInfo.Call(window, 1, uintptr(unsafe.Pointer(&si)))
		p := scroll
		switch w & 0xffff {
		case 0:
			p -= px(40)
		case 1:
			p += px(40)
		case 2:
			p -= int(si.Page)
		case 3:
			p += int(si.Page)
		case 4, 5:
			p = int(si.Track)
		}
		scrollTo(p)
		return 0
	case wmMouseWheel:
		x, y := xy(l)
		at := point{int32(x), int32(y)}
		screenToClient.Call(window, uintptr(unsafe.Pointer(&at)))
		rows := 1
		if int16(w>>16) > 0 {
			rows = -1
		}
		if wheelNeeds(int(at.X), int(at.Y)-topBar(), rows) {
			return 0
		}
		if int(at.X) < sideWidth() && filamentView {
			scrollFilters(-int(int16(w>>16)) * px(72) / 120)
			return 0
		}
		if int(at.X) < sideWidth() {
			finishRename(true)
			sideScroll -= int(int16(w>>16)) * px(72) / 120
			clampSide()
			repaint()
			return 0
		}
		scrollTo(scroll - int(int16(w>>16))*px(100)/120)
		return 0
	case wmLButtonDown:
		mouseDown(mainXY(l))
		return 0
	case wmMouseMove:
		mouseMove(mainXY(l))
		return 0
	case wmLButtonUp:
		mouseUp(mainXY(l))
		return 0
	case wmLButtonDblClk:
		x, y := mainXY(l)
		click(x, y, true)
		return 0
	case wmRButtonUp:
		rightClick(mainXY(l))
		return 0
	case 0x2A3: // Maus hat das Fenster verlassen
		setMouse(-1, -1)
		shopHover(-1, -1)
		return 0
	case wmCaptureChanged:
		slotDragCancel()
		if dragFile != nil {
			endDrag()
		}
		return 0
	case wmCommand:
		if l == renameEdit && renameEdit != 0 && w>>16 == 0x200 {
			postMessage.Call(window, wmRenameDone, l, 0)
		}
		if l == search && search != 0 && w>>16 == 0x300 && !switching {
			finishRename(true)
			scroll, armed = 0, ""
			if filamentView {
				refreshSpools()
			} else {
				filter()
			}
		}
		return 0
	case wmRun:
		runTasks()
		return 0
	case wmRenameDone:
		if w == renameEdit && !keyEntry { // Key-Feld bleibt beim Fensterwechsel offen
			finishRename(true)
		}
		return 0
	case wmCtlColorEdit:
		setTextColor.Call(w, on(theme[cCard]))
		setBkColor.Call(w, col(cCard))
		return editBrush
	case wmScanned:
		mu.Lock()
		done := resultGeneration == scanGeneration
		if done {
			all, dirs, twins = scanResult, scanDirs, scanTwins
		}
		mu.Unlock()
		if done {
			if !keyEntry {
				finishRename(false)
			}
			scanning = false
			rememberDownloads()
			refreshView()
		}
		return 0
	case wmTimer:
		if w == marqueeTimer {
			// Ohne repaint(): der Zeilen-Zwischenspeicher bleibt gültig.
			invalidate.Call(window, 0, 0)
			return 0
		}
	case wmThumb:
		repaint()
		return 0
	case wmDestroy:
		postQuit.Call(0)
		return 0
	}
	r, _, _ := defWindowProc.Call(hwnd, msg, w, l)
	return r
}

func newFont(face string, size, weight int) uintptr {
	f, _, _ := createFont.Call(uintptr(-px(size)), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(u(face))))
	return f
}

func register(name string, style uint32, proc func(hwnd, msg, w, l uintptr) uintptr) {
	// Jedes Fenster kann die eigenen Menüs zeichnen, auch das der Textfelder.
	withMenus := func(hwnd, msg, w, l uintptr) uintptr {
		switch msg {
		case wmMeasureItem:
			measureMenuItem(l)
			return 1
		case wmDrawItem:
			drawMenuItem(l)
			return 1
		}
		return proc(hwnd, msg, w, l)
	}
	wc := wndClass{Style: style, Proc: syscall.NewCallback(withMenus), Instance: appInstance, Cursor: appCursor, Class: u(name)}
	wc.Size = uint32(unsafe.Sizeof(wc))
	wc.Icon, _, _ = loadIcon.Call(appInstance, 1) // Symbol aus rsrc_windows_amd64.syso
	wc.IconSm = wc.Icon
	registerClass.Call(uintptr(unsafe.Pointer(&wc)))
}

func main() {
	runtime.LockOSThread()
	setDPIAware.Call()
	coInitialize.Call(0, 0x2)
	screen, _, _ := getDC.Call(0)
	if v, _, _ := getDeviceCaps.Call(screen, 88); v > 0 {
		dpi = int(v)
	}
	releaseDC.Call(0, screen)
	imageSize = px(220)
	font, fontBold = newFont("Segoe UI", 14, 400), newFont("Segoe UI", 14, 600)
	iconFont = newFont("Segoe MDL2 Assets", 14, 400)
	titleFont = newFont("Segoe UI", 20, 700)
	config = loadConfig()
	eyeColors = config.EyeColors
	config.APIs = apiList(config.APIs, config.NoN3D)
	cleanTypes(&config)
	config.ShopSort = max(0, min(config.ShopSort, len(shopSortNames)-1))
	initScheme(&config)
	loadTheme()

	appInstance, _, _ = moduleHandle.Call(0)
	appCursor, _, _ = loadCursor.Call(0, 32512)
	register("ThreeMFBibliothek", 0x8, wndProc)
	register("ThreeMFPraeferenzen", 0, prefsProc)
	register("ThreeMFDrucker", 0, pickerProc)
	register("ThreeMFHinweis", 0, dialogProc)
	register("ThreeMFVerschieben", 0x8, moveProc)
	register("ThreeMFFarbe", 0, colorProc)
	register("ThreeMFSpule", 0, spoolProc)
	register("ThreeMFMischer", 0, mixerProc)
	register("ThreeMFNeu", 0, arrivalProc)
	register("ThreeMFDruck", 0, usedProc)
	register("ThreeMFPlatz", 0, slotPickProc)
	hwnd, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(u("ThreeMFBibliothek"))), uintptr(unsafe.Pointer(u(appName))),
		0x00CF0000|0x00200000|0x02000000|0x10000000, 0x80000000, 0x80000000, uintptr(px(1320)), uintptr(px(820)), 0, 0, appInstance, 0)
	if hwnd == 0 {
		alert("Fenster konnte nicht erstellt werden: " + err.Error())
		return
	}
	window = hwnd
	search, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(u("EDIT"))), 0, 0x40000000|0x10000000|0x80,
		0, 0, 0, 0, window, 0, appInstance, 0)
	sendMessage.Call(search, wmSetFont, font, 1)
	refreshSlicers()
	loadSpools()
	applyTheme()
	placeSearch()
	go loader()
	go stlLoader()
	initShop()
	startSync()
	updateScroll()
	rescan()
	showWindow.Call(window, 3) // immer maximiert starten
	cleanupUpdate()
	announceUpdate()

	var m msgT
	for {
		r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if navMessage(&m) {
			continue
		}
		// Alt+A markiert in allen Eingabefeldern alles.
		if m.Message == 0x104 && m.W == 'A' && (m.Hwnd == search || (moveEdit != 0 && m.Hwnd == moveEdit) || (renameEdit != 0 && m.Hwnd == renameEdit) || (thresholdEdit != 0 && m.Hwnd == thresholdEdit) || (prefsEdit != 0 && m.Hwnd == prefsEdit) || (barcodeEdit != 0 && m.Hwnd == barcodeEdit)) {
			sendMessage.Call(m.Hwnd, 0xB1, 0, ^uintptr(0))
			continue
		}
		if m.Message == wmKeyDown {
			switch {
			case moveDialog != 0 && (m.Hwnd == moveEdit || m.Hwnd == moveDialog) && (m.W == 13 || m.W == 27):
				if m.W == 13 {
					confirmMove()
				} else {
					closeMove()
				}
				continue
			// Enter speichert, Esc bricht ab.
			case renameEdit != 0 && m.Hwnd == renameEdit && (m.W == 13 || m.W == 27):
				finishRename(m.W == 13)
				continue
			case prefsEdit != 0 && m.Hwnd == prefsEdit && (m.W == 13 || m.W == 27):
				endPrefsEdit(m.W == 13)
				continue
			case thresholdEdit != 0 && m.Hwnd == thresholdEdit && m.W == 13:
				commitThreshold()
				continue
			case barcodeEdit != 0 && m.Hwnd == barcodeEdit && (m.W == 13 || m.W == 27):
				scanned(m.W == 13)
				continue
			case m.Hwnd == window && keyPress(m.W, m.L):
				continue
			case m.Hwnd == search && m.W == 0x74 && keyPress(m.W, m.L):
				continue
			}
		}
		if pasteKey(&m) {
			continue
		}
		if silent(&m) {
			continue
		}
		translateMsg.Call(uintptr(unsafe.Pointer(&m)))
		dispatchMsg.Call(uintptr(unsafe.Pointer(&m)))
	}
}
