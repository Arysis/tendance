package httpapi

import (
	"cmp"
	"math"
	"slices"
	"time"

	"github.com/arysis/tendance/api/internal/stats"
	"github.com/arysis/tendance/api/internal/store"
)

// --- Ce que lisent l'app et Claude ---

type releveJSON struct {
	ID     int64   `json:"id"`
	Jour   string  `json:"jour"`
	Valeur float64 `json:"valeur"`
	Lien   string  `json:"lien,omitempty"`
}

type pointJSON struct {
	Jour   string  `json:"jour"`
	Valeur float64 `json:"valeur"`
}

// bilanJSON : la tendance d'une série. Pour un cumul, actuel et avant sont des gains par jour.
type bilanJSON struct {
	Statut    string   `json:"statut"`
	Jour      string   `json:"jour"`
	Valeur    float64  `json:"valeur"`
	Actuel    *float64 `json:"actuel,omitempty"`
	Avant     *float64 `json:"avant,omitempty"`
	JourAvant string   `json:"jour_avant,omitempty"`
	Variation *float64 `json:"variation_pct,omitempty"`
}

type serieJSON struct {
	ID      int64        `json:"id"`
	Source  string       `json:"source"`
	Mesure  string       `json:"mesure"`
	Nature  string       `json:"nature"`
	Bilan   bilanJSON    `json:"bilan"`
	Releves []releveJSON `json:"releves"`
	Rythme  []pointJSON  `json:"rythme,omitempty"` // cumul : gain par jour entre deux relevés
}

type sujetJSON struct {
	ID          int64       `json:"id"`
	Nom         string      `json:"nom"`
	Categorie   string      `json:"categorie"`
	Description string      `json:"description"`
	Notes       string      `json:"notes"`
	Debut       string      `json:"debut"`
	Archive     bool        `json:"archive"`
	Series      []serieJSON `json:"series"`
}

// ligneJSON : une place dans un classement.
type ligneJSON struct {
	SujetID   int64       `json:"sujet_id"`
	Nom       string      `json:"nom"`
	Categorie string      `json:"categorie"`
	Source    string      `json:"source"`
	Mesure    string      `json:"mesure"`
	Nature    string      `json:"nature"`
	Bilan     bilanJSON   `json:"bilan"`
	Lien      string      `json:"lien,omitempty"`
	Points    []pointJSON `json:"points,omitempty"` // un mois au plus ; pour un cumul, le rythme
}

type groupeJSON struct {
	Mesure string      `json:"mesure"`
	Nature string      `json:"nature"`
	Lignes []ligneJSON `json:"lignes"`
}

type classementJSON struct {
	Aujourdhui string `json:"aujourdhui"`
	// Hausses : une ligne par sujet, sa plus forte hausse sur un mois.
	Hausses []ligneJSON `json:"hausses"`
	// Nouveaux : sujets commencés depuis moins de 7 jours, qui ne sont pas déjà dans les hausses.
	Nouveaux []ligneJSON `json:"nouveaux"`
	// Populaires : un classement par mesure, car des vues et des recherches ne se comparent pas.
	Populaires []groupeJSON `json:"populaires"`
	Sujets     int          `json:"sujets"`     // sujets suivis, hors archives
	SansSuite  int          `json:"sans_suite"` // parmi eux, sans relevé depuis un mois
}

func points(rs []store.Releve) []stats.Point {
	res := make([]stats.Point, len(rs))
	for i, r := range rs {
		res[i] = stats.Point{Jour: r.Jour, Valeur: r.Valeur}
	}
	return res
}

func versPoints(pts []stats.Point) []pointJSON {
	res := make([]pointJSON, len(pts))
	for i, p := range pts {
		res[i] = pointJSON{p.Jour.Format(formatDate), arrondir(p.Valeur)}
	}
	return res
}

func arrondir(v float64) float64 { return math.Round(v*100) / 100 }

func bilan(e store.Serie, debut *time.Time, auj time.Time) bilanJSON {
	b := stats.Calculer(points(e.Releves), e.Nature, debut, auj)
	res := bilanJSON{Statut: b.Statut, Jour: b.Jour.Format(formatDate), Valeur: b.Valeur}
	if b.Compare {
		actuel, avant := arrondir(b.Actuel), arrondir(b.Avant)
		res.Actuel, res.Avant, res.JourAvant = &actuel, &avant, b.JourAvant.Format(formatDate)
	}
	if b.Variation != nil {
		v := math.Round(*b.Variation*10) / 10
		res.Variation = &v
	}
	return res
}

