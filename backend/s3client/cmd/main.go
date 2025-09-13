package main

import (
	"expvar"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"time"

	"movies-s3client.paarkz/internal/application"
	"movies-s3client.paarkz/internal/config"
	"movies-s3client.paarkz/internal/repository/postgres"
	"movies-s3client.paarkz/internal/repository/redis"
	"movies-s3client.paarkz/internal/repository/s3storage"
	"movies-s3client.paarkz/internal/services"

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

	redisClient, err := redis.NewRedisDB(cfg.Redis.DSN)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	defer redisClient.Close()

	logger.Info("redis connection established")

	s3Client, err := s3storage.NewS3Storage(cfg)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	logger.Info("s3 storage connection established")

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
		S3Client:     services.NewS3Client(logger, s3storage.NewMovieS3Storage(s3Client, cfg.S3.Bucket, cfg.S3.Endpoint)),
		FilesService: services.NewFilesMetadataService(logger, postgres.NewFilePostgres(db), redis.NewFileRedis(redisClient)),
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
