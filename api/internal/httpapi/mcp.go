package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/arysis/tendance/api/internal/store"
)

// --- Connecteur Claude : serveur MCP ---
//
// Claude envoie les chiffres qu'il a lus et relit les classements calculés ici. Le compte, le mot
// de passe et la suppression d'un sujet entier restent dans l'app.

const instructionsMCP = `Tendance garde l'historique des chiffres de popularité (vues, recherches, joueurs, ventes…) de sujets suivis, et calcule leur évolution sur un mois au plus.
Les dates sont au format AAAA-MM-JJ, à l'heure de Paris ; chaque réponse donne « aujourdhui ».
Pour enregistrer des chiffres : 1) lis lister_sujets ; 2) envoie-les avec ajouter_releves en reprenant exactement les noms de sujet, de source et de mesure déjà utilisés, sinon la courbe est coupée en deux.
Relève aussi les sujets déjà suivis, même quand ils ne font plus l'actualité : sans nouveau chiffre, on ne voit ni leur baisse ni leur retour.
N'envoie que des chiffres lus sur une page, avec son lien. N'estime et n'invente rien : sans chiffre, n'envoie pas de relevé. Si une source donne aussi le chiffre d'il y a un mois, envoie-le comme un relevé de plus, à sa vraie date.
Ne calcule pas les hausses toi-même : lis-les avec classement. Des mesures différentes ne se comparent pas entre elles. Pour un cumul (vues totales), « actuel » et « avant » sont des gains par jour.
Statuts : nouveau (moins de 7 jours), repart (sujet ancien ou retombé, +30 % ou plus), hausse (+10 % ou plus), stable, baisse (-10 % ou moins), a_suivre (pas encore deux chiffres à comparer), ancien (aucun relevé depuis un mois).
Le même connecteur sert deux autres applications du portail de la personne.
Postuler garde les agences et missions repérées (lister_pistes, ajouter_pistes, modifier_piste). Lis lister_pistes avant d'en ajouter. N'invente ni contact ni besoin.
Réseau garde les textes à publier sur LinkedIn et leur jour (lister_posts, ajouter_posts, modifier_post). Rien n'est publié ni envoyé : la personne le fait elle-même.`

// compteMCP lit le compte porté par le jeton de l'appel.
func compteMCP(req *mcp.CallToolRequest) (int64, error) {
	if req.Extra == nil || req.Extra.TokenInfo == nil {
		return 0, errors.New("non connecté")
	}
	uid, ok := req.Extra.TokenInfo.Extra["uid"].(int64)
	if !ok {
		return 0, errors.New("non connecté")
	}
	return uid, nil
}

// outil ajoute un outil dont le handler reçoit le compte et renvoie une valeur à envoyer en JSON.
func outil[In any](srv *mcp.Server, t *mcp.Tool, f func(ctx context.Context, uid int64, in In) (any, error)) {
	mcp.AddTool(srv, t, func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		uid, err := compteMCP(req)
		if err != nil {
			return nil, nil, err
		}
		debut := time.Now()
		res, err := f(ctx, uid, in)
		// Journal sans contenu : quel outil, réussi ou non.
		slog.Info("connecteur Claude : outil", "outil", t.Name, "ok", err == nil, "duree_ms", time.Since(debut).Milliseconds())
		if err != nil {
			if _, ok := lisible(err); !ok {
				slog.Error("connecteur Claude", "outil", t.Name, "err", err)
				err = errors.New("erreur interne")
			}
			return nil, nil, err
		}
		texte, err := json.Marshal(res)
		if err != nil {
			return nil, nil, err
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(texte)}}}, nil, nil
	})
}

func lecture(titre string) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{Title: titre, ReadOnlyHint: true, OpenWorldHint: new(bool)}
}

func ecriture(titre string, destructif bool) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{Title: titre, DestructiveHint: &destructif, OpenWorldHint: new(bool)}
}

// --- Entrées des outils ---

type entreeListerSujets struct {
	Archives bool `json:"archives,omitempty" jsonschema:"true : donne aussi les sujets archivés"`
}

type entreeReleves struct {
	Releves []saisieJSON `json:"releves" jsonschema:"100 relevés au plus. Si l'un est refusé, aucun n'est enregistré"`
}

type entreeClassement struct {
	Categorie string `json:"categorie,omitempty" jsonschema:"filtre facultatif : jeux, web, reseaux, mobile, produits, extensions, financement, regles ou autre"`
	Max       int    `json:"max,omitempty" jsonschema:"nombre de sujets par classement (par défaut 10, au plus 100)"`
}

type entreeID struct {
	ID int64 `json:"id" jsonschema:"id donné par lister_sujets ou classement"`
}

type entreeReleveID struct {
	ID int64 `json:"id" jsonschema:"id du relevé, donné par lire_sujet"`
}

