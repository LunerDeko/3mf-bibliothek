package main

// Oberfläche für den Bereich "N3D Designs".

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var (
	crypt32   = syscall.NewLazyDLL("crypt32.dll")
	protect   = crypt32.NewProc("CryptProtectData")
	unprotect = crypt32.NewProc("CryptUnprotectData")
	localFree = kernel32.NewProc("LocalFree")
)

type blob struct {
	Size uint32
	Data *byte
}

// crypt verschlüsselt bzw. entschlüsselt mit dem Windows-Benutzerkonto (DPAPI).
func crypt(proc *syscall.LazyProc, in []byte) []byte {
	if len(in) == 0 {
		return nil
	}
	src := blob{uint32(len(in)), &in[0]}
	var out blob
	ok, _, _ := proc.Call(uintptr(unsafe.Pointer(&src)), 0, 0, 0, 0, 1, uintptr(unsafe.Pointer(&out)))
	if ok == 0 {
		return nil
	}
	defer localFree.Call(uintptr(unsafe.Pointer(out.Data)))
	return append([]byte(nil), unsafe.Slice(out.Data, out.Size)...)
}

var (
	shop        bool // Bereich "N3D Designs" aktiv
	designs     []Design
	shopShown   []Design
	notMine     bool                  // Ansicht "Nicht Meine"
	external    = map[string]string{} // Dateiname -> MakerWorld-Link
	apiKey      string
	busy        string // laufende Aktion, leer = bereit
	accountText string
	used        int
	keyEntry    bool
	tasks       []func() // Ergebnisse für den Oberflächen-Thread
	images      = map[string]*thumb{}
	imageQueue  = make(chan job2, 64)
)

type job2 struct {
	design Design
	bg     uint32
	key    string
}

func dataDir() string { return filepath.Dir(configPath()) }

func initShop() {
	if raw, err := base64.StdEncoding.DecodeString(config.APIKey); err == nil {
		apiKey = string(crypt(unprotect, raw))
	}
	if data, err := os.ReadFile(filepath.Join(dataDir(), "n3d_catalog_v2.json")); err == nil {
		_ = json.Unmarshal(data, &designs)
	}
	if data, err := os.ReadFile(freshPath()); err == nil {
		_ = json.Unmarshal(data, &freshState)
	}
	if data, err := os.ReadFile(marksPath()); err == nil {
		_ = json.Unmarshal(data, &marks)
	}
	if data, err := os.ReadFile(externalPath()); err == nil {
		_ = json.Unmarshal(data, &external)
	}
	if external == nil {
		external = map[string]string{}
	}
	if marks == nil {
		marks = map[string]Mark{}
	}
	go imageLoader()
}

func run(f func()) {
	mu.Lock()
	tasks = append(tasks, f)
	mu.Unlock()
	postMessage.Call(window, wmRun, 0, 0)
}

func runTasks() {
	mu.Lock()
	list := tasks
	tasks = nil
	mu.Unlock()
	for _, f := range list {
		f()
	}
}

func imageLoader() {
	for j := range imageQueue {
		t := &thumb{}
		func() {
			defer func() { _ = recover() }()
			cache := filepath.Join(dataDir(), "n3d_images", strings.TrimSuffix(fileName(j.design.Slug, j.design.Revision), ".3mf")+".png")
			var img image.Image
			if data, err := os.ReadFile(cache); err == nil {
				img, _, _ = image.Decode(bytes.NewReader(data))
			}
			if img == nil {
				if img = sprite(j.design); img != nil {
					// Verkleinert, mit Transparenz, zwischenspeichern.
					small := shrink(img, 256)
					var out bytes.Buffer
					if png.Encode(&out, small) == nil && os.MkdirAll(filepath.Dir(cache), 0o755) == nil {
						_ = os.WriteFile(cache, out.Bytes(), 0o600)
					}
					img = small
				}
			}
			if img != nil {
				t.pixels = render(img, imageSize, j.bg)
			}
		}()
		mu.Lock()
		images[j.key] = t
		mu.Unlock()
		postMessage.Call(window, wmThumb, 0, 0)
	}
}

