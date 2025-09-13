package http_server

import (
	"fmt"
	"log/slog"
	"movies-s3client.paarkz/internal/config"
	httpHandler "movies-s3client.paarkz/internal/delivery/http"
	"movies-s3client.paarkz/internal/services"
	"net/http"
	"sync"
	"time"
)

func New(cfg *config.Config, log *slog.Logger, services *services.Services, wg *sync.WaitGroup) *http.Server {
	handler := httpHandler.NewHandler(log, cfg, services, wg)

	return &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.HTTPPort),
		Handler:      handler.Routes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		ErrorLog:     slog.NewLogLogger(log.Handler(), slog.LevelError),
	}
}