type entreeModifierSujet struct {
	ID          int64   `json:"id" jsonschema:"id du sujet"`
	Nom         *string `json:"nom,omitempty" jsonschema:"nouveau nom"`
	Categorie   *string `json:"categorie,omitempty" jsonschema:"jeux, web, reseaux, mobile, produits, extensions, financement, regles ou autre"`
	Description *string `json:"description,omitempty" jsonschema:"ce que c'est, en une phrase"`
	Notes       *string `json:"notes,omitempty" jsonschema:"notes de la personne ; remplace tout le texte, relis-le avant"`
	Debut       *string `json:"debut,omitempty" jsonschema:"AAAA-MM-JJ : depuis quand on en parle, ou vide pour effacer"`
	Archive     *bool   `json:"archive,omitempty" jsonschema:"true : sort des classements, l'historique reste"`
}

// serieSuivie rappelle à Claude les noms exacts à réutiliser.
type serieSuivie struct {
	Source string  `json:"source"`
	Mesure string  `json:"mesure"`
	Nature string  `json:"nature"`
	Statut string  `json:"statut"`
	Jour   string  `json:"dernier_releve"`
	Valeur float64 `json:"valeur"`
	Lien   string  `json:"lien,omitempty"`
}

type sujetSuivi struct {
	ID        int64         `json:"id"`
	Nom       string        `json:"nom"`
	Categorie string        `json:"categorie"`
	Archive   bool          `json:"archive,omitempty"`
	Series    []serieSuivie `json:"series"`
}

// --- Le serveur MCP ---

func (s *Server) serveurMCP() *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{Name: "tendance", Title: "Tendance", Version: "1.1.0"},
		&mcp.ServerOptions{Instructions: instructionsMCP})

	outil(srv, &mcp.Tool{Name: "lister_sujets", Annotations: lecture("Lister les sujets suivis"),
		Description: "Les sujets suivis, avec pour chacun ses séries (source, mesure, nature) et leur dernier relevé. À lire avant ajouter_releves, pour reprendre les mêmes noms et savoir quoi relever de nouveau."},
		func(ctx context.Context, uid int64, in entreeListerSujets) (any, error) {
			sujets, err := s.Store.Sujets(ctx, uid, 0)
			if err != nil {
				return nil, err
			}
			auj := s.aujourdhui()
			res := []sujetSuivi{}
			for _, x := range sujets {
				if x.Archive && !in.Archives {
					continue
				}
				y := sujetSuivi{ID: x.ID, Nom: x.Nom, Categorie: x.Categorie, Archive: x.Archive, Series: []serieSuivie{}}
				for _, e := range x.Series {
					b := bilan(e, x.Debut, auj)
					y.Series = append(y.Series, serieSuivie{e.Source, e.Mesure, e.Nature, b.Statut, b.Jour, b.Valeur, e.Releves[len(e.Releves)-1].Lien})
				}
				res = append(res, y)
			}
			return map[string]any{"aujourdhui": auj.Format(formatDate), "sujets": res}, nil
		})

	outil(srv, &mcp.Tool{Name: "ajouter_releves", Annotations: ecriture("Ajouter des relevés", false),
		Description: "Enregistre des chiffres lus sur des pages web, avec leur lien. Un sujet inconnu est créé. Un seul relevé par jour, source et mesure : en renvoyer un remplace celui du même jour."},
		func(ctx context.Context, uid int64, in entreeReleves) (any, error) {
			if len(in.Releves) == 0 || len(in.Releves) > 100 {
				return nil, refus("de 1 à 100 relevés à la fois")
			}
			auj := s.aujourdhui()
			saisies := make([]store.Saisie, len(in.Releves))
			for i, r := range in.Releves {
				var err error
				if strings.TrimSpace(r.Lien) == "" {
					err = refus("lien : à remplir, avec la page où le chiffre a été lu")
				} else {
					saisies[i], err = r.controler(auj)
				}
				if err != nil {
					return nil, refus("relevé n° %d (« %s ») : %s. Rien n'a été enregistré", i+1, r.Sujet, err)
				}
			}
			ranges, err := s.Store.AjouterReleves(ctx, uid, saisies)
			if err != nil {
				return nil, err
			}
			nouveaux, remplaces := []string{}, 0
			for _, r := range ranges {
				if r.NouveauSujet {
					nouveaux = append(nouveaux, r.Sujet)
				}
				if r.Remplace {
					remplaces++
				}
			}
			return map[string]any{"aujourdhui": auj.Format(formatDate), "enregistres": len(ranges),
				"dont_remplaces": remplaces, "nouveaux_sujets": nouveaux}, nil
		})

	outil(srv, &mcp.Tool{Name: "classement", Annotations: lecture("Lire le classement"),
		Description: "Les classements calculés sur un mois au plus. « hausses » : les plus fortes hausses d'abord, avec le chiffre actuel, celui d'avant, sa date et la variation en %. « nouveaux » : les sujets de moins de 7 jours sans hausse mesurable. « populaires » : les plus gros chiffres, un classement par mesure."},
		func(ctx context.Context, uid int64, in entreeClassement) (any, error) {
			if in.Categorie != "" {
				if err := controlerCategorie(in.Categorie); err != nil {
					return nil, err
				}
			}
			sujets, err := s.Store.Sujets(ctx, uid, 0)
			if err != nil {
				return nil, err
			}
			if in.Max <= 0 {
				in.Max = 10
			}
			c := classer(sujets, in.Categorie, s.aujourdhui())
			c.Hausses = raccourcir(c.Hausses, in.Max)
			c.Nouveaux = raccourcir(c.Nouveaux, in.Max)
			for i := range c.Populaires {
				c.Populaires[i].Lignes = raccourcir(c.Populaires[i].Lignes, in.Max)
			}
			return c, nil
		})

	outil(srv, &mcp.Tool{Name: "lire_sujet", Annotations: lecture("Lire un sujet"),
		Description: "Un sujet avec ses notes et tout l'historique de ses relevés (id, date, chiffre, lien)."},
		func(ctx context.Context, uid int64, in entreeID) (any, error) {
			x, err := s.sujetMCP(ctx, uid, in.ID)
			if err != nil {
				return nil, err
			}
			return versSujetJSON(*x, s.aujourdhui()), nil
		})

	outil(srv, &mcp.Tool{Name: "modifier_sujet", Annotations: ecriture("Modifier un sujet", false),
		Description: "Change le nom, la catégorie, la description, les notes, le début ou l'archivage d'un sujet. Seuls les champs donnés changent."},
		func(ctx context.Context, uid int64, in entreeModifierSujet) (any, error) {
			x, err := s.sujetMCP(ctx, uid, in.ID)
			if err != nil {
				return nil, err
			}
			if err := s.modifier(x, modificationSujet{in.Nom, in.Categorie, in.Description, in.Notes, in.Debut, in.Archive}); err != nil {
				return nil, err
			}
			if err := s.Store.ModifierSujet(ctx, uid, *x); err != nil {
				var pris store.ErrNomPris
				if errors.As(err, &pris) {
					return nil, refus("%s (id %d). Pour réunir les deux, la personne peut les fusionner dans l'app", err, pris.ID)
				}
				return nil, err
			}
			return map[string]any{"modifie": true, "id": x.ID, "nom": x.Nom, "archive": x.Archive}, nil
		})

	outil(srv, &mcp.Tool{Name: "supprimer_releve", Annotations: ecriture("Supprimer un relevé", true),
		Description: "Supprime définitivement un relevé faux. Pour corriger un chiffre, renvoie-le plutôt avec ajouter_releves à la même date. Demande confirmation à la personne avant."},
		func(ctx context.Context, uid int64, in entreeReleveID) (any, error) {
			if err := s.Store.SupprimerReleve(ctx, uid, in.ID); err != nil {
				if errors.Is(err, store.ErrNotFound) {
					return nil, refus("relevé introuvable : %d", in.ID)
				}
				return nil, err
			}
			return map[string]any{"supprime": true, "id": in.ID}, nil
		})
	s.outilsPostuler(srv)
	s.outilsReseau(srv)
	return srv
}

