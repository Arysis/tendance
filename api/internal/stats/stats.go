// Package stats calcule la tendance d'une série de relevés, sur un mois au plus.
package stats

import (
	"math"
	"time"
)

const (
	// Fenetre : on ne compare jamais à plus d'un mois en arrière.
	Fenetre = 31
	// ageNouveau : un sujet commencé depuis moins d'une semaine est nouveau.
	ageNouveau = 7

	SeuilVariation = 10.0 // en %, en dessous : stable
	seuilReprise   = 30.0 // en %, pour dire qu'un sujet ancien repart
)

// Nature d'un chiffre.
const (
	Periode = "periode" // un niveau : joueurs en ce moment, vues de la semaine, recherches du mois
	Cumul   = "cumul"   // un total depuis le début, qui ne fait que monter : vues totales
)

// Statuts d'une série.
const (
	Nouveau = "nouveau"  // commencé depuis moins de 7 jours
	Repart  = "repart"   // sujet ancien, ou retombé, qui remonte nettement
	Hausse  = "hausse"   // au moins +10 %
	Stable  = "stable"   // entre -10 % et +10 %
	Baisse  = "baisse"   // -10 % ou moins
	ASuivre = "a_suivre" // pas encore de quoi comparer
	Ancien  = "ancien"   // aucun relevé depuis un mois
)

type Point struct {
	Jour   time.Time
	Valeur float64
}

type Bilan struct {
	Statut string
	Jour   time.Time // dernier relevé
	Valeur float64   // dernier chiffre relevé, tel quel

	// La comparaison. Pour un cumul, elle porte sur le rythme (gain par jour), car un total monte
	// toujours. Compare dit si Actuel, Avant et JourAvant sont renseignés.
	Compare   bool
	Actuel    float64
	Avant     float64
	JourAvant time.Time
	Variation *float64 // en % ; nil si pas de comparaison ou si on partait de zéro
}

func jours(a, b time.Time) int { return int(math.Round(b.Sub(a).Hours() / 24)) }

// Rythme transforme un cumul en gain moyen par jour entre deux relevés, daté du second.
func Rythme(pts []Point) []Point {
	var res []Point
	for i := 1; i < len(pts); i++ {
		if j := jours(pts[i-1].Jour, pts[i].Jour); j > 0 {
			// Un total corrigé à la baisse (vidéo retirée, comptage revu) compte pour zéro gain.
			res = append(res, Point{pts[i].Jour, math.Max(0, pts[i].Valeur-pts[i-1].Valeur) / float64(j)})
		}
	}
	return res
}

// Calculer donne le bilan d'une série. Les points sont triés du plus ancien au plus récent, un par
// jour, et il y en a au moins un. debut : depuis quand on parle du sujet, nil si inconnu.
func Calculer(pts []Point, nature string, debut *time.Time, aujourdhui time.Time) Bilan {
	dernier := pts[len(pts)-1]
	b := Bilan{Jour: dernier.Jour, Valeur: dernier.Valeur}

	comparables := pts
	if nature == Cumul {
		comparables = Rythme(pts)
	}
	var fenetre []Point // relevés à un mois au plus du dernier
	for _, p := range comparables {
		if jours(p.Jour, dernier.Jour) <= Fenetre {
			fenetre = append(fenetre, p)
		}
	}
	if len(fenetre) >= 2 {
		avant, actuel := fenetre[0], fenetre[len(fenetre)-1]
		b.Compare, b.Actuel, b.Avant, b.JourAvant = true, actuel.Valeur, avant.Valeur, avant.Jour
		if avant.Valeur > 0 {
			v := (actuel.Valeur - avant.Valeur) / avant.Valeur * 100
			b.Variation = &v
		} else if actuel.Valeur == 0 {
			b.Variation = new(float64)
		}
	}

	origine := pts[0].Jour
	if debut != nil {
		origine = *debut
	}
	age := jours(origine, dernier.Jour)
	switch {
	case jours(dernier.Jour, aujourdhui) > Fenetre:
		b.Statut = Ancien
	case debut != nil && age < ageNouveau:
		b.Statut = Nouveau
	case !b.Compare:
		b.Statut = ASuivre
	case b.Variation == nil: // parti de zéro
		b.Statut = Hausse
	case *b.Variation >= seuilReprise && (age > Fenetre || retombe(fenetre)):
		b.Statut = Repart
	case *b.Variation >= SeuilVariation:
		b.Statut = Hausse
	case *b.Variation <= -SeuilVariation:
		b.Statut = Baisse
	default:
		b.Statut = Stable
	}
	return b
}

// retombe dit si le chiffre a nettement baissé dans la fenêtre avant de finir plus haut.
func retombe(pts []Point) bool {
	haut := pts[0].Valeur
	for _, p := range pts[1 : len(pts)-1] {
		if p.Valeur <= haut*(1-SeuilVariation/100) {
			return true
		}
		haut = math.Max(haut, p.Valeur)
	}
	return false
}
