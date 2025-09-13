package application

import (
	"context"
	"errors"
	"log/slog"
	"movies-s3client.paarkz/internal/application/grpc_server"
	"movies-s3client.paarkz/internal/application/http_server"
	"movies-s3client.paarkz/internal/config"
	"movies-s3client.paarkz/internal/services"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

type Application struct {
	Config     *config.Config
	Logger     *slog.Logger
	GRPCServer *grpc_server.GRPCServer
	HTTPServer *http.Server
	wg         *sync.WaitGroup
}

func New(cfg *config.Config, log *slog.Logger, services *services.Services) *Application {
	wg := &sync.WaitGroup{}

	return &Application{
		Config:     cfg,
		Logger:     log,
		GRPCServer: grpc_server.New(cfg, log, services),
		HTTPServer: http_server.New(cfg, log, services, wg),
		wg:         wg,
	}
}

func (app *Application) Serve() error {
	shutdownError := make(chan error)

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		s := <-quit

		app.Logger.Info("shutting down server", "signal", s.String())

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		err := app.HTTPServer.Shutdown(ctx)
		if err != nil {
			shutdownError <- err
		}
		app.GRPCServer.Stop()

		app.Logger.Info("completing background tasks", "addr", app.HTTPServer.Addr)

		app.wg.Wait()
		shutdownError <- nil
	}()

	app.Logger.Info("starting server", "addr", app.HTTPServer.Addr, "env", app.Config.Env)

	go func() {
		if err := app.GRPCServer.Run(); err != nil {
			shutdownError <- err
		}
	}()

	go func() {
		err := app.HTTPServer.ListenAndServe()
		if !errors.Is(err, http.ErrServerClosed) {
			shutdownError <- err
		}
	}()

	err := <-shutdownError
	if err != nil {
		return err
	}

	app.Logger.Info("server stopped", "addr", app.HTTPServer.Addr)

	return nil
}
