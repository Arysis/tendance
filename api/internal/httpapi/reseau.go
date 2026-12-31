package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/arysis/tendance/api/internal/store"
)

// --- Réseau : textes à publier sur LinkedIn, avec leur jour ---

var (
	typesPost   = []string{"activite", "projet", "actualite", "evenement"}
	statutsPost = []string{"propose", "publie", "ecarte"}
)

// saisiePost sert à l'ajout et à la modification : seuls les champs donnés changent.
type saisiePost struct {
	Sujet     *string `json:"sujet,omitempty" jsonschema:"le sujet en quelques mots, 160 caractères au plus. Obligatoire à l'ajout"`
	Type      *string `json:"type,omitempty" jsonschema:"activite, projet, actualite ou evenement. Obligatoire à l'ajout"`
	Texte     *string `json:"texte,omitempty" jsonschema:"le texte complet, prêt à copier dans LinkedIn, hashtags compris. Obligatoire à l'ajout"`
	Image     *string `json:"image,omitempty" jsonschema:"idée d'image, en une phrase"`
	Source    *string `json:"source,omitempty" jsonschema:"adresse https de la source"`
	Remarque  *string `json:"remarque,omitempty" jsonschema:"ce qu'il faut vérifier ou compléter avant de publier"`
	Jour      *string `json:"jour,omitempty" jsonschema:"AAAA-MM-JJ : jour de publication conseillé, ou vide pour aucun. Plusieurs textes le même jour sont au choix"`
	Statut    *string `json:"statut,omitempty" jsonschema:"propose (par défaut), publie ou ecarte"`
	ProposeLe *string `json:"propose_le,omitempty" jsonschema:"AAAA-MM-JJ : à l'ajout seulement ; vide = aujourd'hui"`
	PublieLe  *string `json:"publie_le,omitempty" jsonschema:"AAAA-MM-JJ : jour où il a été publié ; vide = aujourd'hui"`
}

func (s *Server) appliquerPost(p *store.Post, m saisiePost) error {
	if p.ID == 0 {
		p.Statut, p.ProposeLe = "propose", s.jour()
	}
	if err := errors.Join(
		texte("sujet", m.Sujet, &p.Sujet, 160, true),
		choix("type", m.Type, &p.Type, typesPost),
		texte("texte", m.Texte, &p.Texte, 3000, true), // la limite de LinkedIn
		texte("image", m.Image, &p.Image, 500, false),
		lienFacultatif("source", m.Source, &p.Source),
		texte("remarque", m.Remarque, &p.Remarque, 1000, false),
		choix("statut", m.Statut, &p.Statut, statutsPost),
	); err != nil {
		return err
	}
	if m.Jour != nil {
		p.Jour = strings.TrimSpace(*m.Jour)
		if p.Jour != "" {
			if _, err := time.Parse(formatDate, p.Jour); err != nil {
				return refus("jour : date attendue au format AAAA-MM-JJ")
			}
		}
	}
	if p.ID == 0 {
		if err := s.datePassee("propose_le", m.ProposeLe, &p.ProposeLe); err != nil {
			return err
		}
	}
	if p.Statut != "publie" {
		p.PublieLe = ""
		return nil
	}
	if p.PublieLe == "" {
		p.PublieLe = s.jour()
	}
	return s.datePassee("publie_le", m.PublieLe, &p.PublieLe)
}

func (s *Server) ajouterPost(ctx context.Context, uid int64, m saisiePost) (*store.Post, error) {
	var p store.Post
	if err := s.appliquerPost(&p, m); err != nil {
		return nil, err
	}
	var err error
	p.ID, err = s.Store.AjouterPost(ctx, uid, p)
	return &p, err
}

func (s *Server) modifierPost(ctx context.Context, uid, id int64, m saisiePost) (*store.Post, error) {
	p, err := s.Store.Post(ctx, uid, id)
	if err != nil {
		return nil, err
	}
	if err := s.appliquerPost(p, m); err != nil {
		return nil, err
	}
	return p, s.Store.ModifierPost(ctx, uid, *p)
}

// --- REST ---

func (s *Server) listPosts(w http.ResponseWriter, r *http.Request) {
	l, err := s.Store.Posts(r.Context(), userID(r.Context()), 0)
	repondre(w, r, l, err)
}

