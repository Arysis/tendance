package store

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Post est un texte à publier. Les dates sont au format AAAA-MM-JJ, vides si elles manquent.
type Post struct {
	ID        int64  `json:"id"`
	Sujet     string `json:"sujet"`
	Type      string `json:"type"`
	Texte     string `json:"texte"`
	Image     string `json:"image"`
	Source    string `json:"source"`
	Remarque  string `json:"remarque"`
	Jour      string `json:"jour"`
	Statut    string `json:"statut"`
	ProposeLe string `json:"propose_le"`
	PublieLe  string `json:"publie_le"`
}

// Posts lit les textes du compte, par jour de publication. id = 0 : tous.
func (s *Store) Posts(ctx context.Context, userID, id int64) ([]Post, error) {
	rows, err := s.db.Query(ctx, `SELECT id, sujet, type, texte, image, source, remarque, COALESCE(jour::text, ''), statut, propose_le::text, COALESCE(publie_le::text, '')
		FROM posts WHERE user_id = $1 AND ($2 = 0 OR id = $2) ORDER BY posts.jour NULLS LAST, id`, userID, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Post])
}

func (s *Store) Post(ctx context.Context, userID, id int64) (*Post, error) {
	return seul(id, func() ([]Post, error) { return s.Posts(ctx, userID, id) })
}

// AjouterPost renvoie ErrDeja si un texte a déjà ce sujet.
func (s *Store) AjouterPost(ctx context.Context, userID int64, p Post) (int64, error) {
	var id int64
	err := s.db.QueryRow(ctx, `INSERT INTO posts (user_id, sujet, cle, type, texte, image, source, remarque, jour, statut, propose_le, publie_le)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULLIF($9::text, '')::date, $10, $11::text::date, NULLIF($12::text, '')::date) RETURNING id`,
		userID, p.Sujet, Cle(p.Sujet), p.Type, p.Texte, p.Image, p.Source, p.Remarque, p.Jour, p.Statut, p.ProposeLe, p.PublieLe).Scan(&id)
	return id, dejaPris(err, p.Sujet)
}

func (s *Store) ModifierPost(ctx context.Context, userID int64, p Post) error {
	tag, err := s.db.Exec(ctx, `UPDATE posts SET sujet = $3, cle = $4, type = $5, texte = $6, image = $7, source = $8, remarque = $9,
		jour = NULLIF($10::text, '')::date, statut = $11, publie_le = NULLIF($12::text, '')::date WHERE user_id = $1 AND id = $2`,
		userID, p.ID, p.Sujet, Cle(p.Sujet), p.Type, p.Texte, p.Image, p.Source, p.Remarque, p.Jour, p.Statut, p.PublieLe)
	return aucune(tag, dejaPris(err, p.Sujet))
}

func (s *Store) SupprimerPost(ctx context.Context, userID, id int64) error {
	return aucune(s.db.Exec(ctx, `DELETE FROM posts WHERE user_id = $1 AND id = $2`, userID, id))
}