func shopImage(d Design) *thumb {
	mu.Lock()
	defer mu.Unlock()
	k := fmt.Sprintf("%s|%s|%06x", d.Slug, d.Revision, theme[cPreview])
	t, known := images[k]
	if !known {
		select {
		case imageQueue <- job2{d, theme[cPreview], k}:
			images[k] = nil
		default:
		}
	}
	return t
}

func shopButtons() []rect {
	var out []rect
	x := gridLeft()
	for _, w := range []int{170, 160} {
		out = append(out, rect{int32(x), int32(px(96)), int32(x + px(w)), int32(px(130))})
		x += px(w + 10)
	}
	return out
}

func profileRect(x, y, i int) rect {
	top := y + px(8) + imageSize + px(72) + i*px(36)
	return rc(x+px(8), top, x+px(8)+imageSize, top+px(32))
}

var rowCache int // 0: neu berechnen

// profileRows: so viele Profil-Knöpfe braucht die vollste Kachel.
func profileRows() int {
	// Zwischengespeichert: wird beim Zeichnen für jede Kachel gebraucht.
	if rowCache > 0 {
		return rowCache
	}
	n := 1
	have := owned(marks, all)
	for _, d := range shopShown {
		list, _ := cardButtons(d, have)
		n = max(n, len(list))
	}
	rowCache = n
	return n
}

var marks = map[string]Mark{} // gemerkte Downloads

// freshState: was beim letzten "Katalog laden" neu oder geändert war.
var freshState struct {
	Pinned  bool              `json:"pinned"` // steht vorne, bis neu sortiert wird
	Designs map[string]string `json:"designs"`
}

func freshPath() string { return filepath.Join(dataDir(), "n3d_fresh.json") }

func saveFresh() {
	if data, err := json.Marshal(freshState); err == nil && os.MkdirAll(dataDir(), 0o755) == nil {
		_ = os.WriteFile(freshPath(), data, 0o600)
	}
}

func externalPath() string { return filepath.Join(dataDir(), "n3d_external.json") }

func openLink(link string) {
	if !safeLink(link) {
		alert("Dieser Link wird aus Sicherheitsgründen nicht geöffnet:\n" + link)
		return
	}
	shellExecute.Call(window, uintptr(unsafe.Pointer(u("open"))), uintptr(unsafe.Pointer(u(link))), 0, 0, 1)
}

func viewButton(i int) rect {
	l := int(shopButtons()[1].R) + px(30) + i*px(140)
	return rc(l, px(96), l+px(134), px(130))
}

type cardButton struct {
	label  string
	color  int // Farbindex, -1: schon vorhanden
	action func()
}

// cardButtons beschreibt die Knöpfe einer Kachel; frameColor < 0: kein Rahmen.
func cardButtons(d Design, have map[string]bool) (list []cardButton, frameColor int) {
	page := func() { openLink(pageURL(d.Slug)) }
	switch {
	case !d.Entitled:
		return []cardButton{{"Auf N3D ansehen", cForeign, page}}, cForeign
	case freeDesign(d):
		return []cardButton{{"MakerWorld (über N3D)", cExternal, page}}, cExternal
	}
	frameColor = -1
	outside := 0
	for _, p := range officialProfiles(d) {
		key := strings.ToLower(fileName(d.Slug, p.File))
		link, isExternal := external[key]
		if !profileShown(config.ShopProfile, p, link) {
			continue
		}
		switch {
		case hasProfile(have, d, p):
			list = append(list, cardButton{"✓ " + p.Label + " vorhanden", -1, nil})
		case isExternal:
			outside++
			label := p.Label + ": MakerWorld"
			if link == "" {
				link, label = pageURL(d.Slug), p.Label+": auf N3D ansehen"
			}
			list = append(list, cardButton{label, cExternal, func() { openLink(link) }})
		default:
			list = append(list, cardButton{p.Label, cAccent, func() {
				if busy == "" && apiKey != "" {
					downloadDesign(d, p)
				}
			}})
		}
	}
	if outside > 0 && outside == len(list) {
		frameColor = cExternal
	}
	if len(list) == 0 {
		list = []cardButton{{"Auf N3D ansehen", cExternal, page}}
		frameColor = cExternal
	}
	return
}

