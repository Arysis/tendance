// Package httpapi expose l'API REST JSON de Tendance et son serveur MCP.
package httpapi

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/arysis/tendance/api/internal/store"
)

const (
	cookieSession = "tendance_session"
	dureeSession  = 30 * 24 * time.Hour
	formatDate    = "2006-01-02"
)

type Server struct {
	Store            *store.Store
	CookieSecure     bool
	SiteURL          string // adresse publique (SITE_URL), sans « / » final ; vide : déduite de la requête
	CodeInstallation string // demandé pour créer le compte ; vide : création fermée
	Paris            *time.Location

	essais freinEssais
	now    func() time.Time
}

func New(st *store.Store, cookieSecure bool, siteURL, codeInstallation string) (*Server, error) {
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		return nil, err
	}
	return &Server{Store: st, CookieSecure: cookieSecure, SiteURL: strings.TrimSuffix(siteURL, "/"),
		CodeInstallation: codeInstallation, Paris: paris, now: time.Now}, nil
}

// aujourdhui : la date du jour à Paris, à minuit UTC comme les dates lues en base.
func (s *Server) aujourdhui() time.Time {
	a, m, j := s.now().In(s.Paris).Date()
	return time.Date(a, m, j, 0, 0, 0, 0, time.UTC)
}

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer, middleware.Timeout(15*time.Second))

	// Connecteur Claude : serveur MCP et autorisation OAuth (voir oauth.go et mcp.go).
	r.Get("/.well-known/oauth-protected-resource", s.metadonneesRessource)
	r.Get("/.well-known/oauth-protected-resource/mcp", s.metadonneesRessource)
	r.Get("/.well-known/oauth-authorization-server", s.metadonneesAutorisation)
	r.Post("/oauth/register", s.enregistrerClient)
	r.Post("/oauth/token", s.jetonOAuth)
	r.Post("/oauth/revoke", s.revoquerOAuth)
	r.Handle("/mcp", s.handlerMCP())

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", s.health)
		r.Group(func(r chi.Router) {
			r.Use(exigerJSON)
			r.Get("/auth/etat", s.etatCompte)
			r.Post("/auth/register", s.register)
			r.Post("/auth/login", s.login)
			r.Post("/auth/logout", s.logout)
		})
		r.Group(func(r chi.Router) {
			r.Use(s.authentifier, exigerJSON)
			r.Get("/me", s.me)
			r.Put("/me/mot-de-passe", s.changerMotDePasse)
			r.Get("/classement", s.getClassement)
			r.Get("/sujets", s.listSujets)
			r.Get("/sujets/{id}", s.getSujet)
			r.Put("/sujets/{id}", s.putSujet)
			r.Delete("/sujets/{id}", s.deleteSujet)
			r.Post("/sujets/{id}/fusionner", s.fusionnerSujet)
			r.Post("/releves", s.createReleve)
			r.Delete("/releves/{id}", s.deleteReleve)
			r.Get("/portail", s.getPortail)
			r.Put("/portail", s.putPortail)
			r.Get("/pistes", s.listPistes)
			r.Post("/pistes", s.createPiste)
			r.Put("/pistes/{id}", s.putPiste)
			r.Delete("/pistes/{id}", s.deletePiste)
			r.Get("/posts", s.listPosts)
			r.Post("/posts", s.createPost)
			r.Put("/posts/{id}", s.putPost)
			r.Delete("/posts/{id}", s.deletePost)
			r.Get("/oauth/demande", s.getDemandeOAuth)
			r.Post("/oauth/autoriser", s.autoriserOAuth)
			r.Get("/claude", s.getAccesClaude)
			r.Delete("/claude", s.couperAccesClaude)
		})
	})
	return r
}

// --- Aides ---

type erreurAPI struct {
	Erreur  string `json:"erreur"`
	SujetID int64  `json:"sujet_id,omitempty"` // nom déjà pris : le sujet avec lequel fusionner
}

func ecrireJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func erreur(w http.ResponseWriter, code int, msg string) {
	ecrireJSON(w, code, erreurAPI{Erreur: msg})
}

func erreurInterne(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("erreur interne", "chemin", r.URL.Path, "err", err)
	erreur(w, http.StatusInternalServerError, "erreur interne")
}

// lisible dit si une erreur est écrite pour la personne, et avec quel code HTTP la renvoyer.
func lisible(err error) (int, bool) {
	var saisie erreurSaisie
	var nature store.ErrNature
	var pris store.ErrNomPris
	var deja store.ErrDeja
	switch {
	case errors.As(err, &saisie):
		return http.StatusBadRequest, true
	case errors.As(err, &nature), errors.As(err, &pris), errors.As(err, &deja):
		return http.StatusConflict, true
	case errors.Is(err, store.ErrNotFound):
		return http.StatusNotFound, true
	}
	return http.StatusInternalServerError, false
}

func repondreErreur(w http.ResponseWriter, r *http.Request, err error) {
	code, ok := lisible(err)
	if !ok {
		erreurInterne(w, r, err)
		return
	}
	e := erreurAPI{Erreur: err.Error()}
	var pris store.ErrNomPris
	if errors.As(err, &pris) {
		e.SujetID = pris.ID
	}
	ecrireJSON(w, code, e)
}

func lireJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		erreur(w, http.StatusBadRequest, "JSON invalide : "+err.Error())
		return false
	}
	return true
}

func idChemin(r *http.Request) int64 {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	return id // 0 si illisible : aucun élément n'a cet id
}

// exigerJSON refuse les écritures qui ne sont pas en JSON : un formulaire d'un autre site
// ne peut pas en envoyer sans requête préalable CORS, ce qui protège des attaques CSRF.
func exigerJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch:
			if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
				erreur(w, http.StatusUnsupportedMediaType, "Content-Type application/json requis")
				return
			}
		case http.MethodDelete:
			if r.Header.Get("X-Requested-With") == "" {
				erreur(w, http.StatusUnsupportedMediaType, "en-tête X-Requested-With requis")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if err := s.Store.Ping(r.Context()); err != nil {
		erreur(w, http.StatusServiceUnavailable, "base indisponible")
		return
	}
	ecrireJSON(w, http.StatusOK, map[string]string{"statut": "ok"})
}

// --- Authentification ---

type cleCtx struct{}

func userID(ctx context.Context) int64 { return ctx.Value(cleCtx{}).(int64) }

func hacherJeton(jeton string) []byte {
	h := sha256.Sum256([]byte(jeton))
	return h[:]
}

func (s *Server) authentifier(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieSession)
		if err != nil {
			erreur(w, http.StatusUnauthorized, "non connecté")
			return
		}
		id, err := s.Store.SessionUser(r.Context(), hacherJeton(c.Value))
		if errors.Is(err, store.ErrNotFound) {
			erreur(w, http.StatusUnauthorized, "session expirée")
			return
		}
		if err != nil {
			erreurInterne(w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), cleCtx{}, id)))
	})
}

