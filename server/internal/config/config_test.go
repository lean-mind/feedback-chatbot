package config

import (
	"reflect"
	"testing"
)

func TestLoad(t *testing.T) {
	env := map[string]string{
		"OPENROUTER_API_KEY":    "sk-or-v1-test",
		"ALLOWED_ORIGINS":       " https://a.example , https://b.example ,",
		"RATE_LIMIT_PER_MINUTE": "5",
		"TRUST_PROXY":           "true",
	}
	cfg, err := Load(func(key string) string { return env[key] })
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "8080" || cfg.Model != "deepseek/deepseek-chat" || cfg.DataDir != "/data" {
		t.Fatalf("defaults not applied: %+v", cfg)
	}
	if !reflect.DeepEqual(cfg.AllowedOrigins, []string{"https://a.example", "https://b.example"}) {
		t.Fatalf("AllowedOrigins = %#v", cfg.AllowedOrigins)
	}
	if cfg.RateLimitPerMinute != 5 || !cfg.TrustProxy {
		t.Fatalf("cfg = %+v", cfg)
	}
}

func TestLoadRejectsInvalidConfiguration(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
	}{
		{name: "missing api key", env: map[string]string{"ALLOWED_ORIGINS": "*"}},
		{name: "missing allowed origins", env: map[string]string{"OPENROUTER_API_KEY": "k"}},
		{name: "invalid rate limit", env: map[string]string{"OPENROUTER_API_KEY": "k", "ALLOWED_ORIGINS": "*", "RATE_LIMIT_PER_MINUTE": "many"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Load(func(key string) string { return tt.env[key] }); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
