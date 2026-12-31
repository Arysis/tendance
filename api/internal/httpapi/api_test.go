package httpapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/arysis/tendance/api/internal/store"
)

const codeTest = "code-installation-de-test"

// client appelle l'API comme le fait l'app : cookie de session et JSON.
type client struct {
	t    *testing.T
	base string
	http *http.Client
}

func (c client) appel(methode, chemin string, corps, dest any) int {
	c.t.Helper()
	var b bytes.Buffer
	if corps != nil {
		if err := json.NewEncoder(&b).Encode(corps); err != nil {
			c.t.Fatal(err)
		}
	}
	req, err := http.NewRequest(methode, c.base+chemin, &b)
	if err != nil {
		c.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Requested-With", "test")
	rep, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer rep.Body.Close()
	texte, _ := io.ReadAll(rep.Body)
	if dest != nil {
		if err := json.Unmarshal(texte, dest); err != nil {
			c.t.Fatalf("%s %s : %d %s", methode, chemin, rep.StatusCode, texte)
		}
	}
	return rep.StatusCode
}

func (c client) attend(code int, methode, chemin string, corps, dest any) {
	c.t.Helper()
	if obtenu := c.appel(methode, chemin, corps, dest); obtenu != code {
		c.t.Fatalf("%s %s : statut %d, attendu %d", methode, chemin, obtenu, code)
	}
}

// preparer lance l'API sur un schéma PostgreSQL neuf, supprimé à la fin du test.
func preparer(t *testing.T) client {
	t.Helper()
	brut := os.Getenv("TEST_DATABASE_URL")
	if brut == "" {
		t.Skip("TEST_DATABASE_URL vide : test avec PostgreSQL ignoré")
	}
	ctx := context.Background()
	db, err := pgx.Connect(ctx, brut)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("test_%d", time.Now().UnixNano())
	if _, err := db.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(brut)
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	st, err := store.Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		st.Close()
		_, _ = db.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
		db.Close(ctx)
	})
	for range 2 { // la seconde fois ne doit rien refaire
		if err := st.Migrate(ctx); err != nil {
			t.Fatal(err)
		}
	}
	s, err := New(st, false, "", codeTest)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(s.Routes())
	t.Cleanup(srv.Close)
	jar, _ := cookiejar.New(nil)
	return client{t, srv.URL, &http.Client{Jar: jar}}
}

type m = map[string]any

func (c client) inscrire() {
	c.t.Helper()
	c.attend(200, "POST", "/api/auth/register", m{"email": "Moi@Exemple.fr", "mot_de_passe": "motdepasse-test", "code": codeTest}, nil)
}

func ilYA(j int) string { return time.Now().AddDate(0, 0, -j).Format(formatDate) }

func releve(sujet, source, mesure string, j int, v float64) m {
	return m{"sujet": sujet, "source": source, "mesure": mesure, "nature": "periode", "jour": ilYA(j), "valeur": v, "lien": "https://exemple.fr/x"}
}

func TestCompte(t *testing.T) {
	c := preparer(t)
	var etat map[string]bool
	c.attend(200, "GET", "/api/auth/etat", nil, &etat)
	if etat["compte"] {
		t.Fatal("aucun compte attendu")
	}
	c.attend(401, "GET", "/api/classement", nil, nil)
	c.attend(403, "POST", "/api/auth/register", m{"email": "a@b.fr", "mot_de_passe": "motdepasse-test", "code": "faux"}, nil)
	c.inscrire()
	c.attend(200, "GET", "/api/me", nil, nil)
	// Un seul compte, même avec le bon code.
	c.attend(409, "POST", "/api/auth/register", m{"email": "a@b.fr", "mot_de_passe": "motdepasse-test", "code": codeTest}, nil)

	c.attend(403, "PUT", "/api/me/mot-de-passe", m{"actuel": "faux", "nouveau": "nouveau-motdepasse"}, nil)
	c.attend(200, "PUT", "/api/me/mot-de-passe", m{"actuel": "motdepasse-test", "nouveau": "nouveau-motdepasse"}, nil)
	c.attend(204, "POST", "/api/auth/logout", m{}, nil)
	c.attend(401, "GET", "/api/me", nil, nil)
	c.attend(200, "POST", "/api/auth/login", m{"email": "moi@exemple.fr", "mot_de_passe": "nouveau-motdepasse"}, nil)

	for range essaisMax {
		c.attend(401, "POST", "/api/auth/login", m{"email": "moi@exemple.fr", "mot_de_passe": "faux"}, nil)
	}
	c.attend(429, "POST", "/api/auth/login", m{"email": "moi@exemple.fr", "mot_de_passe": "nouveau-motdepasse"}, nil)
}

