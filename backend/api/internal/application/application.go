package application

import (
	"context"
	"errors"
	"fmt"
	"google.golang.org/grpc"
	"log/slog"
	"movies-api.paarkz/internal/config"
	httpHandler "movies-api.paarkz/internal/delivery/http"
	"movies-api.paarkz/internal/services"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

type Application struct {
	Config  *config.Config
	Logger  *slog.Logger
	Handler *httpHandler.Handler

	wg *sync.WaitGroup
}

func New(cfg *config.Config, logger *slog.Logger, services *services.Services, grpcS3ClientConn *grpc.ClientConn) *Application {
	wg := &sync.WaitGroup{}

	return &Application{
		Config:  cfg,
		Logger:  logger,
		Handler: httpHandler.NewHandler(logger, cfg, services, wg, grpcS3ClientConn),
		wg:      wg,
	}
}

func (app *Application) Serve() error {
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", app.Config.Port),
		Handler:      app.Handler.Routes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		ErrorLog:     slog.NewLogLogger(app.Logger.Handler(), slog.LevelError),
	}

	shutdownError := make(chan error)

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		s := <-quit

		app.Logger.Info("shutting down server", "signal", s.String())

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		err := srv.Shutdown(ctx)
		if err != nil {
			shutdownError <- err
		}

		app.Logger.Info("completing background tasks", "addr", srv.Addr)

		app.wg.Wait()
		shutdownError <- nil
	}()

	app.Logger.Info("starting server", "addr", srv.Addr, "env", app.Config.Env)

	err := srv.ListenAndServe()
	if !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	err = <-shutdownError
	if err != nil {
		return err
	}

	app.Logger.Info("server stopped", "addr", srv.Addr)

	return nil
}
