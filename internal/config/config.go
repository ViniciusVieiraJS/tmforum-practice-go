package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server struct {
		Host string `yaml:"host"`
		Port int    `yaml:"port"`
	} `yaml:"server"`
	Services struct {
		CustomerBaseURL string `yaml:"customer_base_url"`
	} `yaml:"services"`
	Database struct {
		Driver   string `yaml:"driver"`
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		Name     string `yaml:"name"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		SSLMode  string `yaml:"sslmode"`
		DSN      string `yaml:"dsn"`
	} `yaml:"database"`
}

func Load(path string) (Config, error) {
	var cfg Config

	content, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("read config: %w", err)
	}

	if err := yaml.Unmarshal(content, &cfg); err != nil {
		return cfg, fmt.Errorf("parse config: %w", err)
	}

	if envDSN := os.Getenv("DATABASE_DSN"); envDSN != "" {
		cfg.Database.DSN = envDSN
	}

	if cfg.Database.DSN == "" {
		return cfg, fmt.Errorf("database dsn is empty")
	}

	if envCustomerBaseURL := os.Getenv("CUSTOMER_SERVICE_BASE_URL"); envCustomerBaseURL != "" {
		cfg.Services.CustomerBaseURL = envCustomerBaseURL
	}

	return cfg, nil
}
