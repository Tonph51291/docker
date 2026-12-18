package server

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"backend/internal/config"
	"backend/internal/database/sqlc"
	"backend/internal/feature/user"
)

// New nối dependency (DI): pool → sqlc → repository → service → handler.
func New(cfg config.Config, pool *pgxpool.Pool) *http.Server {
	queries := sqlc.New(pool)

	userHandler := user.NewHandler(user.NewService(user.NewRepository(queries)))

	return &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           NewRouter(userHandler),
		ReadHeaderTimeout: 5 * time.Second,
	}
}