// raccourcir garde les premières lignes, sans les points des courbes : lire_sujet donne l'historique.
func raccourcir(l []ligneJSON, max int) []ligneJSON {
	l = l[:min(len(l), max, 100)]
	for i := range l {
		l[i].Points = nil
	}
	return l
}

func (s *Server) sujetMCP(ctx context.Context, uid, id int64) (*store.Sujet, error) {
	x, err := s.Store.Sujet(ctx, uid, id)
	if errors.Is(err, store.ErrNotFound) {
		return nil, refus("sujet introuvable : %d", id)
	}
	if err != nil {
		return nil, fmt.Errorf("sujet %d : %w", id, err)
	}
	return x, nil
}

// --- Branchement HTTP ---

// handlerMCP sert /mcp : jeton OAuth obligatoire, puis le transport HTTP de MCP sans session.
func (s *Server) handlerMCP() http.Handler {
	srv := s.serveurMCP()
	transport := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return srv },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	verifier := func(ctx context.Context, jeton string, _ *http.Request) (*auth.TokenInfo, error) {
		if !strings.HasPrefix(jeton, prefixeJetonAcces) {
			return nil, auth.ErrInvalidToken
		}
		j, err := s.Store.JetonOAuth(ctx, hacherJeton(jeton), store.JetonAcces)
		if errors.Is(err, store.ErrNotFound) {
			return nil, auth.ErrInvalidToken
		}
		if err != nil {
			return nil, err
		}
		return &auth.TokenInfo{Scopes: []string{scopeMCP}, Expiration: j.Expire,
			UserID: strconv.FormatInt(j.UserID, 10), Extra: map[string]any{"uid": j.UserID}}, nil
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth.RequireBearerToken(verifier, &auth.RequireBearerTokenOptions{
			ResourceMetadataURL: s.urlMetadonneesRessource(r), Scopes: []string{scopeMCP},
		})(transport).ServeHTTP(w, r)
	})
}
