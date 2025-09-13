package http

import (
	"expvar"
	"github.com/julienschmidt/httprouter"
	"log/slog"
	"movies-s3client.paarkz/internal/config"
	"movies-s3client.paarkz/internal/services"
	"net/http"
	"sync"
)

type Handler struct {
	log      *slog.Logger
	config   *config.Config
	services *services.Services
	wg       *sync.WaitGroup
}

func NewHandler(log *slog.Logger, config *config.Config, services *services.Services, wg *sync.WaitGroup) *Handler {
	return &Handler{
		log:      log,
		config:   config,
		services: services,
		wg:       wg,
	}
}

func (h *Handler) Routes() http.Handler {
	router := httprouter.New()

	router.NotFound = http.HandlerFunc(h.notFoundResponse)
	router.MethodNotAllowed = http.HandlerFunc(h.methodNotAllowedResponse)

	router.HandlerFunc(http.MethodGet, "/v1/healthcheck", h.healthcheckHandler)

	router.HandlerFunc(http.MethodPut, "/v1/movies/:id", h.requirePermission("movies:write", h.uploadMovieFileHandler))

	router.Handler(http.MethodGet, "/debug/vars", expvar.Handler())

	return h.metrics(h.recoverPanic(h.enableCORS(h.rateLimit(h.authenticate(router)))))
}
