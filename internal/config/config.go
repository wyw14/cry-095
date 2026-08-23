package config

import (
	"errors"
	"os"
	"time"
	_ "time/tzdata"
)

type Config struct {
	HTTPAddr       string
	DatabaseURL    string
	Timezone       *time.Location
	AccessTokenTTL time.Duration
	RefreshTTL     time.Duration
	UploadRoot     string
	LogLevel       string
}

func Load() (Config, error) {
	tz, err := time.LoadLocation(env("APP_TIMEZONE", "Asia/Shanghai"))
	if err != nil {
		return Config{}, err
	}
	access, err := time.ParseDuration(env("ACCESS_TOKEN_TTL", "15m"))
	if err != nil {
		return Config{}, err
	}
	refresh, err := time.ParseDuration(env("REFRESH_TOKEN_TTL", "168h"))
	if err != nil {
		return Config{}, err
	}
	cfg := Config{
		HTTPAddr:       env("HTTP_ADDR", ":8080"),
		DatabaseURL:    env("DATABASE_URL", "postgres://showlink:showlink@localhost:5432/showlink?sslmode=disable"),
		Timezone:       tz,
		AccessTokenTTL: access,
		RefreshTTL:     refresh,
		UploadRoot:     env("UPLOAD_ROOT", "./uploads"),
		LogLevel:       env("LOG_LEVEL", "info"),
	}
	if cfg.AccessTokenTTL <= 0 || cfg.RefreshTTL <= cfg.AccessTokenTTL {
		return Config{}, errors.New("invalid token lifetime configuration")
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
