package server

import (
	"fmt"
	"net/http"

	"github.com/AjaySusanth/campushub/backend/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewServer(cfg config.ServerConfig, db *pgxpool.Pool) *http.Server {
	return &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           RegisterRoutes(db),
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
	}
}
