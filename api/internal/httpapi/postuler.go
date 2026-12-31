package httpapi

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/arysis/tendance/api/internal/store"
)

// --- Postuler : agences et missions repérées ---

// Les codes acceptés, dans l'ordre d'affichage. Les noms sont dans web/src/libelles.js.
var (
	typesPiste   = []string{"agence", "mission", "autre"}
	statutsPiste = []string{"a_contacter", "a_surveiller", "contactee", "relancee", "repondu", "obtenue", "refus", "ecartee"}
)

// saisiePiste sert à l'ajout et à la modification : seuls les champs donnés changent.
type saisiePiste struct {
	Nom       *string  `json:"nom,omitempty" jsonschema:"nom de l'agence ou titre de la mission, 160 caractères au plus. Obligatoire à l'ajout"`
	Type      *string  `json:"type,omitempty" jsonschema:"agence, mission ou autre. Obligatoire à l'ajout"`
	Ville     *string  `json:"ville,omitempty" jsonschema:"ville, ou « distance »"`
	Note      *float64 `json:"note,omitempty" jsonschema:"note sur 10"`
	Statut    *string  `json:"statut,omitempty" jsonschema:"a_contacter (par défaut), a_surveiller, contactee, relancee, repondu, obtenue, refus ou ecartee"`
	StatutLe  *string  `json:"statut_le,omitempty" jsonschema:"AAAA-MM-JJ : depuis quand elle a ce statut ; vide = aujourd'hui"`
	Contact   *string  `json:"contact,omitempty" jsonschema:"e-mail, adresse du formulaire ou façon de répondre"`
	Source    *string  `json:"source,omitempty" jsonschema:"adresse https de la page où la piste a été lue"`
	Raison    *string  `json:"raison,omitempty" jsonschema:"pour et contre, en une ou deux phrases"`
	Message   *string  `json:"message,omitempty" jsonschema:"brouillon du message à envoyer ; remplace tout le texte"`
	TrouveeLe *string  `json:"trouvee_le,omitempty" jsonschema:"AAAA-MM-JJ : à l'ajout seulement ; vide = aujourd'hui"`
}

// texte range un champ de texte facultatif dans dest, s'il est donné.
func texte(champ string, v *string, dest *string, max int, requis bool) error {
	if v == nil {
		if requis && *dest == "" {
			return refus("%s : à remplir", champ)
		}
		return nil
	}
	t, err := texteCourt(champ, *v, max, requis)
	if err == nil {
		*dest = t
	}
	return err
}

// choix range un code dans dest, s'il est donné et connu.
func choix(champ string, v *string, dest *string, connus []string) error {
	if v != nil {
		*dest = *v
	}
	if !slices.Contains(connus, *dest) {
		return refus("%s inconnu : « %s » (%s)", champ, *dest, strings.Join(connus, ", "))
	}
	return nil
}

func lienFacultatif(champ string, v *string, dest *string) error {
	if err := texte(champ, v, dest, 2000, false); err != nil {
		return err
	}
	return controlerLien(champ, *dest)
}

// appliquerPiste vérifie la saisie et la verse dans p, neuve ou déjà en base.
func (s *Server) appliquerPiste(p *store.Piste, m saisiePiste) error {
	avant := p.Statut
	if p.ID == 0 {
		p.Statut, p.TrouveeLe = "a_contacter", s.jour()
	}
	if m.Note != nil {
		if !(*m.Note >= 0 && *m.Note <= 10) {
			return refus("note : un nombre de 0 à 10 est attendu")
		}
		p.Note = m.Note
	}
	if err := errors.Join(
		texte("nom", m.Nom, &p.Nom, 160, true),
		choix("type", m.Type, &p.Type, typesPiste),
		texte("ville", m.Ville, &p.Ville, 80, false),
		choix("statut", m.Statut, &p.Statut, statutsPiste),
		texte("contact", m.Contact, &p.Contact, 500, false),
		lienFacultatif("source", m.Source, &p.Source),
		texte("raison", m.Raison, &p.Raison, 1000, false),
		texte("message", m.Message, &p.Message, 5000, false),
	); err != nil {
		return err
	}
	if p.Statut != avant {
		p.StatutLe = s.jour()
	}
	if err := s.datePassee("statut_le", m.StatutLe, &p.StatutLe); err != nil {
		return err
	}
	if p.ID == 0 {
		if err := s.datePassee("trouvee_le", m.TrouveeLe, &p.TrouveeLe); err != nil {
			return err
		}
	}
	return nil
}

