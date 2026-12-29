package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

type Config struct {
	Folder      string            `json:"folder"`
	Slicer      string            `json:"slicer"`
	APIKey      string            `json:"n3d_key,omitempty"` // verschlüsselt
	Profile     string            `json:"n3d_profile,omitempty"`
	Colors      map[string]string `json:"colors,omitempty"`
	Scheme      string            `json:"scheme,omitempty"`  // gewähltes Farbschema
	Schemes     []Scheme          `json:"schemes,omitempty"` // selbst gespeicherte
	Recent      []string          `json:"recent_colors,omitempty"`
	ShopProfile int               `json:"shop_profile,omitempty"` // Filter der N3D-Ansicht

	Slicers    []Slicer   `json:"slicers,omitempty"`
	Default    string     `json:"default_slicer,omitempty"` // Pfad
	Threshold  int        `json:"group_threshold,omitempty"`
	SortDesc   bool       `json:"sort_desc,omitempty"`
	ShopSort   int        `json:"shop_sort,omitempty"`
	APIs       []APIEntry `json:"apis,omitempty"`
	PrefsW     int        `json:"settings_width,omitempty"` // zuletzt gezogene Größe
	PrefsH     int        `json:"settings_height,omitempty"`
	NoSTL      bool       `json:"no_stl,omitempty"`         // STL-Dateien ausblenden
	TypeFilter int        `json:"type_filter,omitempty"`    // Alle, 3MF, STL oder STEP
	No3MF      bool       `json:"no_3mf,omitempty"`         // 3MF-Dateien ausblenden
	ShowSTEP   bool       `json:"show_step,omitempty"`      // STEP-Dateien anzeigen (ab Werk aus)
	NoN3D      bool       `json:"no_n3d,omitempty"`         // N3D Designs entfernt
	Hidden     []string   `json:"hidden_folders,omitempty"` // relativ zum Ordner
	Printers   []Printer  `json:"printers,omitempty"`
	Printer    string     `json:"last_printer,omitempty"`

	BetaUpdates bool `json:"beta_updates,omitempty"`

	Collapsed      []string `json:"collapsed_filament,omitempty"` // eingeklappte Gruppen der Filament-Liste
	NoPanelPreview bool     `json:"no_color_preview,omitempty"`   // Farbanzeige ohne Vorschaubild
	PanelPlace     string   `json:"colors_place,omitempty"`       // Farbanzeige: "" unten links, "right", "tile"
	SpoolOrder     int      `json:"filament_order,omitempty"`     // Sortierung der Filament-Liste
	LowWarn        bool     `json:"low_warning,omitempty"`        // Warnung bei knappem Bestand
	LowLimit       int      `json:"low_limit,omitempty"`          // knapp ab höchstens so vielen Rollen zu 1000 g

	EyeColors bool `json:"eye_colors,omitempty"` // Farbvergleich wie das Auge

	BackCloses bool `json:"back_closes,omitempty"` // Zurück schließt zuerst Anzeige und Auswahl

	SyncCode string `json:"sync_code,omitempty"` // Kopplungscode des Handys, verschlüsselt; leer: Abgleich aus
}

type File struct {
	Path, Name, Sub string
	Size, Modified  int64
}

func configPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return filepath.Join(dir, "3MF-Bibliothek", "config.json")
}

func loadConfig() (c Config) {
	if data, err := os.ReadFile(configPath()); err == nil {
		_ = json.Unmarshal(data, &c)
	}
	return
}

func saveConfig(c Config) error {
	if err := os.MkdirAll(filepath.Dir(configPath()), 0o755); err != nil {
		return err
	}
	data, _ := json.MarshalIndent(c, "", "  ")
	return os.WriteFile(configPath(), data, 0o600)
}

