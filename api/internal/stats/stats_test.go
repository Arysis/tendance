package stats

import (
	"math"
	"testing"
	"time"
)

var auj = time.Date(2027, 1, 30, 0, 0, 0, 0, time.UTC)

func ilYA(j int) time.Time { return auj.AddDate(0, 0, -j) }

// serie prend des paires (jours en arrière, valeur), du plus ancien au plus récent.
func serie(v ...float64) []Point {
	var pts []Point
	for i := 0; i < len(v); i += 2 {
		pts = append(pts, Point{ilYA(int(v[i])), v[i+1]})
	}
	return pts
}

func date(j int) *time.Time { d := ilYA(j); return &d }

func TestCalculer(t *testing.T) {
	const aucune = math.MaxFloat64
	cas := []struct {
		nom       string
		pts       []Point
		nature    string
		debut     *time.Time
		statut    string
		variation float64
	}{
		{"un seul relevé", serie(0, 100), Periode, nil, ASuivre, aucune},
		{"un seul relevé, sujet récent", serie(0, 100), Periode, date(3), Nouveau, aucune},
		{"hausse", serie(28, 100, 0, 150), Periode, date(28), Hausse, 50},
		{"stable", serie(28, 100, 0, 105), Periode, nil, Stable, 5},
		{"baisse", serie(28, 100, 0, 60), Periode, nil, Baisse, -40},
		{"sujet ancien qui remonte", serie(28, 100, 0, 150), Periode, date(200), Repart, 50},
		{"sujet ancien, petite hausse", serie(28, 100, 0, 120), Periode, date(200), Hausse, 20},
		{"retombé puis reparti", serie(28, 100, 14, 60, 0, 140), Periode, date(28), Repart, 40},
		{"pas plus d'un mois en arrière", serie(60, 10, 30, 100, 0, 120), Periode, nil, Hausse, 20},
		{"exactement 31 jours", serie(31, 100, 0, 120), Periode, nil, Hausse, 20},
		{"relevé précédent trop vieux", serie(32, 100, 0, 200), Periode, nil, ASuivre, aucune},
		{"parti de zéro", serie(20, 0, 0, 50), Periode, nil, Hausse, aucune},
		{"toujours zéro", serie(20, 0, 0, 0), Periode, nil, Stable, 0},
		{"plus de relevé depuis un mois", serie(60, 100, 40, 200), Periode, nil, Ancien, 100},
		// 100 par jour puis 300 par jour : le rythme triple, même si le total ne prend que 38 %.
		{"cumul qui accélère", serie(20, 1000, 10, 2000, 0, 5000), Cumul, date(20), Hausse, 200},
		// Le total monte encore, mais le rythme est divisé par deux.
		{"cumul qui ralentit", serie(20, 1000, 10, 2000, 0, 2500), Cumul, nil, Baisse, -50},
		{"cumul, deux relevés", serie(10, 1000, 0, 2000), Cumul, nil, ASuivre, aucune},
	}
	for _, c := range cas {
		b := Calculer(c.pts, c.nature, c.debut, auj)
		if b.Statut != c.statut {
			t.Errorf("%s : statut %s, attendu %s", c.nom, b.Statut, c.statut)
		}
		switch {
		case c.variation == aucune && b.Variation != nil:
			t.Errorf("%s : variation %v, attendu aucune", c.nom, *b.Variation)
		case c.variation != aucune && (b.Variation == nil || math.Abs(*b.Variation-c.variation) > 0.01):
			t.Errorf("%s : variation %v, attendu %v", c.nom, b.Variation, c.variation)
		}
		if b.Valeur != c.pts[len(c.pts)-1].Valeur {
			t.Errorf("%s : valeur %v", c.nom, b.Valeur)
		}
	}
}

func TestRythmeTotalCorrige(t *testing.T) {
	r := Rythme(serie(10, 1000, 0, 900))
	if len(r) != 1 || r[0].Valeur != 0 {
		t.Fatalf("%v", r)
	}
}
