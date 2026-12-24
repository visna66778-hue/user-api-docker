package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"user-api/internal/config"
	"user-api/internal/handlers"
	"user-api/internal/routes"
	"user-api/internal/storage"
)

func main() {
	cfg := config.Load()

	store, err := storage.NewSQLite(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer store.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := store.Init(ctx); err != nil {
		log.Fatalf("initialize database: %v", err)
	}

	api := handlers.NewAPI(store)
	mux := http.NewServeMux()
	routes.Register(mux, api)

	server := &http.Server{
		Addr:              cfg.Address,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("API listening on http://%s (database: %s)", cfg.Address, cfg.DatabasePath)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("serve HTTP: %v", err)
	}
}
