package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/text/unicode/norm"
)

// Cle ramène un nom à sa forme de comparaison : sans majuscules, accents ni espaces en trop.
func Cle(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, norm.NFD.String(strings.ToLower(s)))
	return strings.Join(strings.Fields(strings.ReplaceAll(s, "’", "'")), " ")
}

type Sujet struct {
	ID          int64
	Nom         string
	Categorie   string
	Description string
	Notes       string
	Debut       *time.Time
	Archive     bool
	Series      []Serie
}

type Serie struct {
	ID      int64
	Source  string
	Mesure  string
	Nature  string
	Releves []Releve // du plus ancien au plus récent, au moins un
}

type Releve struct {
	ID     int64
	Jour   time.Time
	Valeur float64
	Lien   string
}

// Sujets lit les sujets du compte avec leurs séries et leurs relevés. id = 0 : tous les sujets.
func (s *Store) Sujets(ctx context.Context, userID, id int64) ([]Sujet, error) {
	rows, err := s.db.Query(ctx, `SELECT id, nom, categorie, description, notes, debut, archive FROM sujets
		WHERE user_id = $1 AND ($2 = 0 OR id = $2) ORDER BY cle`, userID, id)
	if err != nil {
		return nil, err
	}
	sujets, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Sujet, error) {
		var x Sujet
		return x, r.Scan(&x.ID, &x.Nom, &x.Categorie, &x.Description, &x.Notes, &x.Debut, &x.Archive)
	})
	if err != nil {
		return nil, err
	}
	place := map[int64]int{}
	for i, x := range sujets {
		place[x.ID] = i
	}

	rows, err = s.db.Query(ctx, `SELECT e.sujet_id, e.id, e.source, e.mesure, e.nature, r.id, r.jour, r.valeur, r.lien
		FROM series e JOIN sujets s ON s.id = e.sujet_id JOIN releves r ON r.serie_id = e.id
		WHERE s.user_id = $1 AND ($2 = 0 OR s.id = $2) ORDER BY e.id, r.jour`, userID, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var sujetID int64
		var e Serie
		var r Releve
		if err := rows.Scan(&sujetID, &e.ID, &e.Source, &e.Mesure, &e.Nature, &r.ID, &r.Jour, &r.Valeur, &r.Lien); err != nil {
			return nil, err
		}
		i, ok := place[sujetID]
		if !ok {
			continue // sujet créé entre les deux lectures
		}
		x := &sujets[i]
		if n := len(x.Series); n == 0 || x.Series[n-1].ID != e.ID {
			x.Series = append(x.Series, e)
		}
		derniere := &x.Series[len(x.Series)-1]
		derniere.Releves = append(derniere.Releves, r)
	}
	return sujets, rows.Err()
}

func (s *Store) Sujet(ctx context.Context, userID, id int64) (*Sujet, error) {
	if id <= 0 {
		return nil, ErrNotFound
	}
	l, err := s.Sujets(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if len(l) == 0 {
		return nil, ErrNotFound
	}
	return &l[0], nil
}

// Saisie est un relevé à ranger, déjà vérifié. Le sujet et la série sont créés au besoin.
type Saisie struct {
	Sujet       string
	Categorie   string // vide : ne change rien, « autre » à la création
	Description string // vide : ne change rien
	Debut       *time.Time
	Source      string
	Mesure      string
	Nature      string
	Jour        time.Time
	Valeur      float64
	Lien        string
}

type Range struct {
	SujetID      int64
	Sujet        string
	NouveauSujet bool
	Remplace     bool // un relevé existait déjà ce jour-là
}

// ErrNature : la série existe avec l'autre nature, ses chiffres ne se comparent pas.
type ErrNature struct{ Sujet, Source, Mesure, Nature string }

func (e ErrNature) Error() string {
	return fmt.Sprintf("« %s », %s, « %s » : cette série existe déjà avec la nature « %s ». Garde la même, ou donne un autre nom à la mesure",
		e.Sujet, e.Source, e.Mesure, e.Nature)
}

// AjouterReleves range tous les relevés, ou aucun si l'un d'eux est refusé.
func (s *Store) AjouterReleves(ctx context.Context, userID int64, saisies []Saisie) ([]Range, error) {
	res := make([]Range, 0, len(saisies))
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		for _, x := range saisies {
			var r Range
			// Un sujet connu garde son nom ; ce qui manquait est complété. xmax = 0 : ligne créée.
			err := tx.QueryRow(ctx, `INSERT INTO sujets AS s (user_id, nom, cle, categorie, description, debut)
				VALUES ($1, $2, $3, COALESCE(NULLIF($4, ''), 'autre'), $5, $6)
				ON CONFLICT (user_id, cle) DO UPDATE SET
					categorie = CASE WHEN s.categorie = 'autre' THEN COALESCE(NULLIF($4, ''), 'autre') ELSE s.categorie END,
					description = COALESCE(NULLIF(s.description, ''), $5),
					debut = COALESCE(s.debut, $6)
				RETURNING id, nom, xmax = 0`,
				userID, x.Sujet, Cle(x.Sujet), x.Categorie, x.Description, x.Debut).Scan(&r.SujetID, &r.Sujet, &r.NouveauSujet)
			if err != nil {
				return err
			}
			var serieID int64
			var nature string
			err = tx.QueryRow(ctx, `INSERT INTO series AS e (sujet_id, source, source_cle, mesure, mesure_cle, nature)
				VALUES ($1, $2, $3, $4, $5, $6)
				ON CONFLICT (sujet_id, source_cle, mesure_cle) DO UPDATE SET nature = e.nature
				RETURNING id, nature`,
				r.SujetID, x.Source, Cle(x.Source), x.Mesure, Cle(x.Mesure), x.Nature).Scan(&serieID, &nature)
			if err != nil {
				return err
			}
			if nature != x.Nature {
				return ErrNature{r.Sujet, x.Source, x.Mesure, nature}
			}
			err = tx.QueryRow(ctx, `INSERT INTO releves (serie_id, jour, valeur, lien) VALUES ($1, $2, $3, $4)
				ON CONFLICT (serie_id, jour) DO UPDATE SET valeur = EXCLUDED.valeur, lien = EXCLUDED.lien, cree_le = now()
				RETURNING xmax <> 0`, serieID, x.Jour, x.Valeur, x.Lien).Scan(&r.Remplace)
			if err != nil {
				return err
			}
			res = append(res, r)
		}
		return nil
	})
	return res, err
}

