package config

import (
	"fmt"
	"github.com/ilyakaznacheev/cleanenv"
	"movies-api.paarkz/internal/vcs"
	"os"
	"time"
)

type Config struct {
	Version          string
	Port             int    `yaml:"port"`
	Env              string `json:"env"`
	MetricsEnabled   bool   `yaml:"metrics"`
	GRPCS3ServerAddr string `yaml:"grpc_s3_server_addr"`
	PostgresDB       struct {
		DSN         string        `json:"dsn"`
		MaxOpenCons int           `json:"maxOpenCons"`
		MaxIdleCons int           `json:"maxIdleCons"`
		MaxIdleTime time.Duration `json:"maxIdleTime"`
	} `yaml:"postgresDB"`
	Redis struct {
		DSN string `yaml:"dsn"`
	} `yaml:"redis"`
	Limiter struct {
		RPS     float64 `yaml:"rps"`
		Burst   int     `yaml:"burst"`
		Enabled bool    `yaml:"enabled"`
	} `yaml:"limiter"`
	CORS struct {
		TrustedOrigins []string `yaml:"trustedOrigins"`
	} `yaml:"cors"`
}

func MustRead(configPath string) *Config {
	if configPath == "" {
		panic("config path is empty")
	}

	if _, err := os.Stat(configPath); err != nil {
		panic(fmt.Sprintf("config file %s does not exist", configPath))
	}

	var cfg Config
	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		panic(fmt.Errorf("fatal error config file: %w", err))
	}

	cfg.Version = vcs.Version()

	return &cfg
}
