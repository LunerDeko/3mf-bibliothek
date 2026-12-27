# 3MF Bibliothek

Windows-Programm, das 3MF- und STL-Dateien mit Vorschau anzeigt und im Slicer öffnet.

`update/` enthält die Version, die das Programm über „Nach Update suchen“ lädt.

## Beta: STL zu 3MF (Branch `beta/stl-zu-3mf`)
`beta/3MF-Bibliothek-13-beta.exe`: STL-Dateien ankreuzen, Drucker unter Einstellungen → Drucker anlegen,
„3MF erstellen“. Eigene Platten: Bambu Studio/OrcaSlicer bis 36, PrusaSlicer bis 9. Die Anordnung der
Platten ist noch in keinem Slicer getestet. „Nach Update suchen“ lädt weiterhin nur von `main`.

## Neue Version veröffentlichen
1. Bauen: `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui -s -w -X main.version=N" -o update/3MF-Bibliothek-N.exe .`
2. `update/latest.json` mit Version, Dateiname, SHA-256 und Hinweistext aktualisieren.
3. Alte EXE löschen, committen und pushen.