// ErrNomPris : un autre sujet porte déjà ce nom ; on peut les fusionner.
type ErrNomPris struct {
	ID  int64
	Nom string
}

func (e ErrNomPris) Error() string { return "un autre sujet s'appelle déjà « " + e.Nom + " »" }

func (s *Store) ModifierSujet(ctx context.Context, userID int64, x Sujet) error {
	tag, err := s.db.Exec(ctx, `UPDATE sujets SET nom = $3, cle = $4, categorie = $5, description = $6, notes = $7, debut = $8, archive = $9
		WHERE user_id = $1 AND id = $2`, userID, x.ID, x.Nom, Cle(x.Nom), x.Categorie, x.Description, x.Notes, x.Debut, x.Archive)
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" { // nom déjà pris
		pris := ErrNomPris{}
		if err := s.db.QueryRow(ctx, `SELECT id, nom FROM sujets WHERE user_id = $1 AND cle = $2`, userID, Cle(x.Nom)).Scan(&pris.ID, &pris.Nom); err != nil {
			return err
		}
		return pris
	}
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (s *Store) SupprimerSujet(ctx context.Context, userID, id int64) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM sujets WHERE user_id = $1 AND id = $2`, userID, id)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// SupprimerReleve retire un relevé, et sa série si elle n'en a plus.
func (s *Store) SupprimerReleve(ctx context.Context, userID, id int64) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var serieID int64
		err := tx.QueryRow(ctx, `DELETE FROM releves r USING series e, sujets s
			WHERE r.id = $2 AND e.id = r.serie_id AND s.id = e.sujet_id AND s.user_id = $1 RETURNING r.serie_id`, userID, id).Scan(&serieID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		return purgerSerieVide(ctx, tx, serieID)
	})
}

func purgerSerieVide(ctx context.Context, tx pgx.Tx, id int64) error {
	_, err := tx.Exec(ctx, `DELETE FROM series e WHERE id = $1 AND NOT EXISTS (SELECT 1 FROM releves WHERE serie_id = e.id)`, id)
	return err
}

// Fusionner verse les relevés du sujet id dans le sujet vers, puis supprime le premier. Le même
// jour dans la même série, le relevé de « vers » est gardé.
func (s *Store) Fusionner(ctx context.Context, userID, id, vers int64) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM (SELECT 1 FROM sujets WHERE user_id = $1 AND id IN ($2, $3) FOR UPDATE) x`, userID, id, vers).Scan(&n); err != nil {
			return err
		}
		if n != 2 {
			return ErrNotFound
		}
		rows, err := tx.Query(ctx, `SELECT a.id, COALESCE(b.id, 0), a.source, a.mesure, a.nature, COALESCE(b.nature, a.nature), s.nom
			FROM series a JOIN sujets s ON s.id = $2
			LEFT JOIN series b ON b.sujet_id = $2 AND b.source_cle = a.source_cle AND b.mesure_cle = a.mesure_cle
			WHERE a.sujet_id = $1`, id, vers)
		if err != nil {
			return err
		}
		type paire struct {
			de, vers                    int64
			source, mesure, nd, nv, nom string
		}
		paires, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (paire, error) {
			var p paire
			return p, r.Scan(&p.de, &p.vers, &p.source, &p.mesure, &p.nd, &p.nv, &p.nom)
		})
		if err != nil {
			return err
		}
		for _, p := range paires {
			if p.nd != p.nv {
				return ErrNature{p.nom, p.source, p.mesure, p.nv}
			}
			if p.vers == 0 {
				_, err = tx.Exec(ctx, `UPDATE series SET sujet_id = $2 WHERE id = $1`, p.de, vers)
			} else {
				_, err = tx.Exec(ctx, `INSERT INTO releves (serie_id, jour, valeur, lien) SELECT $2, jour, valeur, lien FROM releves WHERE serie_id = $1
					ON CONFLICT (serie_id, jour) DO NOTHING`, p.de, p.vers)
			}
			if err != nil {
				return err
			}
		}
		// Ce que « vers » n'avait pas est repris : notes à la suite, début le plus ancien.
		if _, err := tx.Exec(ctx, `UPDATE sujets v SET
				notes = CASE WHEN a.notes = '' THEN v.notes WHEN v.notes = '' THEN a.notes ELSE v.notes || E'\n\n' || a.notes END,
				description = COALESCE(NULLIF(v.description, ''), a.description),
				debut = LEAST(v.debut, a.debut)
			FROM sujets a WHERE a.id = $1 AND v.id = $2`, id, vers); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `DELETE FROM sujets WHERE id = $1`, id)
		return err
	})
}
