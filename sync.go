// WLAN-Abgleich mit der Handy-App: Bestände zusammenführen und verschlüsselt
// übertragen. Ohne Windows, damit alles prüfbar ist.
package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
)

const (
	syncPort     = 45872 // TCP: Abgleich
	findPort     = 45873 // UDP: das Handy sucht den PC
	findQuestion = "3MF-SUCHE1"
	findAnswer   = "3MF-HIER1"
	syncSalt     = "3mf-bibliothek-sync"
	syncRounds   = 100000
	codeLetters  = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // ohne I, O, 0, 1
)

func randomHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// newCode: 10 Zeichen, die man einmal am Handy eintippt.
func newCode() string {
	b := make([]byte, 10)
	rand.Read(b)
	for i := range b {
		b[i] = codeLetters[int(b[i])%len(codeLetters)]
	}
	return string(b)
}

func prettyCode(c string) string {
	if len(c) != 10 {
		return c
	}
	return c[:5] + "-" + c[5:]
}

// syncKey: PBKDF2-HMAC-SHA256, ein Block (32 Byte), wie in der Handy-App.
func syncKey(code string) []byte {
	mac := hmac.New(sha256.New, []byte(code))
	mac.Write([]byte(syncSalt))
	mac.Write([]byte{0, 0, 0, 1})
	u := mac.Sum(nil)
	key := slices.Clone(u)
	for range syncRounds - 1 {
		mac.Reset()
		mac.Write(u)
		u = mac.Sum(u[:0])
		for i := range key {
			key[i] ^= u[i]
		}
	}
	return key
}

func gcm(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// seal: 12 Byte Zufall und dahinter die verschlüsselten Daten.
func seal(key, plain, extra []byte) ([]byte, error) {
	a, err := gcm(key)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, a.NonceSize())
	rand.Read(nonce)
	return a.Seal(nonce, nonce, plain, extra), nil
}

func unseal(key, data, extra []byte) ([]byte, error) {
	a, err := gcm(key)
	if err != nil {
		return nil, err
	}
	n := a.NonceSize()
	if len(data) < n {
		return nil, errors.New("zu kurz")
	}
	return a.Open(nil, data[:n], data[n:], extra)
}

type syncRequest struct {
	Time  int64  `json:"time"` // Sekunden seit 1970
	Mode  string `json:"mode"` // "pc" oder "phone" beim ersten Mal, sonst "merge"
	Base  *Stock `json:"base,omitempty"`
	Stock Stock  `json:"stock"`
}

type syncResponse struct {
	Stock  Stock             `json:"stock"`
	Colors map[string]string `json:"colors,omitempty"` // Farbschema des PCs
	Bars   [3]int            `json:"bars"`             // Restbalken: ab orange, gelb, grün
}

// syncMemory: die letzte Anfrage. Kam die Antwort nicht an, schickt das Handy
// denselben alten Stand noch einmal; dann gilt sein damals gesendeter als
// Vergleich, damit nichts doppelt gebucht wird.
type syncMemory struct {
	BaseHash string `json:"base_hash,omitempty"`
	Sent     *Stock `json:"sent,omitempty"`
}

