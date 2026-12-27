# 3MF Bibliothek

Windows-Programm, das 3MF- und STL-Dateien mit Vorschau anzeigt und im Slicer öffnet.

`update/` enthält die Version, die das Programm über „Nach Update suchen“ lädt.

## Versionsnummern
Angezeigt wird 1.Y.Z (Y: Stand im Main-Branch, Z: Beta). Intern und in den Update-Dateien bleibt
`version` = 13 + Y und `beta` = Z. Dateinamen dürfen keine Punkte enthalten: `3MF-Bibliothek-1-0-5.exe`.

## Beta veröffentlichen
Im Beta-Branch mit `-X main.version=N -X main.beta=K` bauen und die EXE samt `update/beta.json`
(wie `latest.json`, zusätzlich `"beta": K`) auf `main` legen. Nur wer in den Einstellungen
„Beta-Updates“ anhakt, bekommt sie angeboten.

## Neue Version veröffentlichen
1. Bauen: `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui -s -w -X main.version=N" -o update/3MF-Bibliothek-1-Y-Z.exe .`
2. `update/latest.json` mit Version, Dateiname, SHA-256 und Hinweistext aktualisieren.
3. Alte EXE löschen, committen und pushen.
