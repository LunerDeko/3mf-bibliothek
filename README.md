# 3D-Druck Bibliothek

Windows-Programm, das 3MF- und STL-Dateien mit Vorschau anzeigt und im Slicer öffnet.

`update/` enthält die Version, die das Programm über „Nach Update suchen“ lädt.

## 3MF aus STL erstellen
Drucker unter Einstellungen → Drucker anlegen, dann „3MF Datei erstellen“, STL-Vorschauen anklicken und
„Erstellen“. Eigene Platten: Bambu Studio/OrcaSlicer bis 36, PrusaSlicer bis 9.

Bambu Studio und OrcaSlicer zeigen mehrere Platten nur, wenn die 3MF Projekteinstellungen enthält.
Dafür fragt das Programm je Drucker einmal nach einem im Slicer gespeicherten Projekt (Drucker neu
anlegen, um eine andere Vorlage zu wählen). Geprüft mit OrcaSlicer 2.3.0 (Kommandozeile, 3 und 10
Platten); Bambu Studio und PrusaSlicer sind noch ungetestet.
Ist Bambu Studio der Standard-Slicer, sind Drucker ohne Bambu-Studio-Profil dunkel und nicht wählbar.

## Filament-Bibliothek
Oben zwischen „Modelle“ und „Filament“ wechseln. Rollen per Formular anlegen oder per Barcode einbuchen (ein
USB-Scanner tippt die Nummer und drückt Enter): bekannter Barcode zählt eins hoch, unbekannter öffnet das
Formular. Der Bestand liegt in `filament.json` neben der `config.json`.

Unter jedem Material stehen die Sorten (PLA: Basic, Matte; PETG: Basic, Matte, HF) als eigene Filter.
Im Formular wählt man unter „Farbe“ erst die Sorte, dann die Farbe; das Feld „Sorte“ zeigt nur an.
„Zurücksetzen“ im Formular stellt den Stand beim Öffnen wieder her.
Jede angebrochene Spule (Rest unter Spulengewicht) steht einzeln, volle gleiche werden gezählt. „Importieren“
liest eine Datei im Format von `filament.json` (hinzufügen oder ersetzen).

Ein Klick auf eine 3MF-Kachel zeigt ihre Farben mit Bestand (aus `slice_info.config`, sonst aus
`project_settings.config`), mit Sorte aus dem Filament-Profil: gesucht wird zuerst in derselben Sorte, sonst steht „≈ in Basic: …“. Unter Einstellungen → Filament lässt sich der „Farbvergleich wie das Auge“ (CIELAB) einschalten: Grau wird dann nur durch Grau ersetzt. Ähnliche Farben stehen in Gelb; „Ähnlich anwenden“ speichert eine Kopie „Name (angepasst).3mf“ mit den Farben aus dem Bestand (das Original und das Vorschaubild bleiben, wie sie sind). Bei anderer Sorte und Bambu-Spulen kommt auch das Filament-Profil mit, gelesen aus der Bambu-Studio-Installation; fehlt es, wird nur die Farbe getauscht (mit Hinweis). Sie erscheint unten in der linken Seitenleiste (Standard), als Seitenleiste rechts oder neben der Kachel (Einstellungen → Filament). Unten links verschiebt sich das Raster nicht. Das Vorschaubild über den Farben ist abschaltbar. Mischfarben aus Bambu Studio („Color Mixing“) stehen eingeklappt unter den echten Farben, mit ihren Anteilen, und zählen nicht als fehlend. Ein zweiter Klick auf das Modell oder das X schließt die Anzeige;
bei vielen Farben scrollt das Mausrad durch die Liste. Dort lässt sich
auch die Warnung bei knappem Bestand einschalten:
„wird knapp“ heißt, eine Farbe hat zusammen höchstens 1000 g (einstellbar). Gelbes „angebrochen“ heißt,
von der Farbe ist keine volle Rolle mehr da. Herstellerfarben: `filament_colors.go` (Marswork nur geschätzt).

