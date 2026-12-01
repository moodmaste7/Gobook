package config

import (
	"os"
	"time"
)

// Config хранит настройки приложения, которые можно задать через переменные окружения.
type Config struct {
	Port          string
	DBPath        string
	FrontendDir   string
	AdminLogin    string
	AdminPassword string
	SessionTTL    time.Duration
}

func Load() Config {
	cfg := Config{
		Port:          env("PORT", "8080"),
		DBPath:        env("DB_PATH", "data/gobook.db"),
		FrontendDir:   env("FRONTEND_DIR", "../frontend"),
		AdminLogin:    env("ADMIN_LOGIN", "admin"),
		AdminPassword: env("ADMIN_PASSWORD", "admin12345"),
		SessionTTL:    7 * 24 * time.Hour,
	}

	// Если запускаем из корня проекта, папка фронтенда лежит рядом.
	if _, err := os.Stat(cfg.FrontendDir); err != nil {
		if _, err := os.Stat("frontend"); err == nil {
			cfg.FrontendDir = "frontend"
		}
	}

	return cfg
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