// datePassee range une date facultative, aujourd'hui au plus tard ; vide ne change rien.
func (s *Server) datePassee(champ string, v *string, dest *string) error {
	if v == nil || strings.TrimSpace(*v) == "" {
		return nil
	}
	d, err := jourPasse(champ, strings.TrimSpace(*v), s.aujourdhui())
	if err == nil {
		*dest = d.Format(formatDate)
	}
	return err
}

func (s *Server) ajouterPiste(ctx context.Context, uid int64, m saisiePiste) (*store.Piste, error) {
	var p store.Piste
	if err := s.appliquerPiste(&p, m); err != nil {
		return nil, err
	}
	var err error
	p.ID, err = s.Store.AjouterPiste(ctx, uid, p)
	return &p, err
}

func (s *Server) modifierPiste(ctx context.Context, uid, id int64, m saisiePiste) (*store.Piste, error) {
	p, err := s.Store.Piste(ctx, uid, id)
	if err != nil {
		return nil, err
	}
	if err := s.appliquerPiste(p, m); err != nil {
		return nil, err
	}
	return p, s.Store.ModifierPiste(ctx, uid, *p)
}

// --- REST ---

func (s *Server) listPistes(w http.ResponseWriter, r *http.Request) {
	l, err := s.Store.Pistes(r.Context(), userID(r.Context()), 0)
	repondre(w, r, l, err)
}

func (s *Server) createPiste(w http.ResponseWriter, r *http.Request) {
	var m saisiePiste
	if lireJSON(w, r, &m) {
		p, err := s.ajouterPiste(r.Context(), userID(r.Context()), m)
		repondre(w, r, p, err)
	}
}

func (s *Server) putPiste(w http.ResponseWriter, r *http.Request) {
	var m saisiePiste
	if lireJSON(w, r, &m) {
		p, err := s.modifierPiste(r.Context(), userID(r.Context()), idChemin(r), m)
		repondre(w, r, p, err)
	}
}

