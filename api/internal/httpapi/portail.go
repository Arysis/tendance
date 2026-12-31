package httpapi

import (
	"net/http"
	"regexp"
	"slices"

	"github.com/arysis/tendance/api/internal/store"
)

// --- Portail : l'ordre des carrés et ce qu'ils affichent ---
//
// La liste des applications est dans web/src/applications.js. L'API garde seulement l'ordre des
// codes : ajouter ou déplacer une application ne demande donc rien ici.

// joursRelance : une piste contactée sans réponse depuis ce délai est à relancer.
const joursRelance = 7

var codeApplication = regexp.MustCompile(`^[a-z0-9-]{1,30}$`)

type portailJSON struct {
	Ordre  []string            `json:"ordre"`
	Resume store.ResumePortail `json:"resume"`
}

func (s *Server) getPortail(w http.ResponseWriter, r *http.Request) {
	uid := userID(r.Context())
	var p portailJSON
	var err error
	if p.Ordre, err = s.Store.OrdrePortail(r.Context(), uid); err == nil {
		p.Resume, err = s.Store.ResumePortail(r.Context(), uid, s.jour(), joursRelance)
	}
	if err != nil {
		repondreErreur(w, r, err)
		return
	}
	ecrireJSON(w, http.StatusOK, p)
}

func (s *Server) putPortail(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Ordre []string `json:"ordre"`
	}
	if !lireJSON(w, r, &in) {
		return
	}
	uniques := slices.Compact(slices.Sorted(slices.Values(in.Ordre)))
	if len(in.Ordre) == 0 || len(in.Ordre) > 50 || len(uniques) != len(in.Ordre) ||
		slices.ContainsFunc(in.Ordre, func(c string) bool { return !codeApplication.MatchString(c) }) {
		erreur(w, http.StatusBadRequest, "ordre des applications invalide")
		return
	}
	if err := s.Store.RangerPortail(r.Context(), userID(r.Context()), in.Ordre); err != nil {
		repondreErreur(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// jour : la date du jour à Paris, au format AAAA-MM-JJ.
func (s *Server) jour() string { return s.aujourdhui().Format(formatDate) }
