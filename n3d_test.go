package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestN3D(t *testing.T) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	z.Create("3D/3dmodel.model")
	z.Close()
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/file" {
			if r.Header.Get("Authorization") != "" {
				t.Error("Key an Download-Link geschickt")
			}
			w.Write(buf.Bytes())
			return
		}
		if r.Header.Get("Authorization") != "Bearer k" {
			w.WriteHeader(401)
			return
		}
		switch {
		case r.URL.Path == "/me":
			fmt.Fprint(w, `{"display_name":"T","tier":"casual","key":{"downloads_enabled":true},"usage":{"requests_this_month":3,"monthly_request_limit":100}}`)
		case r.URL.Path == "/designs":
			fmt.Fprintf(w, `{"data":[{"slug":"p%s","title":"x","sprite_png_url":null}],"pagination":{"has_next":%v}}`, r.URL.Query().Get("page"), r.URL.Query().Get("page") == "1")
		case strings.HasSuffix(r.URL.Path, "/mw/download"):
			w.WriteHeader(404)
			fmt.Fprint(w, `{"error":"x","code":"hosted_on_makerworld","maker_world_url":"https://makerworld.com/en/models/1"}`)
		case strings.HasSuffix(r.URL.Path, "/download"):
			fmt.Fprintf(w, `{"download_url":"%s/file"}`, srv.URL)
		}
	}))
	defer srv.Close()
	oldBase, oldAllowed := n3dBase, allowedURL
	defer func() { n3dBase, allowedURL = oldBase, oldAllowed }()
	if allowedURL("http://www.n3dmelbourne.com/x") || allowedURL("https://boese.de/x") || !allowedURL("https://www.n3dmelbourne.com/api/download/a") {
		t.Fatal("Adressprüfung")
	}
	n3dBase, allowedURL = srv.URL, func(s string) bool { return strings.HasPrefix(s, srv.URL) }
	a, err := account("k")
	if err != nil || a.Usage.Month != 3 || *a.Usage.Limit != 100 || !a.Key.Downloads {
		t.Fatal(a, err)
	}
	if _, err := account("falsch"); err == nil {
		t.Fatal("401")
	}
	d, n, err := catalog("k")
	if err != nil || n != 2 || len(d) != 2 || d[1].Slug != "p2" {
		t.Fatal(d, n, err)
	}
	dir := filepath.Join(t.TempDir(), "N3D")
	if err := download("k", "0025-pikachu", "Pikachu - AMS Profile", "ams", dir); err != nil {
		t.Fatal(err)
	}
	if download("k", "0025-pikachu", "Pikachu - AMS Profile", "ams", dir) == nil {
		t.Fatal("überschrieben")
	}
	var ext *externalError
	if err := download("k", "mw", "x", "ams", dir); !errors.As(err, &ext) || ext.URL != "https://makerworld.com/en/models/1" {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 || entries[0].Name() != "0025-pikachu-ams.3mf" {
		t.Fatal(entries)
	}
}