func (s *Server) deletePiste(w http.ResponseWriter, r *http.Request) {
	if err := s.Store.SupprimerPiste(r.Context(), userID(r.Context()), idChemin(r)); err != nil {
		repondreErreur(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// repondre écrit v, ou l'erreur s'il y en a une.
func repondre(w http.ResponseWriter, r *http.Request, v any, err error) {
	if err != nil {
		repondreErreur(w, r, err)
		return
	}
	ecrireJSON(w, http.StatusOK, v)
}

// --- Outils MCP ---

type entreeListerPistes struct {
	Statut string `json:"statut,omitempty" jsonschema:"filtre facultatif : a_contacter, a_surveiller, contactee, relancee, repondu, obtenue, refus ou ecartee"`
}

type entreePistes struct {
	Pistes []saisiePiste `json:"pistes" jsonschema:"de 1 à 50 pistes. Si l'une est mal remplie, aucune n'est enregistrée"`
}

type entreeModifierPiste struct {
	ID int64 `json:"id" jsonschema:"id donné par lister_pistes"`
	saisiePiste
}

type entreePisteID struct {
	ID int64 `json:"id" jsonschema:"id donné par lister_pistes"`
}

func (s *Server) outilsPostuler(srv *mcp.Server) {
	outil(srv, &mcp.Tool{Name: "lister_pistes", Annotations: lecture("Lister les agences et missions"),
		Description: "Postuler : toutes les agences et missions déjà repérées, avec leur statut et sa date. À lire avant ajouter_pistes, pour ne rien reproposer. « a_relancer » donne les id des pistes contactées sans réponse depuis 7 jours."},
		func(ctx context.Context, uid int64, in entreeListerPistes) (any, error) {
			if in.Statut != "" {
				if err := choix("statut", nil, &in.Statut, statutsPiste); err != nil {
					return nil, err
				}
			}
			l, err := s.Store.Pistes(ctx, uid, 0)
			if err != nil {
				return nil, err
			}
			limite := s.aujourdhui().AddDate(0, 0, -joursRelance).Format(formatDate)
			relances := []int64{}
			for _, p := range l {
				if p.Statut == "contactee" && p.StatutLe <= limite {
					relances = append(relances, p.ID)
				}
			}
			if in.Statut != "" {
				l = slices.DeleteFunc(l, func(p store.Piste) bool { return p.Statut != in.Statut })
			}
			return map[string]any{"aujourdhui": s.jour(), "pistes": l, "a_relancer": relances}, nil
		})

	outil(srv, &mcp.Tool{Name: "ajouter_pistes", Annotations: ecriture("Ajouter des agences ou missions", false),
		Description: "Postuler : enregistre des agences ou missions. Celles dont le nom est déjà dans la liste ne changent pas et sont données dans « deja_presentes » ; pour les changer, utilise modifier_piste."},
		func(ctx context.Context, uid int64, in entreePistes) (any, error) {
			if len(in.Pistes) == 0 || len(in.Pistes) > 50 {
				return nil, refus("de 1 à 50 pistes à la fois")
			}
			for i, m := range in.Pistes {
				if err := s.appliquerPiste(&store.Piste{}, m); err != nil {
					return nil, refus("piste n° %d : %s. Rien n'a été enregistré", i+1, err)
				}
			}
			ajoutees, deja := []map[string]any{}, []string{}
			for _, m := range in.Pistes {
				p, err := s.ajouterPiste(ctx, uid, m)
				var pris store.ErrDeja
				if errors.As(err, &pris) {
					deja = append(deja, pris.Nom)
					continue
				}
				if err != nil {
					return nil, err
				}
				ajoutees = append(ajoutees, map[string]any{"id": p.ID, "nom": p.Nom})
			}
			return map[string]any{"aujourdhui": s.jour(), "ajoutees": ajoutees, "deja_presentes": deja}, nil
		})

	outil(srv, &mcp.Tool{Name: "modifier_piste", Annotations: ecriture("Modifier une agence ou mission", false),
		Description: "Postuler : change le statut, le message ou un autre champ d'une piste. Seuls les champs donnés changent. Quand la personne dit « X envoyé », passe la piste en « contactee »."},
		func(ctx context.Context, uid int64, in entreeModifierPiste) (any, error) {
			p, err := s.modifierPiste(ctx, uid, in.ID, in.saisiePiste)
			return p, introuvable(err, "piste", in.ID)
		})

	outil(srv, &mcp.Tool{Name: "supprimer_piste", Annotations: ecriture("Supprimer une agence ou mission", true),
		Description: "Postuler : supprime définitivement une piste. Pour ne plus la proposer, passe-la plutôt en « ecartee ». Demande confirmation à la personne avant."},
		func(ctx context.Context, uid int64, in entreePisteID) (any, error) {
			return map[string]any{"supprime": true, "id": in.ID}, introuvable(s.Store.SupprimerPiste(ctx, uid, in.ID), "piste", in.ID)
		})
}

// introuvable remplace ErrNotFound par un message que Claude comprend.
func introuvable(err error, quoi string, id int64) error {
	if errors.Is(err, store.ErrNotFound) {
		return refus("%s introuvable : %d", quoi, id)
	}
	return err
}
