// Das Blatt mit den Codes der Lagerorte, zum Drucken aus dem Browser. Ohne Windows, damit prüfbar.
package main

import (
	"fmt"
	"html"
	"strings"
)

// qrPrefix: so beginnt der Inhalt; die Handy-App erkennt daran einen Lagerort.
const qrPrefix = "3MF-ORT:"

// qrSVG: der Code mit dem nötigen weißen Rand.
func qrSVG(text string) string {
	code := qrCode(text)
	if code == nil {
		return ""
	}
	var path strings.Builder
	for y, row := range code {
		for x, on := range row {
			if on {
				fmt.Fprintf(&path, "M%d %dh1v1h-1z", x+4, y+4)
			}
		}
	}
	n := len(code) + 8
	return fmt.Sprintf(`<svg viewBox="0 0 %d %d" shape-rendering="crispEdges"><path d="%s"/></svg>`, n, n, path.String())
}

// qrSheet: ein Schild je Ort. Jedes ist 62 × 40 mm, damit es auch auf übliche Etiketten passt.
func qrSheet(s *Stock, places []string) string {
	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="de"><head><meta charset="utf-8"><title>QR-Codes der Lagerorte</title><style>
@page { size: A4; margin: 10mm; }
body { font-family: "Segoe UI", sans-serif; color: #000; background: #fff; margin: 0; }
p { font-size: 13px; }
@media print { p { display: none; } }
.sheet { display: flex; flex-wrap: wrap; gap: 3mm; }
.label { width: 62mm; height: 40mm; box-sizing: border-box; border: 1px dashed #999; border-radius: 2mm;
  display: flex; align-items: center; gap: 2mm; padding: 2mm; break-inside: avoid; }
svg { width: 34mm; height: 34mm; flex: none; }
.label div { font-size: 5mm; font-weight: 700; line-height: 1.2; overflow-wrap: anywhere; }
</style></head><body><p>Mit Strg+P drucken (Skalierung 100 %), dann an den gestrichelten Linien ausschneiden.</p><div class="sheet">
`)
	for _, p := range places {
		if svg := qrSVG(qrPrefix + s.placeID(p)); svg != "" {
			fmt.Fprintf(&b, "<section class=\"label\">%s<div>%s</div></section>\n", svg, html.EscapeString(p))
		}
	}
	b.WriteString("</div></body></html>\n")
	return b.String()
}