func marksPath() string { return filepath.Join(dataDir(), "n3d_downloads.json") }

func saveMarks() {
	if data, err := json.Marshal(marks); err == nil && os.MkdirAll(dataDir(), 0o755) == nil {
		_ = os.WriteFile(marksPath(), data, 0o600)
	}
}

func rememberDownloads() {
	if rememberByName(marks, designs, all) {
		saveMarks()
	}
}

func filterShop(term string) {
	rowCache = 0
	shopShown = shopShown[:0]
	for _, d := range splitMine(designs, notMine) {
		if apiView != n3dID {
			break
		}
		d.Title = cleanTitle(d.Title)
		if designShown(config.ShopProfile, d, external) && strings.Contains(strings.ToLower(displayTitle(d)+" "+d.Slug), term) {
			shopShown = append(shopShown, d)
		}
	}
	sortDesigns(shopShown, config.ShopSort)
	if freshState.Pinned {
		pinFresh(shopShown, freshState.Designs)
	}
}

// profileFilterRect: die Filter stehen zwischen Sortierung und Suche.
func profileFilterRect(i int) rect {
	widths := []int{54, 58, 50, 56, 108}
	l := int(sortButton().R) + px(8)
	for _, w := range widths[:i] {
		l += px(w + 4)
	}
	return rc(l, toolTop(), l+px(widths[i]), toolBottom())
}

func profileFiltersShown() bool { return shop && apiView == n3dID }

func drawProfileFilters(dc uintptr) {
	if !profileFiltersShown() {
		return
	}
	for i, name := range profileNames {
		if config.ShopProfile == i {
			button(dc, profileFilterRect(i), name)
		} else {
			greyButton(dc, profileFilterRect(i), name, fontBold)
		}
	}
}

func clickProfileFilters(x, y int) bool {
	if !profileFiltersShown() {
		return false
	}
	for i := range profileNames {
		if inside(x, y, profileFilterRect(i)) {
			config.ShopProfile, scroll = i, 0
			store()
			filter()
			return true
		}
	}
	return false
}

// drawShop zeichnet die Kacheln des Katalogs.
func drawShop(dc uintptr) {
	_, h := clientSize()
	have := owned(marks, all)
	marqueeSeen = false
	defer marqueeDone()
	for i, d := range shopShown {
		x, y := cardPos(i)
		if y+cardHeight() < headerHeight() || y > h {
			continue
		}
		roundBox(dc, rect{int32(x), int32(y), int32(x + cardWidth()), int32(y + cardHeight())}, col(cCard), cardRadius())
		ix, iy := x+px(8), y+px(8)
		area := rect{int32(ix), int32(iy), int32(ix + imageSize), int32(iy + imageSize)}
		roundBox(dc, area, col(cPreview), smallRadius())
		switch t := shopImage(d); {
		case t == nil:
			text(dc, "Lädt …", area, font, on(theme[cPreview]), centered)
		case t.pixels == nil:
			text(dc, "Keine Vorschau", area, font, on(theme[cPreview]), centered)
		default:
			head := bitmapHeader{Size: 40, Width: int32(imageSize), Height: int32(-imageSize), Planes: 1, Bits: 32}
			setDIBits.Call(dc, uintptr(ix), uintptr(iy), uintptr(imageSize), uintptr(imageSize), 0, 0, 0, uintptr(imageSize),
				uintptr(unsafe.Pointer(&t.pixels[0])), uintptr(unsafe.Pointer(&head)), 0)
			cutCorners(dc, area, col(cCard), smallRadius())
		}
		if label := freshState.Designs[d.Slug]; label != "" {
			fill := theme[cAccent]
			if label != "Neu" {
				fill = theme[cExternal]
			}
			badge := rc(ix+px(6), iy+px(6), ix+px(18)+textWidth(dc, label, fontBold), iy+px(26))
			roundBox(dc, badge, ref(fill), px(6))
			text(dc, label, badge, fontBold, on(fill), centered)
		}
		ty := iy + imageSize + px(6)
		text(dc, displayTitle(d), rect{int32(ix), int32(ty), int32(ix + imageSize), int32(ty + px(40))}, fontBold, on(theme[cCard]), 0x1|0x10|0x2000|0x8000)
		list, frameColor := cardButtons(d, have)
		if frameColor >= 0 {
			roundFrame(dc, rc(x, y, x+cardWidth(), y+cardHeight()), int32(px(3)), col(frameColor), cardRadius())
		}
		for _, b := range list {
			if b.color == cAccent {
				head := rect{int32(ix), int32(iy + imageSize + px(48)), int32(ix + imageSize), int32(iy + imageSize + px(68))}
				text(dc, "Herunterladen", head, font, muted(), centered)
				break
			}
		}
		for n, b := range list {
			r := profileRect(x, y, n)
			key := fmt.Sprintf("%s|%d", d.Slug, n)
			if b.color < 0 {
				roundBox(dc, r, ref(mix(theme[cCard], theme[cText], 16)), smallRadius())
				buttonText(dc, key, b.label, r, muted())
				continue
			}
			hoverFill(dc, r, theme[b.color])
			buttonText(dc, key, b.label, r, on(theme[b.color]))
		}
	}
}