func TestSujetsEtClassement(t *testing.T) {
	c := preparer(t)
	c.inscrire()
	var x sujetJSON
	c.attend(200, "POST", "/api/releves", releve("Jeux incrémentaux", "Steam", "Joueurs", 28, 100), &x)
	incr := x.ID
	// Autre écriture du même nom : même sujet, même série.
	c.attend(200, "POST", "/api/releves", releve("jeux  INCREMENTAUX", "steam", "joueurs", 0, 150), &x)
	if x.ID != incr || len(x.Series) != 1 || len(x.Series[0].Releves) != 2 || x.Nom != "Jeux incrémentaux" {
		t.Fatalf("%+v", x)
	}
	c.attend(200, "POST", "/api/releves", releve("Robots de bureau", "Steam", "Joueurs", 20, 1000), nil)
	c.attend(200, "POST", "/api/releves", releve("Robots de bureau", "Steam", "Joueurs", 0, 900), &x)
	robots := x.ID
	c.attend(200, "POST", "/api/releves", releve("Tricot", "Google Trends", "Indice", 0, 40), nil)

	var k classementJSON
	c.attend(200, "GET", "/api/classement", nil, &k)
	if len(k.Hausses) != 1 || k.Hausses[0].SujetID != incr || *k.Hausses[0].Bilan.Variation != 50 || k.Sujets != 3 {
		t.Fatalf("hausses : %+v", k.Hausses)
	}
	if len(k.Populaires) != 2 || len(k.Populaires[0].Lignes) != 2 || k.Populaires[0].Lignes[0].SujetID != robots {
		t.Fatalf("populaires : %+v", k.Populaires)
	}

	r := releve("Tout neuf", "Etsy", "Ventes", 0, 5)
	r["debut"] = ilYA(2)
	c.attend(200, "POST", "/api/releves", r, &x)
	c.attend(200, "GET", "/api/classement", nil, &k)
	if len(k.Nouveaux) != 1 || k.Nouveaux[0].SujetID != x.ID || len(k.Hausses) != 1 {
		t.Fatalf("nouveaux : %+v", k.Nouveaux)
	}
	c.attend(204, "DELETE", fmt.Sprintf("/api/sujets/%d", x.ID), nil, nil)

	// Refus : rien n'est écrit.
	for nom, mauvais := range map[string]m{
		"futur":     {"jour": time.Now().AddDate(0, 0, 3).Format(formatDate)},
		"lien":      {"lien": "javascript:alert(1)"},
		"négatif":   {"valeur": -1},
		"catégorie": {"categorie": "inconnue"},
		"nature":    {"nature": "autre"},
		"vide":      {"sujet": "  "},
	} {
		r := releve("Refusé", "Steam", "Joueurs", 0, 1)
		for k, v := range mauvais {
			r[k] = v
		}
		if code := c.appel("POST", "/api/releves", r, nil); code != 400 {
			t.Errorf("%s : statut %d", nom, code)
		}
	}
	// La même série ne change pas de nature en route.
	r = releve("Tricot", "Google Trends", "Indice", 0, 40)
	r["nature"] = "cumul"
	c.attend(409, "POST", "/api/releves", r, nil)

	// Renommer vers un nom pris est refusé, puis on fusionne.
	var e erreurAPI
	chemin := fmt.Sprintf("/api/sujets/%d", robots)
	c.attend(409, "PUT", chemin, m{"nom": "Jeux Incrementaux"}, &e)
	if e.SujetID != incr {
		t.Fatalf("%+v", e)
	}
	c.attend(200, "PUT", chemin, m{"notes": "à garder"}, nil)
	c.attend(404, "POST", chemin+"/fusionner", m{"vers": robots}, nil)
	c.attend(200, "POST", chemin+"/fusionner", m{"vers": incr}, &x)
	// 28, 20 et 0 jours : le relevé du jour du sujet gardé l'emporte.
	if n := len(x.Series[0].Releves); n != 3 || x.Series[0].Bilan.Valeur != 150 || x.Notes != "à garder" {
		t.Fatalf("après fusion : %+v", x)
	}
	c.attend(404, "GET", chemin, nil, nil)

	chemin = fmt.Sprintf("/api/sujets/%d", incr)
	for _, r := range x.Series[0].Releves {
		c.attend(204, "DELETE", fmt.Sprintf("/api/releves/%d", r.ID), nil, nil)
	}
	c.attend(200, "GET", chemin, nil, &x)
	if len(x.Series) != 0 {
		t.Fatal("la série vide devrait disparaître")
	}
	c.attend(200, "PUT", chemin, m{"archive": true}, nil)
	c.attend(200, "GET", "/api/classement", nil, &k)
	if k.Sujets != 1 {
		t.Fatalf("archive encore classée : %d", k.Sujets)
	}
	c.attend(204, "DELETE", chemin, nil, nil)
	c.attend(404, "GET", chemin, nil, nil)
}

