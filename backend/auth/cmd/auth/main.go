package main

import (
	"expvar"
	"flag"
	"fmt"
	"log/slog"
	"movies-auth.paarkz/internal/application"
	"movies-auth.paarkz/internal/broker/kafka"
	"movies-auth.paarkz/internal/config"
	"movies-auth.paarkz/internal/repository/postgres"
	"movies-auth.paarkz/internal/services"
	"os"
	"runtime"
	"time"

	_ "github.com/lib/pq"
)

const (
	envDevelopment = "development"
	envStage       = "stage"
	envProduction  = "production"
)

func main() {

	configPath := flag.String("config-path", "./configs/development_config.yaml", "path to config file")
	displayVersion := flag.Bool("version", false, "Display version and exit")

	flag.Parse()

	cfg := config.MustRead(*configPath)

	if *displayVersion {
		fmt.Printf("Version:\t%s\n", cfg.Version)
		os.Exit(0)
	}

	logger := setupLogger(cfg.Env)

	db, err := postgres.NewPostgresDB(cfg.PostgresDB.DSN, cfg.PostgresDB.MaxOpenCons, cfg.PostgresDB.MaxIdleCons, cfg.PostgresDB.MaxIdleTime)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	defer db.Close()

	logger.Info("database connection established")

	kafkaProducer, err := kafka.NewProducer(cfg)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	defer kafkaProducer.Close()

	logger.Info("kafka connection established")

	expvar.NewString("version").Set(cfg.Version)
	expvar.Publish("goroutines", expvar.Func(func() any {
		return runtime.NumGoroutine()
	}))
	expvar.Publish("database", expvar.Func(func() any {
		return db.Stats()
	}))
	expvar.Publish("timestamp", expvar.Func(func() any {
		return time.Now().Unix()
	}))

	service := &services.Services{
		UsersService:       services.NewUsersService(logger, postgres.NewUserPostgres(db)),
		TokensService:      services.NewTokensService(logger, postgres.NewTokenPostgres(db)),
		PermissionsService: services.NewPermissionService(logger, postgres.NewPermissionsPostgres(db)),
		BrokersService:     services.NewBrokersService(logger, kafka.NewNotificationKafka(kafkaProducer)),
	}
	app := application.New(cfg, logger, service)

	if err := app.Serve(); err != nil {
		logger.Error(err.Error())
	}
	os.Exit(1)
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case envDevelopment:
		log = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case envStage:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case envProduction:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	}

	return log
}
