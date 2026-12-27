package main

// Zugriff auf die N3D Designs API (https://www.n3dmelbourne.com/resources/docs/designs-api).
// Sparsam: Jede Anfrage mit Key zählt gegen das Limit der Mitgliedschaft.

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var n3dBase = "https://www.n3dmelbourne.com/api/v1"

// allowedURL lässt nur HTTPS-Adressen von N3D zu (im Test austauschbar).
var allowedURL = func(raw string) bool {
	p, err := url.Parse(raw)
	return err == nil && p.Scheme == "https" && (p.Host == "www.n3dmelbourne.com" || p.Host == "n3dmelbourne.com")
}

var client = &http.Client{Timeout: 3 * time.Minute}

type Design struct {
	Slug     string    `json:"slug"`
	Title    string    `json:"title"`
	Sprite   string    `json:"sprite_png_url"`
	Revision string    `json:"sprite_revision"`
	Profiles []Profile `json:"profiles"`
	Entitled bool      `json:"entitled"`
	Round    any       `json:"round"`      // Zahl, "free", "welcome-pack" oder leer
	Updated  string    `json:"updated_at"` // letzte Änderung der Dateien
}

type Account struct {
	Name string `json:"display_name"`
	Tier string `json:"tier"`
	Key  struct {
		Downloads bool `json:"downloads_enabled"`
	} `json:"key"`
	Usage struct {
		Month int  `json:"requests_this_month"`
		Limit *int `json:"monthly_request_limit"`
	} `json:"usage"`
}

func fetch(address, key string) (*http.Response, error) {
	req, err := http.NewRequest("GET", address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "3MF-Bibliothek/1.0")
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, errors.New("Keine Verbindung zu N3D. Bitte Internetverbindung prüfen.")
	}
	if res.StatusCode == 200 {
		return res, nil
	}
	defer res.Body.Close()
	var body struct {
		Error      string `json:"error"`
		MakerWorld string `json:"maker_world_url"`
		Code       string `json:"code"`
	}
	_ = json.NewDecoder(io.LimitReader(res.Body, 1<<16)).Decode(&body)
	text := map[int]string{
		401: "Der API-Key ist ungültig.",
		403: "N3D hat den Zugriff abgelehnt.",
		404: "Nicht gefunden (dieses Profil gibt es vielleicht nicht).",
		429: "Das Anfrage-Limit ist erreicht.",
		503: "Downloads sind bei N3D gerade wegen Wartung abgeschaltet.",
	}[res.StatusCode]
	if text == "" {
		text = fmt.Sprintf("N3D antwortet mit Fehler %d.", res.StatusCode)
	}
	if body.Error != "" {
		text += "\n\nMeldung von N3D: " + body.Error
	}
	if wait := res.Header.Get("Retry-After"); wait != "" {
		text += "\nNeuer Versuch in " + wait + " Sekunden möglich."
	}
	if body.MakerWorld != "" {
		text += "\nDiese Datei gibt es auf MakerWorld: " + body.MakerWorld
	}
	if body.Code == "hosted_on_makerworld" || body.Code == "file_unavailable" {
		return nil, &externalError{body.MakerWorld, text}
	}
	return nil, errors.New(text)
}

// externalError: Diese Datei lässt sich nicht direkt über die API laden.
type externalError struct{ URL, text string }

func (e *externalError) Error() string { return e.text }

func getJSON(path, key string, out any) error {
	res, err := fetch(n3dBase+path, key)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if err := json.NewDecoder(io.LimitReader(res.Body, 20<<20)).Decode(out); err != nil {
		return errors.New("Die Antwort von N3D war nicht lesbar.")
	}
	return nil
}

func account(key string) (a Account, err error) {
	err = getJSON("/me", key, &a)
	return
}

// catalog lädt alle Designs; "entitled" sagt, welche der Key herunterladen darf.
func catalog(key string) (designs []Design, requests int, err error) {
	for page := 1; page <= 20; page++ {
		var answer struct {
			Data       []Design `json:"data"`
			Pagination struct {
				Next bool `json:"has_next"`
			} `json:"pagination"`
		}
		requests++
		if err = getJSON(fmt.Sprintf("/designs?include_extras=true&include=details&limit=200&page=%d", page), key, &answer); err != nil {
			return nil, requests, err
		}
		designs = append(designs, answer.Data...)
		if !answer.Pagination.Next {
			break
		}
	}
	return
}

func fileName(slug, profile string) string {
	clean := strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*.`, r) {
			return '-'
		}
		return r
	}, slug)
	return clean + "-" + profile + ".3mf"
}

// download holt einen Einmal-Link und speichert die Datei, ohne etwas zu überschreiben.
func download(key, slug, profile, name, dir string) error {
	target := filepath.Join(dir, name)
	if _, err := os.Stat(target); err == nil {
		return errors.New("Diese Datei ist schon vorhanden.")
	}
	// Ordner vor der Anfrage anlegen, damit kein Download verschwendet wird.
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	var link struct {
		URL string `json:"download_url"`
	}
	if err := getJSON("/designs/"+url.PathEscape(slug)+"/download?profile="+url.QueryEscape(profile), key, &link); err != nil {
		return err
	}
	if !allowedURL(link.URL) {
		return errors.New("N3D hat eine unerwartete Download-Adresse geliefert.")
	}
	res, err := fetch(link.URL, "") // der Link braucht keinen Key
	if err != nil {
		return err
	}
	defer res.Body.Close()
	part, err := os.CreateTemp(dir, "download-*.part")
	if err != nil {
		return err
	}
	defer os.Remove(part.Name())
	_, err = io.Copy(part, io.LimitReader(res.Body, 500<<20))
	part.Close()
	if err != nil {
		return errors.New("Der Download wurde unterbrochen.")
	}
	z, err := zip.OpenReader(part.Name())
	if err != nil {
		return errors.New("Die geladene Datei ist keine gültige 3MF-Datei.")
	}
	z.Close()
	return os.Rename(part.Name(), target)
}

// sprite lädt das öffentliche Vorschaubild (zählt nicht gegen das Limit).
func sprite(d Design) image.Image {
	if !allowedURL(d.Sprite) {
		return nil
	}
	res, err := fetch(d.Sprite, "")
	if err != nil {
		return nil
	}
	defer res.Body.Close()
	img, _, err := image.Decode(io.LimitReader(res.Body, 20<<20))
	if err != nil {
		return nil
	}
	return img
}
