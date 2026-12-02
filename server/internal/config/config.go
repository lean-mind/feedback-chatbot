// Package config reads the server settings from environment variables (Coolify injects them).
package config

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/lean-mind/chatbot-feedback/server/internal/llm"
)

type Config struct {
	Port     string
	Provider llm.Provider
	APIKey   string
	// Model is empty when the provider default applies.
	Model              string
	AllowedOrigins     []string
	AdminToken         string
	DataDir            string
	WidgetDir          string
	RateLimitPerMinute int
	// EventRateLimitPerMinute caps usage events per IP, apart from the chat limit.
	EventRateLimitPerMinute int
	TrustProxy              bool
}

func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		Port:           withDefault(getenv("PORT"), "8080"),
		APIKey:         strings.TrimSpace(getenv("LLM_API_KEY")),
		Model:          strings.TrimSpace(getenv("LLM_MODEL")),
		AllowedOrigins: splitList(getenv("ALLOWED_ORIGINS")),
		AdminToken:     strings.TrimSpace(getenv("ADMIN_TOKEN")),
		DataDir:        withDefault(getenv("DATA_DIR"), "/data"),
		WidgetDir:      getenv("WIDGET_DIR"),
		TrustProxy:     getenv("TRUST_PROXY") == "true",
	}
	providerName := withDefault(getenv("LLM_PROVIDER"), llm.DeepSeek.Name)
	provider, ok := llm.ProviderByName(providerName)
	if !ok {
		return Config{}, fmt.Errorf("LLM_PROVIDER %q is not supported (use deepseek or openrouter)", providerName)
	}
	if baseURL := strings.TrimSpace(getenv("LLM_BASE_URL")); baseURL != "" {
		provider.BaseURL = strings.TrimRight(baseURL, "/")
	}
	cfg.Provider = provider
	if cfg.APIKey == "" {
		return Config{}, errors.New("LLM_API_KEY is required")
	}
	if len(cfg.AllowedOrigins) == 0 {
		return Config{}, errors.New(`ALLOWED_ORIGINS is required (comma-separated origins, or "*")`)
	}
	var err error
	if cfg.RateLimitPerMinute, err = rateLimit(getenv, "RATE_LIMIT_PER_MINUTE", "20"); err != nil {
		return Config{}, err
	}
	if cfg.EventRateLimitPerMinute, err = rateLimit(getenv, "EVENT_RATE_LIMIT_PER_MINUTE", "60"); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func rateLimit(getenv func(string) string, name, fallback string) (int, error) {
	limit, err := strconv.Atoi(withDefault(getenv(name), fallback))
	if err != nil || limit < 0 {
		return 0, fmt.Errorf("%s must be a non-negative integer", name)
	}
	return limit, nil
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
