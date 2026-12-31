package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// OrdrePortail donne l'ordre des carrés du portail ; vide si la personne n'a rien rangé.
func (s *Store) OrdrePortail(ctx context.Context, userID int64) ([]string, error) {
	ordre := []string{}
	err := s.db.QueryRow(ctx, `SELECT ordre FROM portail WHERE user_id = $1`, userID).Scan(&ordre)
	if errors.Is(err, pgx.ErrNoRows) {
		return ordre, nil
	}
	return ordre, err
}

func (s *Store) RangerPortail(ctx context.Context, userID int64, ordre []string) error {
	_, err := s.db.Exec(ctx, `INSERT INTO portail (user_id, ordre) VALUES ($1, $2)
		ON CONFLICT (user_id) DO UPDATE SET ordre = EXCLUDED.ordre`, userID, ordre)
	return err
}

// ResumePortail est l'information affichée sur chaque carré.
type ResumePortail struct {
	Sujets     int    `json:"sujets"`
	AContacter int    `json:"a_contacter"`
	ARelancer  int    `json:"a_relancer"`
	Textes     int    `json:"textes"`      // proposés, publiés non compris
	ProchainLe string `json:"prochain_le"` // prochain jour qui a un texte proposé
}

func (s *Store) ResumePortail(ctx context.Context, userID int64, aujourdhui string, joursRelance int) (ResumePortail, error) {
	var r ResumePortail
	err := s.db.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM sujets WHERE user_id = $1 AND NOT archive),
		(SELECT count(*) FROM pistes WHERE user_id = $1 AND statut = 'a_contacter'),
		(SELECT count(*) FROM pistes WHERE user_id = $1 AND statut = 'contactee' AND statut_le <= $2::text::date - $3::int),
		(SELECT count(*) FROM posts WHERE user_id = $1 AND statut = 'propose'),
		COALESCE((SELECT min(jour)::text FROM posts WHERE user_id = $1 AND statut = 'propose' AND jour >= $2::text::date), '')`,
		userID, aujourdhui, joursRelance).Scan(&r.Sujets, &r.AContacter, &r.ARelancer, &r.Textes, &r.ProchainLe)
	return r, err
}