func (s *Server) createPost(w http.ResponseWriter, r *http.Request) {
	var m saisiePost
	if lireJSON(w, r, &m) {
		p, err := s.ajouterPost(r.Context(), userID(r.Context()), m)
		repondre(w, r, p, err)
	}
}

func (s *Server) putPost(w http.ResponseWriter, r *http.Request) {
	var m saisiePost
	if lireJSON(w, r, &m) {
		p, err := s.modifierPost(r.Context(), userID(r.Context()), idChemin(r), m)
		repondre(w, r, p, err)
	}
}

func (s *Server) deletePost(w http.ResponseWriter, r *http.Request) {
	if err := s.Store.SupprimerPost(r.Context(), userID(r.Context()), idChemin(r)); err != nil {
		repondreErreur(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Outils MCP ---

type entreePosts struct {
	Posts []saisiePost `json:"posts" jsonschema:"de 1 à 20 textes. Si l'un est mal rempli, aucun n'est enregistré"`
}

type entreeModifierPost struct {
	ID int64 `json:"id" jsonschema:"id donné par lister_posts"`
	saisiePost
}

type entreePostID struct {
	ID int64 `json:"id" jsonschema:"id donné par lister_posts"`
}

func (s *Server) outilsReseau(srv *mcp.Server) {
	outil(srv, &mcp.Tool{Name: "lister_posts", Annotations: lecture("Lister les textes LinkedIn"),
		Description: "Réseau : tous les textes LinkedIn, avec leur jour de publication conseillé et leur statut. À lire avant ajouter_posts, pour ne pas reprendre un sujet et voir quels jours sont déjà pris."},
		func(ctx context.Context, uid int64, _ struct{}) (any, error) {
			l, err := s.Store.Posts(ctx, uid, 0)
			return map[string]any{"aujourdhui": s.jour(), "posts": l}, err
		})

	outil(srv, &mcp.Tool{Name: "ajouter_posts", Annotations: ecriture("Ajouter des textes LinkedIn", false),
		Description: "Réseau : enregistre des textes à publier, chacun avec son jour conseillé. Rien n'est publié : la personne copie et publie elle-même. Un sujet déjà présent ne change pas et est donné dans « deja_presents »."},
		func(ctx context.Context, uid int64, in entreePosts) (any, error) {
			if len(in.Posts) == 0 || len(in.Posts) > 20 {
				return nil, refus("de 1 à 20 textes à la fois")
			}
			for i, m := range in.Posts {
				if err := s.appliquerPost(&store.Post{}, m); err != nil {
					return nil, refus("texte n° %d : %s. Rien n'a été enregistré", i+1, err)
				}
			}
			ajoutes, deja := []map[string]any{}, []string{}
			for _, m := range in.Posts {
				p, err := s.ajouterPost(ctx, uid, m)
				var pris store.ErrDeja
				if errors.As(err, &pris) {
					deja = append(deja, pris.Nom)
					continue
				}
				if err != nil {
					return nil, err
				}
				ajoutes = append(ajoutes, map[string]any{"id": p.ID, "sujet": p.Sujet, "jour": p.Jour})
			}
			return map[string]any{"aujourdhui": s.jour(), "ajoutes": ajoutes, "deja_presents": deja}, nil
		})

	outil(srv, &mcp.Tool{Name: "modifier_post", Annotations: ecriture("Modifier un texte LinkedIn", false),
		Description: "Réseau : change le texte, le jour, le statut ou un autre champ. Seuls les champs donnés changent. Quand la personne dit qu'elle a publié un texte, passe-le en « publie »."},
		func(ctx context.Context, uid int64, in entreeModifierPost) (any, error) {
			p, err := s.modifierPost(ctx, uid, in.ID, in.saisiePost)
			return p, introuvable(err, "texte", in.ID)
		})

	outil(srv, &mcp.Tool{Name: "supprimer_post", Annotations: ecriture("Supprimer un texte LinkedIn", true),
		Description: "Réseau : supprime définitivement un texte. Pour le garder en mémoire sans le proposer, passe-le plutôt en « ecarte ». Demande confirmation à la personne avant."},
		func(ctx context.Context, uid int64, in entreePostID) (any, error) {
			return map[string]any{"supprime": true, "id": in.ID}, introuvable(s.Store.SupprimerPost(ctx, uid, in.ID), "texte", in.ID)
		})
}
