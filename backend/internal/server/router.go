package server

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"backend/internal/feature/user"
)

// NewRouter dựng chi router + Huma API (OpenAPI tại /openapi.json, docs tại /docs).
func NewRouter(userHandler *user.Handler) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger, middleware.Recoverer)

	api := humachi.New(r, huma.DefaultConfig("Backend API", "1.0.0"))

	huma.Get(api, "/api/health", func(_ context.Context, _ *struct{}) (*HealthOutput, error) {
		out := &HealthOutput{}
		out.Body.Status = "ok"
		return out, nil
	})

	user.RegisterRoutes(api, userHandler)
	return r
}

type HealthOutput struct {
	Body struct {
		Status string `json:"status"`
	}
}
