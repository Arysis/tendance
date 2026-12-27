package httpapi

import (
	"context"
	"fmt"

	"github.com/arysis/tendance/api/internal/store"
)

// ReinitialiserMotDePasse sert à la commande « server mot-de-passe », lancée sur le serveur : elle
// donne un mot de passe au hasard, à changer ensuite dans l'app.
func ReinitialiserMotDePasse(ctx context.Context, st *store.Store, email string) (string, error) {
	email, _ = normaliserEmail(email)
	u, err := st.UserByEmail(ctx, email)
	if err != nil {
		return "", fmt.Errorf("compte %s : %w", email, err)
	}
	mdp, err := jetonAleatoire("")
	if err != nil {
		return "", err
	}
	mdp = mdp[:20]
	hash, err := hashPassword(mdp)
	if err != nil {
		return "", err
	}
	return mdp, st.ChangerMotDePasse(ctx, u.ID, hash)
}
