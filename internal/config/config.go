package config

import (
	"os"
	"path/filepath"
)

type Config struct {
	APIKey     string
	DBPath     string
	AssetsPath string
	OutputPath string
}

func Load() *Config {
	return &Config{
		APIKey:     os.Getenv("ANTHROPIC_API_KEY"),
		DBPath:     envOrDefault("DB_PATH", "content-creator.db"),
		AssetsPath: envOrDefault("ASSETS_PATH", "./assets"),
		OutputPath: envOrDefault("OUTPUT_PATH", filepath.Join("assets", "output")),
	}
}

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
