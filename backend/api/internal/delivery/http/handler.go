package http

import (
	"expvar"
	"github.com/julienschmidt/httprouter"
	"log/slog"
	"movies-api.paarkz/internal/config"
	"movies-api.paarkz/internal/services"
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

	router.HandlerFunc(http.MethodGet, "/v1/movies", h.listMoviesHandler)
	router.HandlerFunc(http.MethodPost, "/v1/movies", h.requirePermission("movies:write", h.createMovieHandler))
	router.HandlerFunc(http.MethodGet, "/v1/movies/:id", h.showMovieHandler)
	router.HandlerFunc(http.MethodPatch, "/v1/movies/:id", h.requirePermission("movies:write", h.updateMovieHandler))
	router.HandlerFunc(http.MethodDelete, "/v1/movies/:id", h.requirePermission("movies:write", h.deleteMovieHandler))

	router.Handler(http.MethodGet, "/debug/vars", expvar.Handler())

	return h.metrics(h.recoverPanic(h.enableCORS(h.rateLimit(h.authenticate(router)))))
}