func TestPortail(t *testing.T) {
	c := preparer(t)
	c.attend(401, "GET", "/api/portail", nil, nil)
	c.inscrire()
	var p portailJSON
	c.attend(200, "GET", "/api/portail", nil, &p)
	if len(p.Ordre) != 0 {
		t.Fatalf("%+v", p)
	}
	for _, mauvais := range [][]string{{}, {"a", "a"}, {"Pas Un Code"}} {
		c.attend(400, "PUT", "/api/portail", m{"ordre": mauvais}, nil)
	}
	c.attend(204, "PUT", "/api/portail", m{"ordre": []string{"reseau", "tendance"}}, nil)
	c.attend(204, "PUT", "/api/portail", m{"ordre": []string{"postuler", "reseau"}}, nil)

	// Postuler : le statut change de date, une piste contactée depuis 7 jours est à relancer.
	var a, b store.Piste
	c.attend(200, "POST", "/api/pistes", m{"nom": "Agence A", "type": "agence", "contact": "a@exemple.fr"}, &a)
	c.attend(409, "POST", "/api/pistes", m{"nom": "agence a", "type": "agence"}, nil)
	c.attend(400, "POST", "/api/pistes", m{"nom": "X", "type": "agence", "source": "javascript:alert(1)"}, nil)
	c.attend(400, "POST", "/api/pistes", m{"nom": "X", "type": "agence", "note": 11}, nil)
	c.attend(200, "POST", "/api/pistes", m{"nom": "Mission B", "type": "mission", "trouvee_le": ilYA(9), "statut": "contactee", "statut_le": ilYA(7)}, &b)
	if a.Statut != "a_contacter" || a.StatutLe != ilYA(0) || b.TrouveeLe != ilYA(9) {
		t.Fatalf("%+v %+v", a, b)
	}
	chemin := fmt.Sprintf("/api/pistes/%d", b.ID)
	c.attend(200, "PUT", chemin, m{"raison": "à revoir"}, &b)
	if b.StatutLe != ilYA(7) {
		t.Fatalf("la date du statut ne devait pas bouger : %+v", b)
	}

	// Réseau : publier note le jour, revenir en arrière l'efface.
	var x store.Post
	demain := ilYA(-1)
	c.attend(400, "POST", "/api/posts", m{"sujet": "Un bug", "type": "projet"}, nil)
	c.attend(200, "POST", "/api/posts", m{"sujet": "Un bug", "type": "projet", "texte": "Bonjour", "jour": demain}, &x)
	c.attend(200, "GET", "/api/portail", nil, &p)
	if !slices.Equal(p.Ordre, []string{"postuler", "reseau"}) || p.Resume != (store.ResumePortail{AContacter: 1, ARelancer: 1, Textes: 1, ProchainLe: demain}) {
		t.Fatalf("%+v", p)
	}
	post := fmt.Sprintf("/api/posts/%d", x.ID)
	c.attend(200, "PUT", post, m{"statut": "publie"}, &x)
	if x.PublieLe != ilYA(0) || x.Jour != demain {
		t.Fatalf("%+v", x)
	}
	c.attend(200, "PUT", post, m{"statut": "propose", "jour": ""}, &x)
	if x.PublieLe != "" || x.Jour != "" {
		t.Fatalf("%+v", x)
	}
	for _, u := range []string{chemin, post} {
		c.attend(204, "DELETE", u, nil, nil)
		c.attend(404, "DELETE", u, nil, nil)
	}
}

// porteur ajoute le jeton OAuth aux appels MCP.
type porteur struct{ jeton string }

func (p porteur) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+p.jeton)
	return http.DefaultTransport.RoundTrip(r)
}

