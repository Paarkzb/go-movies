package main

import (
	"expvar"
	"flag"
	"fmt"
	"log/slog"
	"movies-notification.paarkz/internal/application"
	"movies-notification.paarkz/internal/broker"
	"movies-notification.paarkz/internal/broker/kafka"
	"movies-notification.paarkz/internal/config"
	"movies-notification.paarkz/internal/mailer"
	"movies-notification.paarkz/internal/repository/postgres"
	"movies-notification.paarkz/internal/services"
	"os"
	"runtime"
	"sync"
	"time"

	_ "github.com/IBM/sarama"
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
	wg := &sync.WaitGroup{}

	db, err := postgres.NewPostgresDB(cfg.PostgresDB.DSN, cfg.PostgresDB.MaxOpenCons, cfg.PostgresDB.MaxIdleCons, cfg.PostgresDB.MaxIdleTime)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	defer db.Close()

	logger.Info("database connection established")

	smtpMailer, err := mailer.New(cfg.SMTP.Host, cfg.SMTP.Port, cfg.SMTP.Username, cfg.SMTP.Password, cfg.SMTP.Sender)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	kafkaBroker, err := kafka.NewConsumerGroup(cfg)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	defer kafkaBroker.Close()

	consumer := broker.NewConsumer(
		logger,
		kafka.NewNotificationKafka(kafkaBroker, wg),
		services.NewBrokerService(logger, smtpMailer),
	)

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

	app := application.New(cfg, logger, consumer, wg)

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
