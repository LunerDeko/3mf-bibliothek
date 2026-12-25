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
	go func() {
		if m, err := latestVersion(); err == nil && m.Version > currentVersion() {
			run(func() {
				setWindowTitle.Call(window, uintptr(unsafe.Pointer(u("3MF Bibliothek – Update verfügbar (Einstellungen → Allgemein)"))))
			})
		}
	}()
}

func startUpdate() {
	if updating {
		return
	}
	updating = true
	go func() {
		m, err := latestVersion()
		run(func() {
			switch {
			case err != nil:
				alert(err.Error())
			case m.Version <= currentVersion():
				alert(fmt.Sprintf("Du hast schon die neueste Version (%d).", currentVersion()))
			case busy != "":
				alert("Bitte warte, bis der N3D-Download fertig ist.")
			case ask("Update", fmt.Sprintf("Version %d ist verfügbar (du hast %d).\n\n%s\n\nJetzt installieren? Das Programm startet neu.", m.Version, currentVersion(), m.Notes), 0x4) == 6:
				installUpdate(m)
				return
			}
			updating = false
		})
	}()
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
				alert(err.Error())
				return
			}
			if err := exec.Command(exe).Start(); err != nil {
				alert("Update installiert. Bitte starte das Programm neu.")
			}
			postQuit.Call(0)
		})
	}()
}
