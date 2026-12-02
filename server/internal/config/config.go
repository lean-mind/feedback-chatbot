// Package config reads the server settings from environment variables (Coolify injects them).
package config

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type Config struct {
	Port               string
	APIKey             string
	Model              string
	AllowedOrigins     []string
	AdminToken         string
	DataDir            string
	WidgetDir          string
	RateLimitPerMinute int
	TrustProxy         bool
}

func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		Port:           withDefault(getenv("PORT"), "8080"),
		APIKey:         strings.TrimSpace(getenv("OPENROUTER_API_KEY")),
		Model:          withDefault(getenv("OPENROUTER_MODEL"), "deepseek/deepseek-chat"),
		AllowedOrigins: splitList(getenv("ALLOWED_ORIGINS")),
		AdminToken:     strings.TrimSpace(getenv("ADMIN_TOKEN")),
		DataDir:        withDefault(getenv("DATA_DIR"), "/data"),
		WidgetDir:      getenv("WIDGET_DIR"),
		TrustProxy:     getenv("TRUST_PROXY") == "true",
	}
	if cfg.APIKey == "" {
		return Config{}, errors.New("OPENROUTER_API_KEY is required")
	}
	if len(cfg.AllowedOrigins) == 0 {
		return Config{}, errors.New(`ALLOWED_ORIGINS is required (comma-separated origins, or "*")`)
	}
	limit, err := strconv.Atoi(withDefault(getenv("RATE_LIMIT_PER_MINUTE"), "20"))
	if err != nil || limit < 0 {
		return Config{}, fmt.Errorf("RATE_LIMIT_PER_MINUTE must be a non-negative integer")
	}
	cfg.RateLimitPerMinute = limit
	return cfg, nil
}

func withDefault(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}

func splitList(value string) []string {
	var items []string
	for _, item := range strings.Split(value, ",") {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			items = append(items, trimmed)
		}
	}
	return items
}
