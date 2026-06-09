package config

import (
	"log/slog"
	"os"
)

type Config struct {
	HTTP     HTTPConfig
	LogLevel slog.Level
}

type HTTPConfig struct {
	Address string
}

func Load() Config {
	return Config{
		HTTP: HTTPConfig{
			Address: envOrDefault("ORCA_HTTP_ADDRESS", ":8080"),
		},
		LogLevel: parseLogLevel(envOrDefault("ORCA_LOG_LEVEL", "INFO")),
	}
}

func envOrDefault(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

func parseLogLevel(value string) slog.Level {
	var level slog.Level
	if err := level.UnmarshalText([]byte(value)); err != nil {
		return slog.LevelInfo
	}

	return level
}