// scan findet alle 3MF-, STL- und STEP-Dateien im Ordner samt Unterordnern.
func scan(folder string) []File {
	var files []File
	if folder == "" {
		return files
	}
	_ = filepath.WalkDir(folder, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil // nicht lesbare Ordner überspringen
		}
		name := d.Name()
		if fileType(name) == typeAll || strings.HasPrefix(name, "._") {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		sub, _ := filepath.Rel(folder, filepath.Dir(p))
		if sub == "." {
			sub = ""
		}
		files = append(files, File{p, name, sub, info.Size(), info.ModTime().UnixNano()})
		return nil
	})
	sort.Slice(files, func(i, j int) bool { return strings.ToLower(files[i].Name) < strings.ToLower(files[j].Name) })
	return files
}

// preview liest das eingebettete Vorschaubild; nil, wenn keines lesbar ist.
func preview(file string) image.Image {
	z, err := zip.OpenReader(file)
	if err != nil {
		return nil
	}
	defer z.Close()
	entries := map[string]*zip.File{}
	var meta []string
	for _, f := range z.File {
		n := strings.ToLower(f.Name)
		entries[n] = f
		if strings.HasPrefix(n, "metadata/") && (strings.HasSuffix(n, ".png") || strings.HasSuffix(n, ".jpg") || strings.HasSuffix(n, ".jpeg")) {
			meta = append(meta, n)
		}
	}
	candidates := []string{"metadata/plate_1.png", "auxiliaries/.thumbnails/thumbnail_middle.png"}
	if data := readEntry(entries["_rels/.rels"]); data != nil {
		var rels struct {
			R []struct {
				Type   string `xml:"Type,attr"`
				Target string `xml:"Target,attr"`
			} `xml:"Relationship"`
		}
		if xml.Unmarshal(data, &rels) == nil {
			for _, r := range rels.R {
				if strings.HasSuffix(r.Type, "/thumbnail") {
					candidates = append(candidates, strings.ToLower(strings.TrimPrefix(path.Clean(r.Target), "/")))
				}
			}
		}
	}
	sort.Strings(meta)
	candidates = append(append(candidates, "metadata/thumbnail.png"), meta...)
	for _, name := range candidates {
		data := readEntry(entries[name])
		if data == nil {
			continue
		}
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 4096 || cfg.Height > 4096 {
			continue
		}
		if img, _, err := image.Decode(bytes.NewReader(data)); err == nil {
			return img
		}
	}
	return nil
}

func readEntry(f *zip.File) []byte {
	const limit = 10 << 20
	if f == nil || f.UncompressedSize64 > limit {
		return nil
	}
	r, err := f.Open()
	if err != nil {
		return nil
	}
	defer r.Close()
	data, err := io.ReadAll(io.LimitReader(r, limit))
	if err != nil {
		return nil
	}
	return data
}

// render skaliert das Bild seitenrichtig auf ein weißes Quadrat (BGRA, von oben nach unten).
func render(img image.Image, size int, bg uint32) []byte {
	br, bgr, bb := uint64(bg>>16&255)*0x101, uint64(bg>>8&255)*0x101, uint64(bg&255)*0x101
	out := bytes.Repeat([]byte{byte(bg), byte(bg >> 8), byte(bg >> 16), 255}, size*size)
	b := img.Bounds()
	w, h := size, size
	if b.Dx() > b.Dy() {
		h = max(1, size*b.Dy()/b.Dx())
	} else {
		w = max(1, size*b.Dx()/b.Dy())
	}
	ox, oy := (size-w)/2, (size-h)/2
	for y := 0; y < h; y++ {
		y0 := b.Min.Y + y*b.Dy()/h
		y1 := max(y0+1, b.Min.Y+(y+1)*b.Dy()/h)
		for x := 0; x < w; x++ {
			x0 := b.Min.X + x*b.Dx()/w
			x1 := max(x0+1, b.Min.X+(x+1)*b.Dx()/w)
			var r, g, bl, a, n uint64
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					cr, cg, cb, ca := img.At(sx, sy).RGBA()
					r, g, bl, a, n = r+uint64(cr), g+uint64(cg), bl+uint64(cb), a+uint64(ca), n+1
				}
			}
			white := 0xffff - a/n
			i := ((oy+y)*size + ox + x) * 4
			out[i], out[i+1], out[i+2] = byte((bl/n+bb*white/0xffff)>>8), byte((g/n+bgr*white/0xffff)>>8), byte((r/n+br*white/0xffff)>>8)
		}
	}
	return out
}

