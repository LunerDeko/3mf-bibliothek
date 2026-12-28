package main

import (
	"fmt"
	"os"
	"os/exec"
	"time"
	"unsafe"
)

var (
	setWindowTitle = user32.NewProc("SetWindowTextW")
	updating       bool
)

// cleanupUpdate entfernt die alte Programmdatei nach einem Update.
func cleanupUpdate() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	go func() {
		for i := 0; i < 20; i++ {
			if err := os.Remove(exe + ".alt"); err == nil || os.IsNotExist(err) {
				return
			}
			time.Sleep(500 * time.Millisecond)
		}
	}()
}

// announceUpdate prüft beim Start still und zeigt das Ergebnis nur im Fenstertitel.
func announceUpdate() {
	wantBeta := config.BetaUpdates
	go func() {
		if _, back, ok, err := latestVersion(wantBeta); err == nil && ok && !back {
			run(func() {
				setWindowTitle.Call(window, uintptr(unsafe.Pointer(u("3MF Bibliothek – Update verfügbar (in den Einstellungen)"))))
			})
		}
	}()
}

func startUpdate() {
	if updating {
		return
	}
	updating = true
	wantBeta := config.BetaUpdates
	go func() {
		m, back, ok, err := latestVersion(wantBeta)
		run(func() {
			switch {
			case err != nil:
				notice("Update", err.Error())
			case !ok:
				notice("Update", fmt.Sprintf("Du hast schon die neueste Version (%s).", versionName(currentVersion(), currentBeta())))
			case busy != "":
				notice("Update", "Bitte warte, bis der N3D-Download fertig ist.")
			case confirm("Update", updateQuestion(m, back), "Installieren", "Nicht jetzt"):
				installUpdate(m)
				return
			}
			updating = false
		})
	}()
}

func updateQuestion(m Manifest, back bool) string {
	have := versionName(currentVersion(), currentBeta())
	text := fmt.Sprintf("Version %s ist verfügbar (du hast %s).\n\n%s", versionName(m.Version, m.Beta), have, m.Notes)
	if back {
		text = fmt.Sprintf("Zurück zur normalen Version %s (du hast %s)? Die Beta-Funktionen verschwinden dann.", versionName(m.Version, 0), have)
	}
	if m.Beta > 0 {
		text += "\n\nDas ist eine Testversion, sie kann Fehler enthalten."
	}
	return text + "\n\nJetzt installieren? Das Programm startet neu."
}

func installUpdate(m Manifest) {
	go func() {
		data, err := getUpdate(updateBase+m.File, 100<<20)
		if err == nil {
			err = verifyUpdate(data, m)
		}
		run(func() {
			updating = false
			var exe string
			if err == nil {
				exe, err = os.Executable()
			}
			if err == nil {
				err = replaceProgram(exe, data)
			}
			if err != nil {
				notice("Update", err.Error())
				return
			}
			if err := exec.Command(exe).Start(); err != nil {
				notice("Update", "Update installiert. Bitte starte das Programm neu.")
			}
			postQuit.Call(0)
		})
	}()
}
