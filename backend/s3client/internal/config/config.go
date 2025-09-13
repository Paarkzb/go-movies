package config

import (
	"fmt"
	"github.com/ilyakaznacheev/cleanenv"
	"os"
	"time"
)

type Config struct {
	Version        string
	HTTPPort       int    `yaml:"httpPort"`
	GRPCPort       int    `yaml:"grpcPort"`
	Env            string `json:"env"`
	MetricsEnabled bool   `yaml:"metrics"`
	PostgresDB     struct {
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
	S3 struct {
		Endpoint        string `yaml:"endpoint"`
		Bucket          string `yaml:"bucket"`
		Region          string `yaml:"region"`
		AccessKeyID     string `yaml:"accessKeyID"`
		SecretAccessKey string `yaml:"secretAccessKey"`
		UseSSL          bool   `yaml:"useSSL"`
	} `yaml:"s3"`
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

	cfg.Version = "1.0.0"

	return &cfg
}