func (s *Server) ouvrirSession(w http.ResponseWriter, r *http.Request, id int64) bool {
	brut := make([]byte, 32)
	if _, err := rand.Read(brut); err != nil {
		erreurInterne(w, r, err)
		return false
	}
	jeton := base64.RawURLEncoding.EncodeToString(brut)
	expire := s.now().Add(dureeSession)
	if err := s.Store.CreateSession(r.Context(), hacherJeton(jeton), id, expire); err != nil {
		erreurInterne(w, r, err)
		return false
	}
	http.SetCookie(w, &http.Cookie{
		Name: cookieSession, Value: jeton, Path: "/api", Expires: expire,
		HttpOnly: true, Secure: s.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
	return true
}

func normaliserEmail(e string) (string, bool) {
	e = strings.ToLower(strings.TrimSpace(e))
	a, err := mail.ParseAddress(e)
	return e, err == nil && a.Address == e
}

// etatCompte dit à la page de connexion s'il faut créer le compte ou se connecter.
func (s *Server) etatCompte(w http.ResponseWriter, r *http.Request) {
	existe, err := s.Store.CompteExiste(r.Context())
	if err != nil {
		erreurInterne(w, r, err)
		return
	}
	ecrireJSON(w, http.StatusOK, map[string]bool{"compte": existe})
}

// freine répond 429 si cette adresse a trop échoué récemment.
func (s *Server) freine(w http.ResponseWriter, r *http.Request) bool {
	if s.essais.bloque(adresse(r), s.now()) {
		erreur(w, http.StatusTooManyRequests, "trop d'essais : attends un quart d'heure")
		return true
	}
	return false
}

type inscription struct {
	Email      string `json:"email"`
	MotDePasse string `json:"mot_de_passe"`
	Code       string `json:"code"`
}

// register crée le seul compte de l'application. Le code d'installation, écrit dans le .env du
// serveur, évite qu'un inconnu le crée avant la personne à qui elle appartient.
func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var in inscription
	if !lireJSON(w, r, &in) || s.freine(w, r) {
		return
	}
	if s.CodeInstallation == "" || subtle.ConstantTimeCompare(hacherJeton(strings.TrimSpace(in.Code)), hacherJeton(s.CodeInstallation)) != 1 {
		s.essais.echec(adresse(r), s.now())
		erreur(w, http.StatusForbidden, "code d'installation incorrect")
		return
	}
	email, ok := normaliserEmail(in.Email)
	if !ok {
		erreur(w, http.StatusBadRequest, "adresse e-mail invalide")
		return
	}
	if len(in.MotDePasse) < 10 {
		erreur(w, http.StatusBadRequest, "le mot de passe doit faire au moins 10 caractères")
		return
	}
	hash, err := hashPassword(in.MotDePasse)
	if err != nil {
		erreurInterne(w, r, err)
		return
	}
	id, err := s.Store.CreerCompte(r.Context(), email, hash)
	if errors.Is(err, store.ErrCompteExiste) {
		erreur(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		erreurInterne(w, r, err)
		return
	}
	if s.ouvrirSession(w, r, id) {
		ecrireMe(w, &store.User{ID: id, Email: email})
	}
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email      string `json:"email"`
		MotDePasse string `json:"mot_de_passe"`
	}
	if !lireJSON(w, r, &in) || s.freine(w, r) {
		return
	}
	email, _ := normaliserEmail(in.Email)
	u, err := s.Store.UserByEmail(r.Context(), email)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		erreurInterne(w, r, err)
		return
	}
	if u == nil || !checkPassword(in.MotDePasse, u.PasswordHash) {
		s.essais.echec(adresse(r), s.now())
		erreur(w, http.StatusUnauthorized, "e-mail ou mot de passe incorrect")
		return
	}
	s.essais.oublier(adresse(r))
	if s.ouvrirSession(w, r, u.ID) {
		ecrireMe(w, u)
	}
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieSession); err == nil {
		if err := s.Store.DeleteSession(r.Context(), hacherJeton(c.Value)); err != nil {
			erreurInterne(w, r, err)
			return
		}
	}
	http.SetCookie(w, &http.Cookie{Name: cookieSession, Value: "", Path: "/api", MaxAge: -1, HttpOnly: true, Secure: s.CookieSecure, SameSite: http.SameSiteLaxMode})
	w.WriteHeader(http.StatusNoContent)
}

func ecrireMe(w http.ResponseWriter, u *store.User) {
	ecrireJSON(w, http.StatusOK, map[string]any{"id": u.ID, "email": u.Email})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	u, err := s.Store.UserByID(r.Context(), userID(r.Context()))
	if err != nil {
		erreurInterne(w, r, err)
		return
	}
	ecrireMe(w, u)
}
