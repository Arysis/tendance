package httpapi

import (
	"net"
	"net/http"
	"sync"
	"time"
)

const (
	essaisMax   = 10
	essaisDuree = 15 * time.Minute
)

// freinEssais limite les essais de mot de passe ratés, par adresse. En mémoire : un redémarrage
// l'efface, ce qui suffit pour un seul compte.
type freinEssais struct {
	mu     sync.Mutex
	echecs map[string][]time.Time
}

func (f *freinEssais) bloque(ip string, t time.Time) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.recents(ip, t)) >= essaisMax
}

func (f *freinEssais) echec(ip string, t time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.echecs == nil || len(f.echecs) > 10000 {
		f.echecs = map[string][]time.Time{}
	}
	f.echecs[ip] = append(f.recents(ip, t), t)
}

func (f *freinEssais) oublier(ip string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.echecs, ip)
}

func (f *freinEssais) recents(ip string, t time.Time) []time.Time {
	var res []time.Time
	for _, e := range f.echecs[ip] {
		if t.Sub(e) < essaisDuree {
			res = append(res, e)
		}
	}
	return res
}

// adresse : celle du visiteur, que le nginx du conteneur web écrit toujours dans X-Real-IP.
func adresse(r *http.Request) string {
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	hote, _, _ := net.SplitHostPort(r.RemoteAddr)
	return hote
}
