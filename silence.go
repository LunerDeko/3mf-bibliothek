// Regel: Die Anwendung gibt niemals einen Signalton von sich.
package main

// beepingChar: Zeichen, bei denen ein Windows-Eingabefeld sonst piept
// (Enter, Esc, Tab und die meisten Strg-Kombinationen).
func beepingChar(c uintptr) bool {
	switch c {
	case 3, 8, 22, 24, 26: // Kopieren, Löschen, Einfügen, Ausschneiden, Rückgängig
		return false
	}
	return c < 32
}