// connecter suit le parcours de Claude : enregistrement, accord de la personne, échange du code.
func (c client) connecter() (jeton, renouvellement, clientID string) {
	c.t.Helper()
	const retour = "https://claude.ai/api/mcp/auth_callback"
	var enr struct {
		ID string `json:"client_id"`
	}
	c.attend(400, "POST", "/oauth/register", m{"redirect_uris": []string{"https://pirate.example/cb"}}, nil)
	c.attend(201, "POST", "/oauth/register", m{"redirect_uris": []string{retour}, "client_name": "Claude"}, &enr)
	verifier := strings.Repeat("v", 50)
	h := sha256.Sum256([]byte(verifier))
	var red struct {
		Redirection string `json:"redirection"`
	}
	c.attend(200, "POST", "/api/oauth/autoriser", m{"client_id": enr.ID, "redirect_uri": retour, "response_type": "code",
		"code_challenge": base64.RawURLEncoding.EncodeToString(h[:]), "code_challenge_method": "S256",
		"state": "abc", "resource": c.base + "/mcp", "autoriser": true}, &red)
	u, _ := url.Parse(red.Redirection)
	form := url.Values{"grant_type": {"authorization_code"}, "client_id": {enr.ID}, "code": {u.Query().Get("code")},
		"redirect_uri": {retour}, "code_verifier": {verifier}}
	jeton, renouvellement = c.jeton(form, 200)
	c.jeton(form, 400) // le code ne sert qu'une fois
	return jeton, renouvellement, enr.ID
}

func (c client) jeton(form url.Values, attendu int) (string, string) {
	c.t.Helper()
	rep, err := http.PostForm(c.base+"/oauth/token", form)
	if err != nil {
		c.t.Fatal(err)
	}
	defer rep.Body.Close()
	if rep.StatusCode != attendu {
		c.t.Fatalf("jeton : statut %d, attendu %d", rep.StatusCode, attendu)
	}
	var j struct {
		Acces  string `json:"access_token"`
		Renouv string `json:"refresh_token"`
	}
	_ = json.NewDecoder(rep.Body).Decode(&j)
	return j.Acces, j.Renouv
}

