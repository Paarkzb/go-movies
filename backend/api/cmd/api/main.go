package main

import (
	"expvar"
	"flag"
	"fmt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"log/slog"
	"movies-api.paarkz/internal/application"
	"movies-api.paarkz/internal/config"
	"movies-api.paarkz/internal/repository/postgres"
	"movies-api.paarkz/internal/repository/redis"
	"movies-api.paarkz/internal/services"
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

	redisClient, err := redis.NewRedisDB(cfg.Redis.DSN)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	defer redisClient.Close()

	logger.Info("redis connection established")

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
		MoviesService: services.NewMovieService(logger, postgres.NewMoviePostgres(db), redis.NewMovieRedis(redisClient)),
	}

	grpcS3ServerConn, err := grpc.NewClient(cfg.GRPCS3ServerAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))

	app := application.New(cfg, logger, service, grpcS3ServerConn)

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
