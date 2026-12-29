// Handy-Abgleich in der Filament-Bibliothek.
package main

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

var (
	syncRunning *syncServer
	syncProblem string
	syncLast    string // Uhrzeit des letzten Abgleichs
)

func syncMemoryPath() string { return filepath.Join(filepath.Dir(configPath()), "sync_memory.json") }

func syncCode() string {
	raw, err := base64.StdEncoding.DecodeString(config.SyncCode)
	if err != nil || len(raw) == 0 {
		return ""
	}
	return string(crypt(unprotect, raw))
}

func startSync() {
	stopSync()
	code := syncCode()
	if code == "" {
		return
	}
	server, err := startSyncServer(code, applyOnUI)
	if err != nil {
		syncProblem = err.Error()
		return
	}
	syncRunning, syncProblem = server, ""
}

func stopSync() {
	if syncRunning != nil {
		syncRunning.stop()
		syncRunning = nil
	}
}

// applyOnUI läuft im Server und lässt den Bestand im Fensterthread ändern.
func applyOnUI(req syncRequest) (Stock, error) {
	type result struct {
		stock Stock
		err   error
	}
	done := make(chan result, 1)
	var claimed atomic.Bool
	run(func() {
		if !claimed.CompareAndSwap(false, true) {
			return // der Server hat schon aufgegeben
		}
		s, err := applyPhone(req)
		done <- result{s, err}
	})
	select {
	case r := <-done:
		return r.stock, r.err
	case <-time.After(10 * time.Second):
		if claimed.CompareAndSwap(false, true) {
			return Stock{}, errBusy
		}
		r := <-done
		return r.stock, r.err
	}
}

func applyPhone(req syncRequest) (Stock, error) {
	if spoolWindow != 0 { // ein offenes Formular würde das Ergebnis überschreiben
		return Stock{}, errBusy
	}
	var memory syncMemory
	if data, err := os.ReadFile(syncMemoryPath()); err == nil {
		_ = json.Unmarshal(data, &memory)
	}
	before := stock
	before.Spools = append([]Spool(nil), stock.Spools...)
	merged, err := applySync(before, req, &memory)
	if err != nil {
		return Stock{}, err
	}
	if err := saveStock(stockPath()+".vor-abgleich", stock); err != nil {
		return Stock{}, err
	}
	if err := saveStock(stockPath(), merged); err != nil {
		return Stock{}, err
	}
	stock = merged
	stockSelecting = false // die Nummern können sich geändert haben
	if data, err := json.Marshal(memory); err == nil {
		_ = os.WriteFile(syncMemoryPath(), data, 0o600)
	}
	syncLast = time.Now().Format("15:04") + " Uhr"
	stockMarked, stockMessage = 0, "✓ Mit dem Handy abgeglichen"
	refreshSpools()
	if req.Mode == "merge" { // beim ersten Abgleich wird der ganze Bestand übernommen
		run(func() { showArrivals(newSpools(before, merged)) }) // erst bekommt das Handy seine Antwort
	}
	return merged, nil
}

// syncDialog zeigt den Kopplungscode und schaltet den Abgleich ein oder aus.
func syncDialog() {
	if syncCode() == "" {
		if !confirm("Handy-Abgleich", "Der Abgleich mit der Handy-App ist aus.\n\nEingeschaltet wartet diese Anwendung im Heimnetz auf dein Handy. Zugreifen kann nur, wer den Kopplungscode kennt.\n\nFragt Windows nach der Firewall, erlaube den Zugriff für private Netzwerke.", "Einschalten", "Abbrechen") {
			return
		}
		encrypted := crypt(protect, []byte(newCode()))
		if encrypted == nil {
			alert("Der Kopplungscode konnte nicht gespeichert werden.")
			return
		}
		config.SyncCode = base64.StdEncoding.EncodeToString(encrypted)
		store()
		_ = os.Remove(syncMemoryPath())
		startSync()
	} else if syncRunning == nil {
		startSync()
	}
	address := strings.Join(ownAddresses(), " oder ")
	if address == "" {
		address = "nicht im Netzwerk"
	}
	text := "Kopplungscode:  " + prettyCode(syncCode()) + "\nAdresse dieses PCs:  " + address +
		"\n\nAm Handy auf „Abgleichen“ tippen und den Code eingeben. Beide müssen im selben WLAN sein, und diese Anwendung muss geöffnet sein."
	if syncLast != "" {
		text += "\n\nZuletzt abgeglichen: " + syncLast
	}
	if syncProblem != "" {
		text += "\n\nDer Abgleich läuft gerade nicht: " + syncProblem
	}
	if openDialog("Handy-Abgleich", text, "Fertig", "Ausschalten", "", false, false) == 2 {
		stopSync()
		config.SyncCode = ""
		store()
		_ = os.Remove(syncMemoryPath())
	}
	repaint()
}