func TestMCP(t *testing.T) {
	c := preparer(t)
	c.inscrire()
	acces, renouv, id := c.connecter()
	acces2, _ := c.jeton(url.Values{"grant_type": {"refresh_token"}, "client_id": {id}, "refresh_token": {renouv}}, 200)
	c.jeton(url.Values{"grant_type": {"refresh_token"}, "client_id": {id}, "refresh_token": {renouv}}, 400)
	if acces2 == acces {
		t.Fatal("le jeton devrait changer")
	}

	ctx := context.Background()
	ouvrir := func(jeton string) (*mcp.ClientSession, error) {
		return mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(ctx, &mcp.StreamableClientTransport{
			Endpoint: c.base + "/mcp", HTTPClient: &http.Client{Transport: porteur{jeton}}, DisableStandaloneSSE: true}, nil)
	}
	if _, err := ouvrir("faux"); err == nil {
		t.Fatal("un faux jeton ne doit pas passer")
	}
	cs, err := ouvrir(acces2)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	outils, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	var noms []string
	for _, o := range outils.Tools {
		noms = append(noms, o.Name)
		if o.Annotations == nil || o.Annotations.Title == "" || o.Description == "" {
			t.Errorf("%s : titre ou description manquant", o.Name)
		}
	}
	slices.Sort(noms)
	if attendus := []string{"ajouter_pistes", "ajouter_posts", "ajouter_releves", "classement", "lire_sujet",
		"lister_pistes", "lister_posts", "lister_sujets", "modifier_piste", "modifier_post", "modifier_sujet", "supprimer_piste", "supprimer_post", "supprimer_releve"}; !slices.Equal(noms, attendus) {
		t.Fatalf("outils : %v", noms)
	}

	appel := func(nom string, args m) (string, bool) {
		t.Helper()
		r, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: nom, Arguments: args})
		if err != nil {
			t.Fatalf("%s : %v", nom, err)
		}
		return r.Content[0].(*mcp.TextContent).Text, !r.IsError
	}

	// Un relevé refusé annule tout l'envoi.
	sansLien := releve("B", "YouTube", "vues par semaine", 0, 5)
	delete(sansLien, "lien")
	if txt, ok := appel("ajouter_releves", m{"releves": []m{releve("A", "YouTube", "vues par semaine", 0, 5), sansLien}}); ok || !strings.Contains(txt, "n° 2") {
		t.Fatalf("envoi à refuser : %s", txt)
	}
	if txt, _ := appel("lister_sujets", m{}); !strings.Contains(txt, `"sujets":[]`) {
		t.Fatalf("rien ne devait être enregistré : %s", txt)
	}

	txt, ok := appel("ajouter_releves", m{"releves": []m{
		releve("Compagnons de bureau", "YouTube", "vues par semaine", 27, 2000),
		releve("Compagnons de bureau", "YouTube", "vues par semaine", 0, 9000)}})
	if !ok || !strings.Contains(txt, `"enregistres":2`) || !strings.Contains(txt, `"nouveaux_sujets":["Compagnons de bureau"]`) {
		t.Fatal(txt)
	}
	var k classementJSON
	txt, _ = appel("classement", m{})
	if err := json.Unmarshal([]byte(txt), &k); err != nil || len(k.Hausses) != 1 || *k.Hausses[0].Bilan.Variation != 350 {
		t.Fatal(txt)
	}
	sujet := k.Hausses[0].SujetID
	if txt, ok := appel("modifier_sujet", m{"id": sujet, "categorie": "jeux"}); !ok {
		t.Fatal(txt)
	}
	var x sujetJSON
	txt, _ = appel("lire_sujet", m{"id": sujet})
	if err := json.Unmarshal([]byte(txt), &x); err != nil || x.Categorie != "jeux" || len(x.Series[0].Releves) != 2 {
		t.Fatal(txt)
	}
	if txt, ok := appel("supprimer_releve", m{"id": x.Series[0].Releves[0].ID}); !ok {
		t.Fatal(txt)
	}
	if txt, ok := appel("lire_sujet", m{"id": 999999}); ok {
		t.Fatal(txt)
	}

	// Postuler et Réseau passent par le même connecteur.
	if txt, ok := appel("ajouter_pistes", m{"pistes": []m{{"nom": "Agence A", "type": "agence"}, {"nom": "Agence B", "type": "inconnu"}}}); ok || !strings.Contains(txt, "n° 2") {
		t.Fatalf("envoi à refuser : %s", txt)
	}
	piste := m{"nom": "Agence A", "type": "agence", "note": 7.5, "statut": "contactee", "statut_le": ilYA(8), "source": "https://exemple.fr"}
	txt, ok = appel("ajouter_pistes", m{"pistes": []m{piste, {"nom": "agence  a", "type": "agence"}}})
	if !ok || !strings.Contains(txt, `"deja_presentes":["agence  a"]`) {
		t.Fatal(txt)
	}
	var pistes struct {
		Pistes    []store.Piste `json:"pistes"`
		ARelancer []int64       `json:"a_relancer"`
	}
	txt, _ = appel("lister_pistes", m{})
	if err := json.Unmarshal([]byte(txt), &pistes); err != nil || len(pistes.Pistes) != 1 || len(pistes.ARelancer) != 1 {
		t.Fatal(txt)
	}
	if txt, ok = appel("modifier_piste", m{"id": pistes.ARelancer[0], "statut": "relancee"}); !ok || !strings.Contains(txt, ilYA(0)) {
		t.Fatal(txt)
	}
	if txt, ok = appel("lister_pistes", m{"statut": "refus"}); !ok || !strings.Contains(txt, `"pistes":[]`) {
		t.Fatal(txt)
	}
	if txt, ok = appel("supprimer_piste", m{"id": 999999}); ok {
		t.Fatal(txt)
	}
	if txt, ok = appel("ajouter_posts", m{"posts": []m{{"sujet": "Un bug", "type": "projet", "texte": "Bonjour", "jour": "2030-01-08"}}}); !ok {
		t.Fatal(txt)
	}
	if txt, ok = appel("lister_posts", m{}); !ok || !strings.Contains(txt, `"jour":"2030-01-08"`) {
		t.Fatal(txt)
	}

	// Couper l'accès dans Réglages ferme la porte tout de suite.
	c.attend(204, "DELETE", "/api/claude", nil, nil)
	if _, err := ouvrir(acces2); err == nil {
		t.Fatal("l'accès coupé marche encore")
	}
}

func TestRetourOAuthAutorise(t *testing.T) {
	for _, u := range []string{"https://claude.ai/api/mcp/auth_callback", "https://claude.com/api/mcp/auth_callback"} {
		if !retourOAuthAutorise(u) {
			t.Errorf("%q devrait être accepté", u)
		}
	}
	for _, u := range []string{"http://claude.ai/cb", "https://claude.ai.evil.com/cb", "https://user@claude.ai/cb", "https://claude.ai:8443/cb",
		"https://claude.ai/cb#frag", "javascript:alert(1)", "", "https://sub.claude.ai/cb"} {
		if retourOAuthAutorise(u) {
			t.Errorf("%q devrait être refusé", u)
		}
	}
}
