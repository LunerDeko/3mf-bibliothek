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
	"strings"
	"time"
)

// version wird beim Bauen gesetzt (-ldflags "-X main.version=…").
var version = "0"

const updateBase = "https://raw.githubusercontent.com/LunerDeko/3mf-bibliothek/main/update/"

type Manifest struct {
	Version int    `json:"version"`
	File    string `json:"file"`
	SHA256  string `json:"sha256"`
	Notes   string `json:"notes"`
}

var updateFile = regexp.MustCompile(`^[A-Za-z0-9_-]+\.exe$`)

// beta wird nur bei Testversionen beim Bauen gesetzt (-X main.beta=Beta).
var beta string

func versionLabel() string {
	return strings.TrimSpace(fmt.Sprintf("Version %d %s", currentVersion(), beta))
}

func currentVersion() int {
	n, _ := strconv.Atoi(version)
	return n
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

func latestVersion() (Manifest, error) {
	data, err := getUpdate(updateBase+"latest.json", 1<<16)
	if err != nil {
		return Manifest{}, err
	}
	return parseManifest(data)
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
