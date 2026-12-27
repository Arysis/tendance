// Package store accède à la base PostgreSQL.
package store

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrations embed.FS

var ErrNotFound = errors.New("introuvable")

type Store struct{ db *pgxpool.Pool }

func Open(ctx context.Context, url string) (*Store, error) {
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	// La base peut démarrer après l'API dans docker compose : on attend un peu.
	for i := 0; ; i++ {
		if err = db.Ping(ctx); err == nil {
			break
		}
		if i == 30 {
			db.Close()
			return nil, fmt.Errorf("base injoignable : %w", err)
		}
		time.Sleep(time.Second)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() { s.db.Close() }

func (s *Store) Ping(ctx context.Context) error { return s.db.Ping(ctx) }

// Migrate applique, dans l'ordre, les fichiers SQL embarqués qui ne l'ont pas encore été.
func (s *Store) Migrate(ctx context.Context) error {
	if _, err := s.db.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (name TEXT PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	noms, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(noms)
	for _, nom := range noms {
		var deja bool
		if err := s.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE name = $1)`, nom).Scan(&deja); err != nil {
			return err
		}
		if deja {
			continue
		}
		sql, err := migrations.ReadFile(nom)
		if err != nil {
			return err
		}
		err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, string(sql)); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO schema_migrations (name) VALUES ($1)`, nom)
			return err
		})
		if err != nil {
			return fmt.Errorf("migration %s : %w", nom, err)
		}
	}
	return nil
}

// --- Compte et sessions ---

type User struct {
	ID           int64
	Email        string
	PasswordHash string
}

// ErrCompteExiste : l'application n'a qu'un compte, déjà créé.
var ErrCompteExiste = errors.New("le compte existe déjà : connecte-toi")

func (s *Store) CompteExiste(ctx context.Context) (bool, error) {
	var existe bool
	err := s.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users)`).Scan(&existe)
	return existe, err
}

// CreerCompte crée le seul compte de l'application. Le verrou évite deux créations en même temps.
func (s *Store) CreerCompte(ctx context.Context, email, hash string) (int64, error) {
	var id int64
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `LOCK TABLE users IN EXCLUSIVE MODE`); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `INSERT INTO users (email, password_hash) SELECT $1, $2
			WHERE NOT EXISTS (SELECT 1 FROM users) RETURNING id`, email, hash).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrCompteExiste
		}
		return err
	})
	return id, err
}

func (s *Store) UserByEmail(ctx context.Context, email string) (*User, error) {
	return s.user(ctx, `SELECT id, email, password_hash FROM users WHERE email = $1`, email)
}

func (s *Store) UserByID(ctx context.Context, id int64) (*User, error) {
	return s.user(ctx, `SELECT id, email, password_hash FROM users WHERE id = $1`, id)
}

func (s *Store) user(ctx context.Context, sql string, arg any) (*User, error) {
	u := &User{}
	err := s.db.QueryRow(ctx, sql, arg).Scan(&u.ID, &u.Email, &u.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return u, err
}

// ChangerMotDePasse remplace le mot de passe et ferme toutes les sessions du compte, accès de Claude compris.
func (s *Store) ChangerMotDePasse(ctx context.Context, id int64, hash string) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE users SET password_hash = $2 WHERE id = $1`, id, hash); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, id); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM oauth_acces WHERE user_id = $1`, id)
		return err
	})
}

func (s *Store) CreateSession(ctx context.Context, tokenHash []byte, userID int64, expires time.Time) error {
	_, err := s.db.Exec(ctx, `INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`, tokenHash, userID, expires)
	return err
}

func (s *Store) SessionUser(ctx context.Context, tokenHash []byte) (int64, error) {
	var id int64
	err := s.db.QueryRow(ctx, `SELECT user_id FROM sessions WHERE token_hash = $1 AND expires_at > now()`, tokenHash).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	return id, err
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash []byte) error {
	_, err := s.db.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1 OR expires_at < now()`, tokenHash)
	return err
}
