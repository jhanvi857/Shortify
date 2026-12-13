package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	DatabaseURL   string
	SessionSecret string
}

func Load() *Config {
	// .env is optional (won't exist in prod), so just warn
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using system env")
	}

	cfg := &Config{
		Port:          os.Getenv("PORT"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		SessionSecret: os.Getenv("SESSION_SECRET"),
	}

	if cfg.Port == "" {
		cfg.Port = "8080" // default
	}
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	if cfg.SessionSecret == "" {
		cfg.SessionSecret = "dev-shortify-session-secret-change-in-prod"
		log.Println("SESSION_SECRET not set, using default dev secret")
	}
	return cfg
}
