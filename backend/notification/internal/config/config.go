package config

import (
	"fmt"
	"github.com/ilyakaznacheev/cleanenv"
	"os"
	"time"
)

type Config struct {
	Version        string
	Env            string `json:"env"`
	MetricsEnabled bool   `yaml:"metrics"`
	PostgresDB     struct {
		DSN         string        `json:"dsn"`
		MaxOpenCons int           `json:"maxOpenCons"`
		MaxIdleCons int           `json:"maxIdleCons"`
		MaxIdleTime time.Duration `json:"maxIdleTime"`
	} `yaml:"postgresDB"`
	SMTP struct {
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		Username string `yaml:"username"`
		Password string `yaml:"password"`
		Sender   string `yaml:"sender"`
	} `yaml:"smtp"`
	Kafka struct {
		Brokers []string `yaml:"brokers"`
		GroupID string   `yaml:"groupID"`
	} `yaml:"kafka"`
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
