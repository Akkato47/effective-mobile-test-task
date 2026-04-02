package config

import "go-starter/internal/core/common/env"

type Config struct {
	DbUrl          string
	AppPort        string
	AppURL         string
	AllowedOrigins []string
}

func NewConfig() *Config {
	return &Config{
		DbUrl:          env.GetString("POSTGRES_URL", ""),
		AppPort:        env.GetString("APP_PORT", "8080"),
		AppURL:         env.GetString("APP_URL", ""),
		AllowedOrigins: env.GetStrings("ALLOWED_ORIGINS", []string{}),
	}
}
