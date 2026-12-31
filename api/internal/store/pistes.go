package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ErrDeja : une piste ou un texte porte déjà ce nom.
type ErrDeja struct{ Nom string }

func (e ErrDeja) Error() string { return "« " + e.Nom + " » est déjà dans la liste" }

func dejaPris(err error, nom string) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return ErrDeja{nom}
	}
	return err
}

// Piste est une agence ou une mission. Les dates sont au format AAAA-MM-JJ.
type Piste struct {
	ID        int64    `json:"id"`
	Nom       string   `json:"nom"`
	Type      string   `json:"type"`
	Ville     string   `json:"ville"`
	Note      *float64 `json:"note"`
	Statut    string   `json:"statut"`
	StatutLe  string   `json:"statut_le"`
	Contact   string   `json:"contact"`
	Source    string   `json:"source"`
	Raison    string   `json:"raison"`
	Message   string   `json:"message"`
	TrouveeLe string   `json:"trouvee_le"`
}

// Pistes lit les pistes du compte, les plus récentes puis les mieux notées d'abord. id = 0 : toutes.
func (s *Store) Pistes(ctx context.Context, userID, id int64) ([]Piste, error) {
	rows, err := s.db.Query(ctx, `SELECT id, nom, type, ville, note, statut, statut_le::text, contact, source, raison, message, trouvee_le::text
		FROM pistes WHERE user_id = $1 AND ($2 = 0 OR id = $2) ORDER BY pistes.trouvee_le DESC, note DESC NULLS LAST, cle`, userID, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Piste])
}

func (s *Store) Piste(ctx context.Context, userID, id int64) (*Piste, error) {
	return seul(id, func() ([]Piste, error) { return s.Pistes(ctx, userID, id) })
}

func seul[T any](id int64, lire func() ([]T, error)) (*T, error) {
	if id <= 0 {
		return nil, ErrNotFound
	}
	l, err := lire()
	if err != nil {
		return nil, err
	}
	if len(l) == 0 {
		return nil, ErrNotFound
	}
	return &l[0], nil
}

// AjouterPiste renvoie ErrDeja si une piste porte déjà ce nom : ce que la personne a noté est gardé.
func (s *Store) AjouterPiste(ctx context.Context, userID int64, p Piste) (int64, error) {
	var id int64
	err := s.db.QueryRow(ctx, `INSERT INTO pistes (user_id, nom, cle, type, ville, note, statut, statut_le, contact, source, raison, message, trouvee_le)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8::text::date, $9, $10, $11, $12, $13::text::date) RETURNING id`,
		userID, p.Nom, Cle(p.Nom), p.Type, p.Ville, p.Note, p.Statut, p.StatutLe, p.Contact, p.Source, p.Raison, p.Message, p.TrouveeLe).Scan(&id)
	return id, dejaPris(err, p.Nom)
}

func (s *Store) ModifierPiste(ctx context.Context, userID int64, p Piste) error {
	tag, err := s.db.Exec(ctx, `UPDATE pistes SET nom = $3, cle = $4, type = $5, ville = $6, note = $7, statut = $8, statut_le = $9::text::date,
		contact = $10, source = $11, raison = $12, message = $13 WHERE user_id = $1 AND id = $2`,
		userID, p.ID, p.Nom, Cle(p.Nom), p.Type, p.Ville, p.Note, p.Statut, p.StatutLe, p.Contact, p.Source, p.Raison, p.Message)
	return aucune(tag, dejaPris(err, p.Nom))
}

func (s *Store) SupprimerPiste(ctx context.Context, userID, id int64) error {
	return aucune(s.db.Exec(ctx, `DELETE FROM pistes WHERE user_id = $1 AND id = $2`, userID, id))
}

// aucune transforme « aucune ligne touchée » en ErrNotFound.
func aucune(tag pgconn.CommandTag, err error) error {
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}
