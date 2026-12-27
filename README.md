# 3MF Bibliothek

Windows-Programm, das 3MF- und STL-Dateien mit Vorschau anzeigt und im Slicer öffnet.

`update/` enthält die Version, die das Programm über „Nach Update suchen“ lädt.

## Beta: STL zu 3MF (Branch `beta/stl-zu-3mf`)
Drucker unter Einstellungen → Drucker anlegen, dann „3MF Datei erstellen“, STL-Vorschauen anklicken und
„Erstellen“. Eigene Platten: Bambu Studio/OrcaSlicer bis 36, PrusaSlicer bis 9.

Bambu Studio und OrcaSlicer zeigen mehrere Platten nur, wenn die 3MF Projekteinstellungen enthält.
Dafür fragt das Programm je Drucker einmal nach einem im Slicer gespeicherten Projekt (Drucker neu
anlegen, um eine andere Vorlage zu wählen). Geprüft mit OrcaSlicer 2.3.0 (Kommandozeile, 3 und 10
Platten); Bambu Studio und PrusaSlicer sind noch ungetestet.

## Beta veröffentlichen
Im Beta-Branch mit `-X main.version=N -X main.beta=K` bauen und die EXE samt `update/beta.json`
(wie `latest.json`, zusätzlich `"beta": K`) auf `main` legen. Nur wer in den Einstellungen
„Beta-Updates“ anhakt, bekommt sie angeboten.


## Neue Version veröffentlichen
1. Bauen: `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui -s -w -X main.version=N" -o update/3MF-Bibliothek-N.exe .`
2. `update/latest.json` mit Version, Dateiname, SHA-256 und Hinweistext aktualisieren.
3. Alte EXE löschen, committen und pushen.
