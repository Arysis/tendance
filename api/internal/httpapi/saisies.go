package httpapi

import (
	"fmt"
	"math"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/arysis/tendance/api/internal/stats"
	"github.com/arysis/tendance/api/internal/store"
)

// categories : les codes acceptés, dans l'ordre d'affichage. Les noms sont dans web/src/libelles.js.
var categories = []string{"jeux", "web", "reseaux", "mobile", "produits", "extensions", "financement", "regles", "autre"}

// erreurSaisie est un refus à montrer tel quel à la personne ou à Claude.
type erreurSaisie string

func (e erreurSaisie) Error() string { return string(e) }

func refus(format string, a ...any) error { return erreurSaisie(fmt.Sprintf(format, a...)) }

// saisieJSON est un relevé envoyé par l'app ou par Claude.
type saisieJSON struct {
	Sujet       string  `json:"sujet" jsonschema:"nom du sujet, 120 caractères au plus. Reprends exactement le nom donné par lister_sujets s'il est déjà suivi"`
	Categorie   string  `json:"categorie,omitempty" jsonschema:"jeux, web, reseaux, mobile, produits, extensions, financement, regles ou autre"`
	Description string  `json:"description,omitempty" jsonschema:"ce que c'est, en une phrase (gardée seulement si le sujet n'en a pas)"`
	Debut       string  `json:"debut,omitempty" jsonschema:"AAAA-MM-JJ : depuis quand on parle du sujet, si une source le prouve"`
	Source      string  `json:"source" jsonschema:"où le chiffre a été lu : Steam, Google Trends, YouTube, Reddit…"`
	Mesure      string  `json:"mesure" jsonschema:"ce que compte le chiffre, avec sa période : joueurs en même temps, vues par semaine, vues totales, recherches par mois… Garde le même nom d'un relevé à l'autre"`
	Nature      string  `json:"nature" jsonschema:"periode : un niveau à un moment ou sur une période (joueurs en même temps, vues par semaine) ; cumul : un total depuis le début, qui ne fait que monter (vues totales, téléchargements totaux)"`
	Valeur      float64 `json:"valeur" jsonschema:"le chiffre lu, sans estimation"`
	Jour        string  `json:"jour,omitempty" jsonschema:"AAAA-MM-JJ : date du chiffre ; vide = aujourd'hui"`
	Lien        string  `json:"lien,omitempty" jsonschema:"adresse https de la page où le chiffre se vérifie"`
}

func texteCourt(champ, v string, max int, requis bool) (string, error) {
	v = strings.TrimSpace(v)
	if requis && v == "" {
		return "", refus("%s : à remplir", champ)
	}
	if utf8.RuneCountInString(v) > max {
		return "", refus("%s : %d caractères au plus", champ, max)
	}
	return v, nil
}

func jourPasse(champ, v string, auj time.Time) (time.Time, error) {
	d, err := time.Parse(formatDate, v)
	if err != nil {
		return d, refus("%s : date attendue au format AAAA-MM-JJ", champ)
	}
	if d.After(auj) {
		return d, refus("%s : la date est dans le futur", champ)
	}
	if d.Year() < 1990 {
		return d, refus("%s : la date est trop ancienne", champ)
	}
	return d, nil
}

func debutFacultatif(v string, auj time.Time) (*time.Time, error) {
	if v == "" {
		return nil, nil
	}
	d, err := jourPasse("début", v, auj)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func controlerCategorie(c string) error {
	if !slices.Contains(categories, c) {
		return refus("catégorie inconnue : « %s » (%s)", c, strings.Join(categories, ", "))
	}
	return nil
}

// controler vérifie un relevé et le met en forme pour la base.
func (x saisieJSON) controler(auj time.Time) (store.Saisie, error) {
	res := store.Saisie{Categorie: x.Categorie, Nature: x.Nature, Valeur: x.Valeur, Jour: auj}
	var err error
	if res.Sujet, err = texteCourt("sujet", x.Sujet, 120, true); err != nil {
		return res, err
	}
	if res.Source, err = texteCourt("source", x.Source, 60, true); err != nil {
		return res, err
	}
	if res.Mesure, err = texteCourt("mesure", x.Mesure, 60, true); err != nil {
		return res, err
	}
	if res.Description, err = texteCourt("description", x.Description, 500, false); err != nil {
		return res, err
	}
	if x.Categorie != "" {
		if err := controlerCategorie(x.Categorie); err != nil {
			return res, err
		}
	}
	if x.Nature != stats.Periode && x.Nature != stats.Cumul {
		return res, refus("nature : « periode » ou « cumul »")
	}
	if x.Valeur < 0 || math.IsNaN(x.Valeur) || math.IsInf(x.Valeur, 0) || x.Valeur > 1e15 {
		return res, refus("valeur : un nombre positif est attendu")
	}
	if x.Jour != "" {
		if res.Jour, err = jourPasse("jour", x.Jour, auj); err != nil {
			return res, err
		}
	}
	if res.Debut, err = debutFacultatif(x.Debut, auj); err != nil {
		return res, err
	}
	if res.Lien, err = texteCourt("lien", x.Lien, 2000, false); err != nil {
		return res, err
	}
	return res, controlerLien("lien", res.Lien)
}

// controlerLien : un lien devient cliquable dans l'app, donc jamais autre chose qu'une adresse web.
func controlerLien(champ, lien string) error {
	if lien == "" {
		return nil
	}
	if u, err := url.Parse(lien); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return refus("%s : une adresse qui commence par https:// est attendue", champ)
	}
	return nil
}
