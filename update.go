// Selbst-Update: neue Version von GitHub laden, prüfen und das Programm ersetzen.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"time"
)

// version wird beim Bauen gesetzt (-ldflags "-X main.version=…").
var version = "0"

// beta ist nur bei Testversionen gesetzt (-X main.beta=1, 2, …).
var beta = "0"

const updateBase = "https://raw.githubusercontent.com/LunerDeko/3mf-bibliothek/main/update/"

type Manifest struct {
	Version int    `json:"version"`
	File    string `json:"file"`
	SHA256  string `json:"sha256"`
	Notes   string `json:"notes"`
	Beta    int    `json:"beta,omitempty"` // 0: normale Version
}

var updateFile = regexp.MustCompile(`^[A-Za-z0-9_-]+\.exe$`)

func currentVersion() int {
	n, _ := strconv.Atoi(version)
	return n
}

func currentBeta() int {
	n, _ := strconv.Atoi(beta)
	return n
}

func versionName(v, b int) string {
	// Angezeigt wird 1.Y.Z: Y = Stand im Main-Branch, Z = Beta. Intern zählt
	// weiter v (13 entspricht 1.0), damit ältere Programme Updates erkennen.
	// Ab 19 beginnt die 2: 19 ist 2.0.
	if v >= secondRelease {
		return fmt.Sprintf("2.%d.%d", v-secondRelease, b)
	}
	if v >= firstRelease {
		return fmt.Sprintf("1.%d.%d", v-firstRelease, b)
	}
	return strconv.Itoa(v)
}

const (
	firstRelease  = 13
	secondRelease = 19
)

// newer: 13 < 13 Beta 1 < 13 Beta 2 < 14.
func newer(m Manifest, v, b int) bool { return m.Version > v || (m.Version == v && m.Beta > b) }

// pickUpdate wählt, was angeboten wird. Ohne Beta-Haken führt eine laufende Beta
// auch zurück zur gleich hohen normalen Version (back).
func pickUpdate(stable Manifest, preview *Manifest, wantBeta bool, v, b int) (m Manifest, back, ok bool) {
	m = stable
	if wantBeta && preview != nil && newer(*preview, m.Version, m.Beta) {
		m = *preview
	}
	if newer(m, v, b) {
		return m, false, true
	}
	if !wantBeta && b > 0 && stable.Version >= v {
		return stable, true, true
	}
	return m, false, false
}

func getUpdate(url string, limit int64) ([]byte, error) {
	res, err := (&http.Client{Timeout: 2 * time.Minute}).Get(url)
	if err != nil {
		return nil, errors.New("Keine Verbindung zu GitHub. Bitte Internet prüfen.")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub antwortet mit Fehler %d.", res.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, errors.New("Der Download ist unvollständig oder zu groß.")
	}
	return data, nil
}

func parseManifest(data []byte) (Manifest, error) {
	var m Manifest
	if json.Unmarshal(data, &m) != nil || m.Version < 1 || !updateFile.MatchString(m.File) || len(m.SHA256) != 64 {
		return m, errors.New("Die Update-Information ist ungültig.")
	}
	return m, nil
}

func fetchManifest(name string) (Manifest, error) {
	data, err := getUpdate(updateBase+name, 1<<16)
	if err != nil {
		return Manifest{}, err
	}
	return parseManifest(data)
}

// latestVersion: beta.json fehlt, wenn es gerade keine Beta gibt.
func latestVersion(wantBeta bool) (Manifest, bool, bool, error) {
	stable, err := fetchManifest("latest.json")
	if err != nil {
		return stable, false, false, err
	}
	var preview *Manifest
	if wantBeta {
		if p, err := fetchManifest("beta.json"); err == nil {
			preview = &p
		}
	}
	m, back, ok := pickUpdate(stable, preview, wantBeta, currentVersion(), currentBeta())
	return m, back, ok, nil
}

// verifyUpdate: Prüfsumme muss passen und es muss ein Windows-Programm sein.
func verifyUpdate(data []byte, m Manifest) error {
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != m.SHA256 || !bytes.HasPrefix(data, []byte("MZ")) {
		return errors.New("Die geladene Datei ist beschädigt. Bitte in ein paar Minuten erneut versuchen.")
	}
	return nil
}

// replaceProgram tauscht die laufende Datei aus. Windows erlaubt das Umbenennen
// eines laufenden Programms, aber nicht das Überschreiben.
func replaceProgram(exe string, data []byte) error {
	fresh, old := exe+".neu", exe+".alt"
	if err := os.WriteFile(fresh, data, 0o755); err != nil {
		return errors.New("In den Programmordner kann nicht geschrieben werden. Verschiebe das Programm z. B. in deine Dokumente.")
	}
	_ = os.Remove(old)
	if err := os.Rename(exe, old); err != nil {
		_ = os.Remove(fresh)
		return errors.New("Das Programm konnte nicht ersetzt werden.")
	}
	if err := os.Rename(fresh, exe); err != nil {
		_ = os.Rename(old, exe)
		_ = os.Remove(fresh)
		return errors.New("Das Programm konnte nicht ersetzt werden.")
	}
	return nil
}
