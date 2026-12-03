// Package config reads the server settings from environment variables (Coolify injects them).
package config

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/lean-mind/feedback-chatbot/server/internal/llm"
)

type Config struct {
	// Host is the address to listen on; empty means every interface (what a deployment needs).
	Host     string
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
	// Collect every problem so a first-time setup is fixed in one go, not one error per restart.
	model, modelErr := LoadModel(getenv)
	problems := []error{modelErr}
	cfg := Config{
		Host:           strings.TrimSpace(getenv("HOST")),
		Port:           withDefault(getenv("PORT"), "8080"),
		Provider:       model.Provider,
		APIKey:         model.APIKey,
		Model:          model.Name,
		AllowedOrigins: splitList(getenv("ALLOWED_ORIGINS")),
		AdminToken:     strings.TrimSpace(getenv("ADMIN_TOKEN")),
		DataDir:        withDefault(getenv("DATA_DIR"), "/data"),
		WidgetDir:      getenv("WIDGET_DIR"),
		TrustProxy:     getenv("TRUST_PROXY") == "true",
	}
	if len(cfg.AllowedOrigins) == 0 {
		problems = append(problems, errors.New(`ALLOWED_ORIGINS is required (comma-separated origins, or "*")`))
	}
	var err error
	if cfg.RateLimitPerMinute, err = rateLimit(getenv, "RATE_LIMIT_PER_MINUTE", "20"); err != nil {
		problems = append(problems, err)
	}
	if cfg.EventRateLimitPerMinute, err = rateLimit(getenv, "EVENT_RATE_LIMIT_PER_MINUTE", "60"); err != nil {
		problems = append(problems, err)
	}
	if err := errors.Join(problems...); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Model holds the language model settings, shared by the server and the synthesis command.
type Model struct {
	Provider llm.Provider
	APIKey   string
	// Name is empty when the provider default applies.
	Name string
}

// LoadModel reads only the LLM_* variables, for commands that call the model but serve nothing.
func LoadModel(getenv func(string) string) (Model, error) {
	var problems []error
	providerName := withDefault(getenv("LLM_PROVIDER"), llm.DeepSeek.Name)
	provider, ok := llm.ProviderByName(providerName)
	if !ok {
		problems = append(problems, fmt.Errorf("LLM_PROVIDER %q is not supported (use deepseek or openrouter)", providerName))
	}
	if baseURL := strings.TrimSpace(getenv("LLM_BASE_URL")); baseURL != "" {
		provider.BaseURL = strings.TrimRight(baseURL, "/")
	}
	model := Model{Provider: provider, APIKey: strings.TrimSpace(getenv("LLM_API_KEY")), Name: strings.TrimSpace(getenv("LLM_MODEL"))}
	if model.APIKey == "" {
		problems = append(problems, errors.New("LLM_API_KEY is required"))
	}
	if err := errors.Join(problems...); err != nil {
		return Model{}, err
	}
	return model, nil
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