func drawShopHeader(dc uintptr) string {
	if apiView != n3dID {
		return "Vorbereitet: Schick mir die API-Dokumentation dieses Dienstes, dann binde ich ihn ein."
	}
	label := "API-Key eingeben"
	if apiKey != "" {
		label = "API-Key ändern"
	}
	for i, s := range []string{label, "Katalog laden"} {
		button(dc, shopButtons()[i], s)
	}
	if !keyEntry {
		for i, label := range []string{"Nur Meine", "Nicht Meine"} {
			if notMine == (i == 1) {
				button(dc, viewButton(i), label)
			} else {
				greyButton(dc, viewButton(i), label, fontBold)
			}
		}
	}
	switch {
	case keyEntry:
		return "Key mit Strg+V einfügen und Enter drücken (Esc bricht ab)."
	case busy != "":
		return busy
	case apiKey == "":
		return "Zuerst deinen N3D-API-Key eingeben."
	case len(designs) == 0:
		return "Auf „Katalog laden“ klicken.  " + accountText
	}
	s := fmt.Sprintf("%d von %d Designs", len(shopShown), len(splitMine(designs, notMine)))
	if n := len(freshState.Designs); n > 0 {
		s += fmt.Sprintf("   •   %d neu oder geändert", n)
	}
	if accountText != "" {
		s += "   •   " + accountText
	}
	return s
}

func startKeyEntry() {
	keyEntry, renamingFolder, renaming = true, "", File{}
	r := shopButtons()[1]
	createRenameEdit("", rect{r.R + int32(px(16)), r.T + int32(px(4)), r.R + int32(px(376)), r.B - int32(px(4))})
	sendMessage.Call(renameEdit, 0xCC, uintptr('●'), 0) // Key verdeckt anzeigen
}

func saveKey(value string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return
	}
	if !strings.HasPrefix(value, "n3d_sk_") {
		alert("Das sieht nicht wie ein N3D-API-Key aus. Er beginnt mit „n3d_sk_“.")
		return
	}
	encrypted := crypt(protect, []byte(value))
	if encrypted == nil {
		alert("Der Key konnte nicht verschlüsselt gespeichert werden.")
		return
	}
	apiKey, config.APIKey = value, base64.StdEncoding.EncodeToString(encrypted)
	accountText, designs, shopShown = "", nil, nil
	_ = os.Remove(filepath.Join(dataDir(), "n3d_catalog_v2.json"))
	freshState.Designs, freshState.Pinned = nil, false
	saveFresh()
	store()
	filter()
}

