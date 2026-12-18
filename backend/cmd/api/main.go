package main

import (
	"context"
	"log"

	"backend/internal/config"
	"backend/internal/database"
	"backend/internal/server"
)

func main() {
	cfg := config.Load()

	pool, err := database.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	srv := server.New(cfg, pool)
	log.Printf("listening on :%s", cfg.Port)
	log.Fatal(srv.ListenAndServe())
}
