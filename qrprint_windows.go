// QR-Codes der Lagerorte drucken: als Blatt im Browser öffnen.
package main

import (
	"os"
	"path/filepath"
	"unsafe"
)

func printPlaceCodes(places ...string) {
	file := filepath.Join(dataDir(), "qr-codes.html")
	sheet := qrSheet(&stock, places)
	storeSpools() // die Kennungen in den Codes müssen bleiben
	if err := os.WriteFile(file, []byte(sheet), 0o600); err != nil {
		alert("Das Blatt konnte nicht angelegt werden: " + err.Error())
		return
	}
	shellExecute.Call(window, uintptr(unsafe.Pointer(u("open"))), uintptr(unsafe.Pointer(u(file))), 0, 0, 1)
}