## Drucker, Lager und „Gedruckt“
Lagerorte sind **Drucker** oder **Lager** (Kisten). In der Seitenleiste lassen sich beide wie Ordner aufklappen; „…“ oder
Rechtsklick öffnet die Einstellungen, „Orte bearbeiten …“ legt neue an. Ein Drucker hat Einheiten mit 1–9, 12 oder 16
Plätzen; Viererblöcke wahlweise 1×4 oder 2×2, 7 und 9 versetzt in einem Block. Ein Klick auf einen Drucker zeigt die
Plätze grafisch (`printer.go`, `printer_windows.go`): Drucker nebeneinander, Einheiten paarweise untereinander. Klick auf
einen leeren Platz öffnet den Bestand als Farbkacheln (`slotpick_windows.go`), Klick auf einen belegten ein Menü. Rollen
lassen sich auf andere Plätze ziehen. Was dort lag, wandert dorthin, wo die neue herkommt. Rechtsklick auf eine Einheit
verschiebt sie zu einem anderen Drucker. Orte mit „AMS…“ gelten ohne eigene Einstellung als Drucker. Die Einstellungen pflegt der PC. Die Handy-App zeigt dieselbe Ansicht (`PrinterView.java`, `Boards.java`):
antippen belegt, gedrückt halten und ziehen tauscht. Einheiten legt man nur am PC an.

Bei geslict gespeicherten 3MF-Dateien zieht „Gedruckt …“ die Gramm aus `slice_info.config` vom Bestand ab (Stützen,
Prime Tower und Spülmaterial sind enthalten), bei „Fehldruck: Ja“ die eingetippten: zuerst aus den Druckern, dann aus dem
Lager, darin erst Angebrochenes; reicht eine Spule nicht, geht es mit derselben Farbe weiter. „Rückgängig“ ist möglich
(`used.go`).

## Farben einstellen
Unter Einstellungen → Farben stehen die Kategorien Oberfläche, Bedienung, Dateien, Filament-Hinweise, API und Slicer
in zwei Spalten (die beiden nebeneinander klappen gemeinsam auf; jede auch einzeln in der Leiste links). Neue Farben gehören in `colorCategories` (colorgroups.go).

## Restbalken und Bedarf
Vier Stufen nach Gramm auf der Spule (Vorgabe: grün ab 750, gelb ab 400, orange ab 150, darunter rot), einstellbar
unter Einstellungen → Filament, die Farben unter Farben → Filament-Hinweise. Beim Farbabgleich steht die benötigte
Menge aus den geslicten Platten; reicht der Bestand nicht, steht „zu wenig“ dabei.

## Geslicte Dateien (GCODE)
`X.3mf` teilt sich mit `X_Plattenname.gcode.3mf`, `X_plate_2.gcode.3mf` und `X.gcode.3mf` aus demselben Ordner
eine Kachel (zweites Schild „GCODE“, Filter „GCODE“).
Umbenennen, Verschieben und Löschen gelten für alle; die Endungen bleiben beim Umbenennen fest.
„Gedruckt …“ nimmt die Gramm aus der GCODE-Datei, das Rechtsklick-Menü öffnet sie im Slicer.

## Farbschemas
Einstellungen → Farben: „Modern“ (Standard) und „Klassisch“ sind fest, mit „Farbschema speichern“ kommen eigene dazu.
Wer vorher Farben angepasst hatte, findet sie als „Meine Farben“.

Farben ändert man per Hexcode direkt in der Zeile oder im eigenen Farbwähler (Klick auf die Zeile).
Der Farbwähler zeigt jede Änderung sofort in der Anwendung; „Abbrechen“ bzw. Esc stellt die alte Farbe wieder her.

„Farben aus Bild“ übernimmt die Farben eines Bildschirmfotos (Bild wählen, ins Einstellungsfenster ziehen oder Strg+V).
Was das Bild nicht hergibt, wird ergänzt und mit „ergänzt“ markiert; „Verwerfen“ stellt den alten Stand her.

In der Seitenleiste ist immer nur ein Ordnerzweig aufgeklappt.

## Textfelder
Rechtsklick öffnet ein eigenes Menü (Rückgängig, Ausschneiden, Kopieren, Einfügen, Löschen, Alles auswählen) statt des
Windows-Menüs (`editmenu_windows.go`).