func versSujetJSON(x store.Sujet, auj time.Time) sujetJSON {
	res := sujetJSON{ID: x.ID, Nom: x.Nom, Categorie: x.Categorie, Description: x.Description, Notes: x.Notes,
		Archive: x.Archive, Series: []serieJSON{}}
	if x.Debut != nil {
		res.Debut = x.Debut.Format(formatDate)
	}
	for _, e := range x.Series {
		s := serieJSON{ID: e.ID, Source: e.Source, Mesure: e.Mesure, Nature: e.Nature, Bilan: bilan(e, x.Debut, auj)}
		for _, r := range e.Releves {
			s.Releves = append(s.Releves, releveJSON{r.ID, r.Jour.Format(formatDate), r.Valeur, r.Lien})
		}
		if e.Nature == stats.Cumul {
			s.Rythme = versPoints(stats.Rythme(points(e.Releves)))
		}
		res.Series = append(res.Series, s)
	}
	return res
}

// classer construit les deux classements des sujets non archivés. categorie vide : toutes.
func classer(sujets []store.Sujet, categorie string, auj time.Time) classementJSON {
	res := classementJSON{Aujourdhui: auj.Format(formatDate), Hausses: []ligneJSON{}, Nouveaux: []ligneJSON{}, Populaires: []groupeJSON{}}
	groupes := map[string]int{}
	for _, x := range sujets {
		if x.Archive || (categorie != "" && x.Categorie != categorie) {
			continue
		}
		res.Sujets++
		var meilleure, nouvelle *ligneJSON
		meilleures := map[string]ligneJSON{} // par mesure : la source où le sujet est le plus haut
		vivant := false
		for _, e := range x.Series {
			l := versLigne(x, e, auj)
			if l.Bilan.Statut == stats.Ancien {
				continue
			}
			vivant = true
			if enHausse(l) && (meilleure == nil || comparerHausses(l, *meilleure) < 0) {
				meilleure = &l
			}
			if l.Bilan.Statut == stats.Nouveau && nouvelle == nil {
				nouvelle = &l
			}
			cle := e.Nature + "/" + store.Cle(e.Mesure)
			if m, ok := meilleures[cle]; !ok || l.Bilan.Valeur > m.Bilan.Valeur {
				meilleures[cle] = l
			}
		}
		if !vivant {
			res.SansSuite++
		}
		if meilleure != nil {
			res.Hausses = append(res.Hausses, *meilleure)
		} else if nouvelle != nil {
			res.Nouveaux = append(res.Nouveaux, *nouvelle)
		}
		for cle, l := range meilleures {
			i, ok := groupes[cle]
			if !ok {
				i = len(res.Populaires)
				groupes[cle] = i
				res.Populaires = append(res.Populaires, groupeJSON{Mesure: l.Mesure, Nature: l.Nature})
			}
			res.Populaires[i].Lignes = append(res.Populaires[i].Lignes, l)
		}
	}
	slices.SortStableFunc(res.Hausses, comparerHausses)
	for _, g := range res.Populaires {
		slices.SortStableFunc(g.Lignes, func(a, b ligneJSON) int {
			return cmp.Or(cmp.Compare(b.Bilan.Valeur, a.Bilan.Valeur), cmp.Compare(a.Nom, b.Nom))
		})
	}
	// La mesure qui compare le plus de sujets en premier.
	slices.SortFunc(res.Populaires, func(a, b groupeJSON) int {
		return cmp.Or(cmp.Compare(len(b.Lignes), len(a.Lignes)), cmp.Compare(store.Cle(a.Mesure), store.Cle(b.Mesure)), cmp.Compare(a.Nature, b.Nature))
	})
	return res
}

func versLigne(x store.Sujet, e store.Serie, auj time.Time) ligneJSON {
	dernier := e.Releves[len(e.Releves)-1]
	pts := points(e.Releves)
	if e.Nature == stats.Cumul {
		pts = stats.Rythme(pts)
	}
	limite := dernier.Jour.AddDate(0, 0, -stats.Fenetre)
	pts = slices.DeleteFunc(pts, func(p stats.Point) bool { return p.Jour.Before(limite) })
	return ligneJSON{SujetID: x.ID, Nom: x.Nom, Categorie: x.Categorie, Source: e.Source, Mesure: e.Mesure, Nature: e.Nature,
		Bilan: bilan(e, x.Debut, auj), Lien: dernier.Lien, Points: versPoints(pts)}
}

// enHausse : au moins +10 % sur un mois, ou parti de zéro.
func enHausse(l ligneJSON) bool {
	b := l.Bilan
	if b.Actuel == nil {
		return false
	}
	return b.Variation == nil || *b.Variation >= stats.SeuilVariation
}

// comparerHausses : la plus forte hausse d'abord ; ceux partis de zéro, sans pourcentage, à la fin.
func comparerHausses(a, b ligneJSON) int {
	va, vb := a.Bilan.Variation, b.Bilan.Variation
	switch {
	case va != nil && vb != nil:
		return cmp.Or(cmp.Compare(*vb, *va), cmp.Compare(b.Bilan.Valeur, a.Bilan.Valeur))
	case va != nil:
		return -1
	case vb != nil:
		return 1
	}
	return cmp.Compare(*b.Bilan.Actuel, *a.Bilan.Actuel)
}
