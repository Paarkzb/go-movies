package http

import (
	"expvar"
	"github.com/julienschmidt/httprouter"
	"log/slog"
	"movies-auth.paarkz/internal/config"
	"movies-auth.paarkz/internal/services"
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

	router.HandlerFunc(http.MethodPost, "/v1/users", h.registerUserHandler)
	router.HandlerFunc(http.MethodPut, "/v1/users/activated", h.activateUserHandler)
	router.HandlerFunc(http.MethodPut, "/v1/users/password", h.updateUserPasswordHandler)

	router.HandlerFunc(http.MethodPost, "/v1/tokens/authentication", h.createAuthenticationTokenHandler)
	router.HandlerFunc(http.MethodPost, "/v1/tokens/activation", h.createActivationTokenHandler)
	router.HandlerFunc(http.MethodPost, "/v1/tokens/password-reset", h.createPasswordResetTokenHandler)

	router.Handler(http.MethodGet, "/debug/vars", expvar.Handler())

	return h.metrics(h.recoverPanic(h.rateLimit(router)))
}
