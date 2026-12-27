package httpapi

import (
	"net/http"
	"strings"

	"github.com/arysis/tendance/api/internal/store"
)

func (s *Server) getClassement(w http.ResponseWriter, r *http.Request) {
	sujets, err := s.Store.Sujets(r.Context(), userID(r.Context()), 0)
	if err != nil {
		erreurInterne(w, r, err)
		return
	}
	ecrireJSON(w, http.StatusOK, classer(sujets, r.URL.Query().Get("categorie"), s.aujourdhui()))
}

func (s *Server) listSujets(w http.ResponseWriter, r *http.Request) {
	sujets, err := s.Store.Sujets(r.Context(), userID(r.Context()), 0)
	if err != nil {
		erreurInterne(w, r, err)
		return
	}
	res := make([]sujetJSON, len(sujets))
	for i, x := range sujets {
		res[i] = versSujetJSON(x, s.aujourdhui())
	}
	ecrireJSON(w, http.StatusOK, res)
}

func (s *Server) ecrireSujet(w http.ResponseWriter, r *http.Request, id int64) {
	x, err := s.Store.Sujet(r.Context(), userID(r.Context()), id)
	if err != nil {
		repondreErreur(w, r, err)
		return
	}
	ecrireJSON(w, http.StatusOK, versSujetJSON(*x, s.aujourdhui()))
}

func (s *Server) getSujet(w http.ResponseWriter, r *http.Request) { s.ecrireSujet(w, r, idChemin(r)) }

type modificationSujet struct {
	Nom         *string `json:"nom"`
	Categorie   *string `json:"categorie"`
	Description *string `json:"description"`
	Notes       *string `json:"notes"`
	Debut       *string `json:"debut"`
	Archive     *bool   `json:"archive"`
}

// modifier applique les champs donnés, et eux seuls.
func (s *Server) modifier(x *store.Sujet, m modificationSujet) error {
	var err error
	if m.Nom != nil {
		if x.Nom, err = texteCourt("nom", *m.Nom, 120, true); err != nil {
			return err
		}
	}
	if m.Categorie != nil {
		if err := controlerCategorie(*m.Categorie); err != nil {
			return err
		}
		x.Categorie = *m.Categorie
	}
	if m.Description != nil {
		if x.Description, err = texteCourt("description", *m.Description, 500, false); err != nil {
			return err
		}
	}
	if m.Notes != nil {
		if x.Notes, err = texteCourt("notes", *m.Notes, 5000, false); err != nil {
			return err
		}
	}
	if m.Debut != nil {
		if x.Debut, err = debutFacultatif(strings.TrimSpace(*m.Debut), s.aujourdhui()); err != nil {
			return err
		}
	}
	if m.Archive != nil {
		x.Archive = *m.Archive
	}
	return nil
}

func (s *Server) putSujet(w http.ResponseWriter, r *http.Request) {
	var m modificationSujet
	if !lireJSON(w, r, &m) {
		return
	}
	uid := userID(r.Context())
	x, err := s.Store.Sujet(r.Context(), uid, idChemin(r))
	if err == nil {
		err = s.modifier(x, m)
	}
	if err == nil {
		err = s.Store.ModifierSujet(r.Context(), uid, *x)
	}
	if err != nil {
		repondreErreur(w, r, err)
		return
	}
	s.ecrireSujet(w, r, x.ID)
}

func (s *Server) deleteSujet(w http.ResponseWriter, r *http.Request) {
	if err := s.Store.SupprimerSujet(r.Context(), userID(r.Context()), idChemin(r)); err != nil {
		repondreErreur(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) fusionnerSujet(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Vers int64 `json:"vers"`
	}
	if !lireJSON(w, r, &in) {
		return
	}
	if err := s.Store.Fusionner(r.Context(), userID(r.Context()), idChemin(r), in.Vers); err != nil {
		repondreErreur(w, r, err)
		return
	}
	s.ecrireSujet(w, r, in.Vers)
}

func (s *Server) createReleve(w http.ResponseWriter, r *http.Request) {
	var in saisieJSON
	if !lireJSON(w, r, &in) {
		return
	}
	x, err := in.controler(s.aujourdhui())
	if err != nil {
		repondreErreur(w, r, err)
		return
	}
	res, err := s.Store.AjouterReleves(r.Context(), userID(r.Context()), []store.Saisie{x})
	if err != nil {
		repondreErreur(w, r, err)
		return
	}
	s.ecrireSujet(w, r, res[0].SujetID)
}

func (s *Server) deleteReleve(w http.ResponseWriter, r *http.Request) {
	if err := s.Store.SupprimerReleve(r.Context(), userID(r.Context()), idChemin(r)); err != nil {
		repondreErreur(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