## Löschen
„Mehrere auswählen“ kreuzt Dateien an („Alle auswählen“: alles, was gerade angezeigt wird). Ordner löscht man
per Rechtsklick in der Seitenleiste. Beides fragt vorher nach und nutzt den Papierkorb, sofern das Laufwerk einen hat.

## Regeln für die Oberfläche
- Neue Elemente sehen so aus wie die Anwendung (eigene Fenster, Farben des Schemas, Rundungen), keine Windows-Meldungen.
- Nur Allgemeines (z. B. „Einstellungen“) steht in der Kopfleiste. Was zu einem Bereich gehört („Filament hinzufügen“,
  „Aktualisieren“), liegt in diesem Bereich.
- Nie Signaltöne: Meldungen über `alert`/`confirm`, Nachrichtenschleifen rufen `silent`, Fensterprozeduren `quiet` auf.

## N3D-Ansicht filtern
Zwischen Sortierung und Suche: „Alle / Split / MC / AMS / MakerWorld“. Gezeigt werden nur Designs mit diesem Profil
und auf den Kacheln nur dessen Knopf.

## Versionsnummern
Angezeigt wird 2.Y.Z (Y: Stand im Main-Branch, Z: Beta). Intern und in den Update-Dateien bleibt
`version` = 19 + Y und `beta` = Z (13 bis 18 waren 1.0 bis 1.5). Dateinamen dürfen keine Punkte
enthalten: `3MF-Bibliothek-2-0-0.exe`.

## Beta veröffentlichen
Im Beta-Branch mit `-X main.version=N -X main.beta=K` bauen und die EXE samt `update/beta.json`
(wie `latest.json`, zusätzlich `"beta": K`) auf `main` legen. Nur wer in den Einstellungen
„Beta-Updates“ anhakt, bekommt sie angeboten.


## Neue Version veröffentlichen
1. Bauen: `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui -s -w -X main.version=N" -o update/3MF-Bibliothek-2-Y-Z.exe .`
2. `update/latest.json` mit Version, Dateiname, SHA-256 und Hinweistext aktualisieren.
3. Alte EXE löschen, committen und pushen.

## Handy-App (Android)
`android/` ist eine zweite, kleine App nur für das Filament (als einzige Bibliothek Googles Barcode-Scanner). Der Bestand ist
dieselbe `filament.json` (Importieren/Exportieren oder WLAN-Abgleich). Die Regeln stehen in `Stock.java` wie in `filament.go`, die
Farben kommen aus `filament_colors.go` (`UPDATE_ASSETS=1 go test -run AndroidColors`).

- **Etikett:** Bei unbekanntem Barcode kann man das Karton-Etikett fotografieren. Googles Texterkennung läuft auf dem
  Gerät, `LabelParser.java` füllt Sorte, Farbe, Gewicht und Durchmesser vor; gespeichert wird erst nach der Kontrolle.
  Das Foto wird nach dem Lesen gelöscht.
