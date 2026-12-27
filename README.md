# 3MF Bibliothek

Windows-Programm, das 3MF- und STL-Dateien mit Vorschau anzeigt und im Slicer öffnet.

`update/` enthält die Version, die das Programm über „Nach Update suchen“ lädt.

## Beta: STL zu 3MF (Branch `beta/stl-zu-3mf`)
STL-Dateien ankreuzen, Drucker unter Einstellungen → Drucker anlegen, „3MF erstellen“. Eigene
Platten: Bambu Studio/OrcaSlicer bis 36, PrusaSlicer bis 9. Die Anordnung der Platten ist noch
in keinem Slicer getestet.

## Beta veröffentlichen
Im Beta-Branch mit `-X main.version=N -X main.beta=K` bauen und die EXE samt `update/beta.json`
(wie `latest.json`, zusätzlich `"beta": K`) auf `main` legen. Nur wer in den Einstellungen
„Beta-Updates“ anhakt, bekommt sie angeboten.


## Neue Version veröffentlichen
1. Bauen: `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui -s -w -X main.version=N" -o update/3MF-Bibliothek-N.exe .`
2. `update/latest.json` mit Version, Dateiname, SHA-256 und Hinweistext aktualisieren.
3. Alte EXE löschen, committen und pushen.
