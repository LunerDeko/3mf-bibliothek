// WLAN-Abgleich: der PC wartet auf die Handy-App. Nur eingeschaltet, wenn ein
// Kopplungscode vorhanden ist; ohne den passenden Code geht nichts.
package main

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"sync"
	"time"
)

var errBusy = errors.New("am PC ist gerade ein Fenster offen")

type syncServer struct {
	web   *http.Server
	find  *net.UDPConn
	mu    sync.Mutex
	seen  map[string]time.Time // schon benutzte Anfragen
	key   []byte
	apply func(syncRequest) (Stock, error)
}

// handle prüft, entschlüsselt und beantwortet eine Anfrage.
func (s *syncServer) handle(w http.ResponseWriter, r *http.Request) {
	if ip, _, err := net.SplitHostPort(r.RemoteAddr); err != nil || !local(net.ParseIP(ip)) {
		http.Error(w, "nur im Heimnetz", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "nur POST", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8<<20))
	if err != nil {
		http.Error(w, "zu groß", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock() // immer nur ein Abgleich
	plain, err := unseal(s.key, body, []byte("anfrage"))
	if err != nil {
		http.Error(w, "falscher Code", http.StatusForbidden)
		return
	}
	var req syncRequest
	if json.Unmarshal(plain, &req) != nil {
		http.Error(w, "unlesbar", http.StatusBadRequest)
		return
	}
	now := time.Now()
	if age := now.Sub(time.Unix(req.Time, 0)); age > 10*time.Minute || age < -10*time.Minute {
		http.Error(w, "Uhrzeit von Handy und PC weichen ab", http.StatusUnauthorized)
		return
	}
	nonce := body[:12]
	for n, t := range s.seen {
		if now.Sub(t) > 20*time.Minute {
			delete(s.seen, n)
		}
	}
	if _, old := s.seen[string(nonce)]; old {
		http.Error(w, "schon benutzt", http.StatusBadRequest)
		return
	}
	s.seen[string(nonce)] = now
	stock, err := s.apply(req)
	if errors.Is(err, errBusy) {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	colors, _ := sharedColors.Load().(map[string]string)
	bars, ok := sharedBars.Load().([3]int)
	if !ok {
		bars = barSteps
	}
	data, err := json.Marshal(syncResponse{stock, colors, bars})
	if err == nil {
		data, err = seal(s.key, data, nonce) // die Antwort gehört zu dieser Anfrage
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Write(data)
}

func local(ip net.IP) bool {
	return ip != nil && (ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast())
}

func startSyncServer(code string, apply func(syncRequest) (Stock, error)) (*syncServer, error) {
	s := &syncServer{seen: map[string]time.Time{}, key: syncKey(code), apply: apply}
	l, err := net.ListenTCP("tcp4", &net.TCPAddr{Port: syncPort})
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/sync", s.handle)
	s.web = &http.Server{Handler: mux, ReadTimeout: 20 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 30 * time.Second}
	go s.web.Serve(l)
	// Antwort auf die Suche; ohne sie bleibt am Handy die Eingabe der Adresse.
	if s.find, err = net.ListenUDP("udp4", &net.UDPAddr{Port: findPort}); err == nil {
		go func(c *net.UDPConn) {
			buf := make([]byte, 64)
			for {
				n, from, err := c.ReadFromUDP(buf)
				if errors.Is(err, net.ErrClosed) {
					return
				}
				if err == nil && local(from.IP) && string(buf[:n]) == findQuestion {
					c.WriteToUDP([]byte(findAnswer), from)
				}
			}
		}(s.find)
	}
	return s, nil
}

func (s *syncServer) stop() {
	s.web.Close()
	if s.find != nil {
		s.find.Close()
	}
}

// ownAddresses: die Adressen dieses PCs im Heimnetz.
func ownAddresses() (out []string) {
	list, _ := net.InterfaceAddrs()
	for _, a := range list {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
			out = append(out, n.IP.String())
		}
	}
	return out
}