- **NFC:** liest den Chip einer Bambu-Spule, schreibt nie darauf (`BambuTag.java`, Aufbau nach dem
  [RFID-Tag-Guide](https://github.com/Bambu-Research-Group/RFID-Tag-Guide) der Community). Braucht ein Handy, das
  MIFARE Classic lesen kann. Das Fenster schließt nur über „Abbrechen“, es zeigt den Fortschritt.
- **Updates:** Beim Öffnen vergleichen PC- und Handy-App die Version und melden eine neue in einem Fenster mit
  Knopf „Update“.
- **Am Stück erfassen:** Nach dem Speichern geht es mit derselben Methode weiter, bis man abbricht.
- **Sofort hinzufügen:** Kennt die App die Farbe des NFC-Chips, geht es ohne Formular.
- **Bedienung:** Nach rechts wischen oder ☰ öffnet die Seitenleiste (Suche, Filter, Abgleich; unten Einstellungen, Update, Version). Farbschema: Klassisch, Modern oder das beim Abgleich mitgeschickte vom PC (`Theme.java`). Ein Knopf „Filament hinzufügen“ (Manuell, NFC, Barcode). Die Kopfzeile verschwindet beim
  Runterscrollen.
Neue Version: in `android/app/build.gradle` Version erhöhen, `android/notes.txt` anpassen, in den Beta-Branch
pushen. GitHub Actions baut die APK und legt sie mit `update/android.json` auf `main`.
Signiert wird mit dem GitHub-Geheimnis `ANDROID_KEYSTORE` (PKCS12 als Base64), nie mit einer Datei im Repo.

## QR-Codes der Lagerorte
Drucken: „Einstellungen → Filament → QR-Codes aller Lagerorte“ (alle) oder im Menü eines Orts (einzeln). Das Blatt
öffnet sich im Browser (Schilder 62 × 40 mm). Am Handy: Barcode der Rolle, dann den Code der Box oder des Druckers
scannen (neue Rollen); „Umlagern“: Lagerort scannen, Rolle wählen, Zielort scannen. Inhalt der Codes:
`3MF-ORT:<feste Kennung>` (`place_info.id`), Umbenennen macht ein Schild nicht ungültig. Das Handy kennt neue
Kennungen nach dem nächsten Abgleich.

## WLAN-Abgleich
Die Handy-App gleicht auf Wunsch selbst ab (Einstellungen: Aus, 1, 5, 10, 30 Minuten nach der letzten Änderung,
Vorgabe 5) und beim Verlassen der App. Nur nach dem ersten Koppeln und wenn der PC erreichbar ist.
PC: Filament-Bibliothek → „Handy-Abgleich“ (ab Beta 2.2.8). Nur eingeschaltet lauscht die App (TCP 45872, Suche über
UDP 45873). Anfragen sind mit AES-GCM verschlüsselt, der Schlüssel entsteht per PBKDF2 aus dem Kopplungscode.
Beim ersten Mal wählt man, welcher Bestand gilt; danach führt `mergeStock` in `sync.go` die Änderungen beider
Seiten gegen den letzten gemeinsamen Stand zusammen (Einträge haben dafür eine `uid`). Der Stand davor liegt als
`filament.json.vor-abgleich` (PC) bzw. `filament.json.vorher` (Handy) daneben. Am Handy übernimmt `SyncNet.java`
die Verbindung; wer das Protokoll ändert, ändert beide Seiten.

Kommt beim Abgleich etwas Neues dazu, zeigen PC und Handy es in einem Fenster (`newSpools` in `sync.go`, `gained` in
`Stock.java`). Beim ersten Abgleich, der einen ganzen Bestand übernimmt, bleibt es zu.

## Sortierung
„Zuletzt hinzugefügt“ ist auf PC und Handy voreingestellt und zeigt die Liste ohne Gruppen; die Wahl wird gespeichert.
Maßgeblich ist `added` (angelegt oder eingescannt). − und + ändern die Reihenfolge nicht. Einträge von früher haben
keinen Zeitpunkt und stehen nach ihrer Nummer darunter.

## Mehrere Filamente löschen
PC: „Mehrere auswählen“ (oder Rechtsklick auf eine Zeile); Überschrift anklicken wählt die Gruppe, Entf löscht,
Esc bricht ab. Handy: „Auswählen“ oder Eintrag lange drücken. Gelöscht wird nur, was angekreuzt und zu sehen ist;
vorher wird der Bestand als `filament.json.vor-loeschen` gesichert.

## Zurück und Vor
Daumentasten der Maus oder Alt + ←/→: zurück und vor durch Ordner, N3D und Filament, mit der gemerkten
Scrollposition. Optional (Einstellungen → Bedienung) schließt „Zurück“ zuerst Farbanzeige und Auswahl.

## Mischer
Filament-Ansicht → „Mischer“: zwei oder drei Farben (aus dem Bestand, den Bambu-Lab-Farben, als Farbcode oder
selbst gewählt) nach Prozent mischen. Das Ergebnis ist eine Schätzung mit demselben Modell wie das Color Mixing
in Bambu Studio ([filament-mixer](https://github.com/justinh-rahb/filament-mixer) von Justin Hayes, MIT, Lizenztext
in `mixmodel_data.go`). Rezepte liegen in `mischungen.json` neben dem Bestand.

Die Überschriften der Filament-Liste (Material und Sorte) lassen sich anklicken und einklappen; das bleibt
gespeichert. Beim Suchen ist alles aufgeklappt. Im Auswahlmodus klappt nur der Pfeil, die übrige Überschrift
wählt die Gruppe.