// loadCatalog holt Kontostand und Katalog (nur auf Knopfdruck).
func loadCatalog() {
	key := apiKey
	busy = "Katalog wird geladen …"
	repaint()
	go func() {
		a, err := account(key)
		var list []Design
		requests := 0
		if err == nil {
			list, requests, err = catalog(key)
		}
		run(func() {
			busy = ""
			if key != apiKey {
				return
			}
			if err != nil {
				alert(err.Error())
				repaint()
				return
			}
			freshState.Designs = freshDesigns(designs, list)
			freshState.Pinned = len(freshState.Designs) > 0
			saveFresh()
			if freshState.Pinned {
				scroll = 0
			}
			designs = list
			used = a.Usage.Month + requests
			setAccountText(a)
			if data, e := json.Marshal(list); e == nil && os.MkdirAll(dataDir(), 0o755) == nil {
				_ = os.WriteFile(filepath.Join(dataDir(), "n3d_catalog_v2.json"), data, 0o600)
			}
			rememberDownloads()
			filter()
			if !a.Key.Downloads {
				alert("Dieser Key darf keine Dateien herunterladen.\n\nErstelle bei N3D unter Dashboard > Tools > Design API einen neuen Key und aktiviere „Allow file downloads“.")
			}
		})
	}()
}

var monthLimit int

func setAccountText(a Account) {
	monthLimit = 0
	if a.Usage.Limit != nil {
		monthLimit = *a.Usage.Limit
	}
	accountText = "Verbunden als " + a.Name
	if monthLimit > 0 {
		accountText += fmt.Sprintf("   •   ca. %d von %d Anfragen in 30 Tagen verbraucht", used, monthLimit)
	}
}

func downloadDesign(d Design, p ProfileButton) {
	if config.Folder == "" {
		alert("Bitte zuerst links über „Ordner wählen“ deinen Ordner auswählen.")
		return
	}
	key, dir := apiKey, filepath.Join(config.Folder, "N3D")
	busy = d.Title + " (" + p.Label + ") wird heruntergeladen …"
	repaint()
	go func() {
		name := saveName(d, p)
		err := download(key, d.Slug, p.Query, name, dir)
		var mark *Mark
		if info, e := os.Stat(filepath.Join(dir, name)); err == nil && e == nil {
			mark = &Mark{info.Size(), info.ModTime().UnixNano()}
		}
		run(func() {
			busy = ""
			var ext *externalError
			if errors.As(err, &ext) {
				external[strings.ToLower(fileName(d.Slug, p.File))] = ext.URL
				if data, e := json.Marshal(external); e == nil {
					_ = os.WriteFile(externalPath(), data, 0o600)
				}
			}
			if err != nil {
				alert(err.Error())
				repaint()
				return
			}
			if mark != nil {
				marks[strings.ToLower(fileName(d.Slug, p.File))] = *mark
				saveMarks()
			}
			if monthLimit > 0 {
				used++
				if i := strings.Index(accountText, "ca. "); i >= 0 {
					accountText = accountText[:i] + fmt.Sprintf("ca. %d von %d Anfragen in 30 Tagen verbraucht", used, monthLimit)
				}
			}
			rescan()
		})
	}()
}

func clickShop(x, y int, double bool) {
	if double {
		return
	}
	for i, r := range shopButtons() {
		if inside(x, y, r) {
			switch {
			case busy != "":
			case i == 0:
				startKeyEntry()
			case i == 1 && apiKey != "":
				loadCatalog()
			}
			return
		}
	}
	for i := 0; i < 2; i++ {
		if inside(x, y, viewButton(i)) {
			notMine, scroll = i == 1, 0
			filter()
			return
		}
	}
	if y < headerHeight() {
		return
	}
	have := owned(marks, all)
	for i, d := range shopShown {
		cx, cy := cardPos(i)
		list, _ := cardButtons(d, have)
		for n, b := range list {
			if inside(x, y, profileRect(cx, cy, n)) && b.action != nil {
				b.action()
				return
			}
		}
	}
}

// shopHover merkt sich den Knopf unter der Maus (für den Lauftext).
func shopHover(x, y int) {
	if filamentView {
		return
	}
	key := ""
	if shop && y >= headerHeight() && x >= sideWidth() {
		for i, d := range shopShown {
			cx, cy := cardPos(i)
			for n := 0; n < profileRows(); n++ {
				if inside(x, y, profileRect(cx, cy, n)) {
					key = fmt.Sprintf("%s|%d", d.Slug, n)
				}
			}
		}
	}
	if key != hoverKey {
		hoverKey = key
		repaint()
	}
}