func stockHash(s Stock) string {
	data, _ := json.Marshal(s)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// ensureUIDs gibt jedem Eintrag eine eigene, bleibende Kennung.
func ensureUIDs(s *Stock) (changed bool) {
	seen := map[string]bool{}
	for i := range s.Spools {
		if u := s.Spools[i].UID; u == "" || seen[u] {
			s.Spools[i].UID = randomHex(8)
			changed = true
		}
		seen[s.Spools[i].UID] = true
	}
	return changed
}

// sameEntry vergleicht den Inhalt, nicht die laufende Nummer.
func sameEntry(a, b Spool) bool {
	codes := func(s Spool) string {
		c := slices.Clone(s.Barcodes)
		slices.Sort(c)
		return strings.Join(c, " ")
	}
	return a.Brand == b.Brand && a.Material == b.Material && a.Series == b.Series && a.Color == b.Color &&
		a.Hex == b.Hex && a.Diameter == b.Diameter && a.Weight == b.Weight && a.Rest == b.Rest &&
		a.Count == b.Count && a.Note == b.Note && a.Location == b.Location && a.Slot == b.Slot && codes(a) == codes(b)
}

func pick[T comparable](base, pc, phone T) T {
	if phone != base && pc == base {
		return phone
	}
	return pc
}

// mergeEntry: beide Seiten kennen den Eintrag. Jede Angabe gilt von dort, wo sie
// geändert wurde; bei beiden gewinnt der PC.
func mergeEntry(base, pc, phone Spool) Spool {
	out := pc
	out.Brand = pick(base.Brand, pc.Brand, phone.Brand)
	out.Material = pick(base.Material, pc.Material, phone.Material)
	out.Series = pick(base.Series, pc.Series, phone.Series)
	out.Color = pick(base.Color, pc.Color, phone.Color)
	out.Hex = pick(base.Hex, pc.Hex, phone.Hex)
	out.Diameter = pick(base.Diameter, pc.Diameter, phone.Diameter)
	out.Weight = pick(base.Weight, pc.Weight, phone.Weight)
	out.Added = max(pc.Added, phone.Added)
	out.Note = pick(base.Note, pc.Note, phone.Note)
	// Ort und Platz gehören zusammen.
	type at struct {
		place string
		slot  int
	}
	where := pick(at{base.Location, base.Slot}, at{pc.Location, pc.Slot}, at{phone.Location, phone.Slot})
	out.Location, out.Slot = where.place, where.slot
	out.Rest = pick(base.Rest, pc.Rest, phone.Rest)
	if pc.Rest != base.Rest && phone.Rest != base.Rest {
		out.Rest = min(pc.Rest, phone.Rest) // verbraucht ist verbraucht
	}
	out.Count = pick(base.Count, pc.Count, phone.Count)
	// Beide haben gebucht: die Änderungen addieren.
	if pc.Count != base.Count && phone.Count != base.Count && pc.Count != phone.Count {
		out.Count = max(0, min(maxCount, pc.Count+phone.Count-base.Count))
	}
	var codes []string
	for _, c := range append(slices.Clone(pc.Barcodes), phone.Barcodes...) {
		had := slices.Contains(base.Barcodes, c)
		if had && (!slices.Contains(pc.Barcodes, c) || !slices.Contains(phone.Barcodes, c)) {
			continue // auf einer Seite entfernt
		}
		if !slices.Contains(codes, c) {
			codes = append(codes, c)
		}
	}
	out.Barcodes = codes
	out.normalize()
	return out
}

// mergeStock führt PC und Handy zusammen; base ist ihr gemeinsamer alter Stand.
func mergeStock(base, pc, phone Stock) Stock {
	byUID := func(s Stock) map[string]Spool {
		m := map[string]Spool{}
		for _, e := range s.Spools {
			if e.UID != "" {
				m[e.UID] = e
			}
		}
		return m
	}
	was, mine, theirs := byUID(base), byUID(pc), byUID(phone)
	out := Stock{Brands: slices.Clone(pc.Brands), Places: slices.Clone(pc.Places), PlaceInfo: maps.Clone(pc.PlaceInfo)} // Orte pflegt der PC
	for _, b := range phone.Brands {
		if !containsFold(out.brands(), b) {
			out.Brands = append(out.Brands, b)
		}
	}
	for _, e := range pc.Spools {
		old, known := was[e.UID]
		other, there := theirs[e.UID]
		switch {
		case known && there:
			e = mergeEntry(old, e, other)
		case known && sameEntry(old, e):
			continue // am Handy gelöscht
		}
		out.Spools = append(out.Spools, e)
	}
	// Barcodes, die das Handy neu zugeordnet hat, gehören nur noch dorthin.
	for _, e := range phone.Spools {
		for _, c := range e.Barcodes {
			if slices.Contains(was[e.UID].Barcodes, c) {
				continue
			}
			for i := range out.Spools {
				if out.Spools[i].UID != e.UID {
					out.Spools[i].Barcodes = slices.DeleteFunc(slices.Clone(out.Spools[i].Barcodes), func(x string) bool { return x == c })
				}
			}
		}
	}
	// Neu vom Handy, oder am PC gelöscht und am Handy trotzdem geändert.
	for _, e := range phone.Spools {
		if _, there := mine[e.UID]; there && e.UID != "" {
			continue
		}
		if old, known := was[e.UID]; known && sameEntry(old, e) {
			continue
		}
		uid := e.UID
		e.ID = 0
		id := out.put(e)
		// put zählt gleiche volle Rollen zusammen; dann bleibt die alte Kennung.
		if i := out.index(id); i >= 0 && out.Spools[i].UID == "" {
			out.Spools[i].UID = uid
		}
	}
	out.tidy()
	ensureUIDs(&out)
	return out
}

// newSpools: was zwischen zwei Ständen dazugekommen ist, mit der Zahl der neuen
// Rollen. Umbenanntes oder eine Rolle, die nur angebrochen wurde, zählt nicht.
func newSpools(before, after Stock) (out []Spool) {
	was := map[string]int{}
	for _, e := range before.Spools {
		was[e.UID] = e.Count
	}
	for _, e := range after.Spools {
		if e.Count -= was[e.UID]; e.Count > 0 {
			out = addNew(out, e)
		}
	}
	for i := range out {
		out[i].Count = min(out[i].Count, rollsOf(after.Spools, out[i])-rollsOf(before.Spools, out[i]))
	}
	return slices.DeleteFunc(out, func(e Spool) bool { return e.Count <= 0 })
}

// addNew zählt gleiche Farben zusammen.
func addNew(list []Spool, e Spool) []Spool {
	for i := range list {
		if sameColorSpool(list[i], e) {
			list[i].Count += e.Count
			return list
		}
	}
	return append(list, e)
}

// adoptPhone: beim ersten Abgleich gilt der Stand vom Handy.
func adoptPhone(phone Stock) Stock {
	out := Stock{Brands: slices.Clone(phone.Brands), Spools: slices.Clone(phone.Spools)}
	for i := range out.Spools {
		out.Spools[i].normalize()
		out.Spools[i].ID = i + 1
	}
	ensureUIDs(&out)
	return out
}

// applySync liefert den neuen gemeinsamen Stand.
func applySync(pc Stock, req syncRequest, memory *syncMemory) (Stock, error) {
	ensureUIDs(&pc)
	for i := range req.Stock.Spools {
		req.Stock.Spools[i].normalize()
	}
	switch req.Mode {
	case "pc":
		*memory = syncMemory{}
		return pc, nil
	case "phone":
		*memory = syncMemory{}
		out := adoptPhone(req.Stock)
		out.Places, out.PlaceInfo = slices.Clone(pc.Places), maps.Clone(pc.PlaceInfo)
		return out, nil
	case "merge":
		if req.Base == nil {
			return pc, errors.New("ohne Vergleichsstand")
		}
		hash, base := stockHash(*req.Base), *req.Base
		if memory.Sent != nil && memory.BaseHash == hash {
			base = *memory.Sent
		}
		sent := req.Stock
		*memory = syncMemory{BaseHash: hash, Sent: &sent}
		return mergeStock(base, pc, req.Stock), nil
	}
	return pc, errors.New("unbekannte Art: " + req.Mode)
}
