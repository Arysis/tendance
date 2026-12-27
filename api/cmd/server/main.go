// Commande server lance l'API de Tendance.
//
//	server                       lance l'API
//	server mot-de-passe E-MAIL   donne un nouveau mot de passe au compte
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // fuseau Europe/Paris, absent de l'image alpine

	"github.com/arysis/tendance/api/internal/httpapi"
	"github.com/arysis/tendance/api/internal/store"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		slog.Error("arrêt", "err", err)
		os.Exit(1)
	}
}

func env(cle, defaut string) string {
	if v := os.Getenv(cle); v != "" {
		return v
	}
	return defaut
}

func run(args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return errors.New("DATABASE_URL manquante")
	}
	st, err := store.Open(ctx, dbURL)
	if err != nil {
		return err
	}
	defer st.Close()

	if len(args) > 0 {
		if len(args) != 2 || args[0] != "mot-de-passe" {
			return errors.New("usage : server mot-de-passe E-MAIL")
		}
		mdp, err := httpapi.ReinitialiserMotDePasse(ctx, st, args[1])
		if err != nil {
			return err
		}
		fmt.Printf("Nouveau mot de passe : %s\nChange-le dans Réglages après t'être connecté.\n", mdp)
		return nil
	}

	if err := st.Migrate(ctx); err != nil {
		return err
	}
	api, err := httpapi.New(st, env("COOKIE_SECURE", "true") == "true", os.Getenv("SITE_URL"), os.Getenv("CODE_INSTALLATION"))
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              ":" + env("PORT", "8080"),
		Handler:           api.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		<-ctx.Done()
		arret, annuler := context.WithTimeout(context.Background(), 10*time.Second)
		defer annuler()
		_ = srv.Shutdown(arret)
	}()
	slog.Info("API démarrée", "adresse", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