// stem liefert den Dateinamen ohne Endung.
func stem(name string) string { return name[:len(name)-len(filepath.Ext(name))] }

// renameFile benennt die Datei um. Die vorhandene Endung bleibt immer erhalten
// und eine andere Datei wird nie überschrieben.
func renameFile(old, newStem string) (string, error) {
	ext := filepath.Ext(old)
	newStem = strings.TrimSpace(newStem)
	for ext != "" && strings.HasSuffix(strings.ToLower(newStem), strings.ToLower(ext)) {
		newStem = strings.TrimSpace(newStem[:len(newStem)-len(ext)])
	}
	if err := validName(newStem); err != nil {
		return old, err
	}
	return moveTo(old, filepath.Join(filepath.Dir(old), newStem+ext))
}

// renameFolder benennt einen Ordner um, ohne etwas zu überschreiben.
func renameFolder(old, newName string) (string, error) {
	newName = strings.TrimSpace(newName)
	if err := validName(newName); err != nil {
		return old, err
	}
	return moveTo(old, filepath.Join(filepath.Dir(old), newName))
}

func validName(name string) error {
	if name == "" || strings.HasPrefix(name, ".") || strings.HasSuffix(name, ".") {
		return errors.New("Der Name darf nicht leer sein und nicht mit einem Punkt beginnen oder enden.")
	}
	if strings.ContainsAny(name, `<>:"/\|?*`) || strings.IndexFunc(name, func(r rune) bool { return r < 32 }) >= 0 {
		return errors.New(`Diese Zeichen sind nicht erlaubt: < > : " / \ | ? *`)
	}
	base, _, _ := strings.Cut(strings.ToUpper(name), ".")
	base = strings.TrimSpace(base)
	if base == "CON" || base == "PRN" || base == "AUX" || base == "NUL" ||
		(len(base) == 4 && (base[:3] == "COM" || base[:3] == "LPT") && base[3] >= '0' && base[3] <= '9') {
		return errors.New("Dieser Name ist von Windows reserviert.")
	}
	return nil
}

func moveTo(old, target string) (string, error) {
	if target == old {
		return old, nil
	}
	source, err := os.Stat(old)
	if err != nil {
		return old, errors.New("Das gibt es nicht mehr. Bitte auf „Aktualisieren“ klicken.")
	}
	// Nur Groß-/Kleinschreibung geändert: dann ist das Ziel dasselbe.
	if other, err := os.Lstat(target); err == nil && !os.SameFile(source, other) {
		return old, errors.New("Diesen Namen gibt es schon.")
	}
	if err := os.Rename(old, target); err != nil {
		return old, fmt.Errorf("Das ging nicht. Ist noch eine Datei geöffnet? (%w)", err)
	}
	return target, nil
}

// inFolder prüft, ob sub der Ordner selbst ist oder darin liegt ("" = alle).
func inFolder(sub, selected string) bool {
	return selected == "" || sub == selected || strings.HasPrefix(sub, selected+string(filepath.Separator))
}

// shrink verkleinert ein Bild auf höchstens size Pixel Kantenlänge (mit Transparenz).
func shrink(img image.Image, size int) image.Image {
	b := img.Bounds()
	longest := max(b.Dx(), b.Dy())
	if longest <= size {
		return img
	}
	w, h := max(1, b.Dx()*size/longest), max(1, b.Dy()*size/longest)
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			out.Set(x, y, img.At(b.Min.X+x*b.Dx()/w, b.Min.Y+y*b.Dy()/h))
		}
	}
	return out
}
