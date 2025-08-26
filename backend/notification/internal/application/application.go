package application

import (
	"context"
	"log/slog"
	"movies-notification.paarkz/internal/broker"
	"movies-notification.paarkz/internal/config"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

type Application struct {
	Config   *config.Config
	Logger   *slog.Logger
	Consumer *broker.Consumer
	wg       *sync.WaitGroup
}

func New(cfg *config.Config, log *slog.Logger, consumer *broker.Consumer, wg *sync.WaitGroup) *Application {
	return &Application{
		Config:   cfg,
		Logger:   log,
		Consumer: consumer,
		wg:       wg,
	}
}

func (app *Application) Serve() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
		s := <-quit

		app.Logger.Info("shutting down server", "signal", s.String())

		cancel()

		app.Logger.Info("completing background tasks")

		app.wg.Wait()
	}()

	app.Logger.Info("starting server", "env", app.Config.Env)

	app.Consumer.Run(ctx)

	app.Logger.Info("server stopped")

	return nil
}
