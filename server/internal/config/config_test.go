package config

import (
	"reflect"
	"strings"
	"testing"
)

func TestLoadDefaultsToDeepSeek(t *testing.T) {
	env := map[string]string{
		"LLM_API_KEY":           "sk-test",
		"ALLOWED_ORIGINS":       " https://a.example , https://b.example ,",
		"RATE_LIMIT_PER_MINUTE": "5",
		"TRUST_PROXY":           "true",
	}
	cfg, err := Load(func(key string) string { return env[key] })
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Provider.Name != "deepseek" || cfg.Provider.BaseURL != "https://api.deepseek.com" {
		t.Fatalf("Provider = %+v", cfg.Provider)
	}
	if cfg.Model != "" || cfg.APIKey != "sk-test" {
		t.Fatalf("Model = %q (empty means provider default), APIKey = %q", cfg.Model, cfg.APIKey)
	}
	if cfg.Port != "8080" || cfg.DataDir != "/data" {
		t.Fatalf("defaults not applied: %+v", cfg)
	}
	if !reflect.DeepEqual(cfg.AllowedOrigins, []string{"https://a.example", "https://b.example"}) {
		t.Fatalf("AllowedOrigins = %#v", cfg.AllowedOrigins)
	}
	if cfg.RateLimitPerMinute != 5 || cfg.EventRateLimitPerMinute != 60 || !cfg.TrustProxy {
		t.Fatalf("cfg = %+v", cfg)
	}
}

func TestLoadOtherProviderModelAndBaseURL(t *testing.T) {
	env := map[string]string{
		"LLM_PROVIDER":    "openrouter",
		"LLM_API_KEY":     "sk-or-v1-test",
		"LLM_MODEL":       "deepseek/deepseek-chat",
		"LLM_BASE_URL":    "https://proxy.example/v1/",
		"ALLOWED_ORIGINS": "*",
	}
	cfg, err := Load(func(key string) string { return env[key] })
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Provider.Name != "openrouter" || cfg.Model != "deepseek/deepseek-chat" {
		t.Fatalf("cfg = %+v", cfg)
	}
	if cfg.Provider.BaseURL != "https://proxy.example/v1" {
		t.Fatalf("BaseURL = %q, want override without trailing slash", cfg.Provider.BaseURL)
	}
}

func TestLoadRejectsInvalidConfiguration(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
	}{
		{name: "missing api key", env: map[string]string{"ALLOWED_ORIGINS": "*"}},
		{name: "missing allowed origins", env: map[string]string{"LLM_API_KEY": "k"}},
		{name: "unknown provider", env: map[string]string{"LLM_API_KEY": "k", "ALLOWED_ORIGINS": "*", "LLM_PROVIDER": "acme"}},
		{name: "invalid rate limit", env: map[string]string{"LLM_API_KEY": "k", "ALLOWED_ORIGINS": "*", "RATE_LIMIT_PER_MINUTE": "many"}},
		{name: "invalid event rate limit", env: map[string]string{"LLM_API_KEY": "k", "ALLOWED_ORIGINS": "*", "EVENT_RATE_LIMIT_PER_MINUTE": "-1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Load(func(key string) string { return tt.env[key] }); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestLoadModelOnlyNeedsTheModelSettings(t *testing.T) {
	env := map[string]string{"LLM_API_KEY": "key", "LLM_MODEL": "deepseek-pro", "LLM_BASE_URL": "http://127.0.0.1:9/"}
	model, err := LoadModel(func(name string) string { return env[name] })
	if err != nil {
		t.Fatalf("LoadModel must not require server settings such as ALLOWED_ORIGINS: %v", err)
	}
	if model.APIKey != "key" || model.Name != "deepseek-pro" || model.Provider.BaseURL != "http://127.0.0.1:9" {
		t.Fatalf("model = %+v", model)
	}
	if _, err := LoadModel(func(string) string { return "" }); err == nil {
		t.Fatal("want an error without LLM_API_KEY")
	}
}

func TestLoadReportsEveryProblemAtOnce(t *testing.T) {
	_, err := Load(func(name string) string {
		return map[string]string{"LLM_PROVIDER": "nope", "RATE_LIMIT_PER_MINUTE": "-1"}[name]
	})
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, want := range []string{"LLM_PROVIDER", "LLM_API_KEY", "ALLOWED_ORIGINS", "RATE_LIMIT_PER_MINUTE"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error should mention %s, got:\n%v", want, err)
		}
	}
}

func TestLoadHostDefaultsToAllInterfaces(t *testing.T) {
	env := map[string]string{"LLM_API_KEY": "k", "ALLOWED_ORIGINS": "*"}
	cfg, err := Load(func(key string) string { return env[key] })
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Host != "" {
		t.Fatalf("Host = %q, want empty (all interfaces) so deployments keep working", cfg.Host)
	}
	env["HOST"] = " 127.0.0.1 "
	if cfg, _ = Load(func(key string) string { return env[key] }); cfg.Host != "127.0.0.1" {
		t.Fatalf("Host = %q, want 127.0.0.1", cfg.Host)
	}
}

func TestLoadStorageDefaultsToJSONLeverywhere(t *testing.T) {
	storage, err := LoadStorage(func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	if storage.Reports != "jsonl" || storage.Events != "jsonl" || storage.DataDir != "/data" {
		t.Fatalf("defaults must keep existing deployments working: %+v", storage)
	}
}

func TestLoadStorageReadsTheChosenAdapters(t *testing.T) {
	env := map[string]string{"REPORTS_STORE": "  JSONL ", "EVENTS_STORE": "jsonl", "DATA_DIR": "/srv/data"}
	storage, err := LoadStorage(func(key string) string { return env[key] })
	if err != nil {
		t.Fatal(err)
	}
	if storage.Reports != "jsonl" || storage.DataDir != "/srv/data" {
		t.Fatalf("storage = %+v", storage)
	}
}

func TestLoadStorageRejectsUnknownAdaptersAndSaysWhichExist(t *testing.T) {
	env := map[string]string{"REPORTS_STORE": "postgres", "EVENTS_STORE": "mongo"}
	_, err := LoadStorage(func(key string) string { return env[key] })
	if err == nil {
		t.Fatal("unknown adapters must be rejected")
	}
	for _, want := range []string{"REPORTS_STORE", "postgres", "EVENTS_STORE", "mongo", "jsonl"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error should mention %q, got:\n%v", want, err)
		}
	}
}

func TestLoadReportsStorageProblemsWithTheOthers(t *testing.T) {
	_, err := Load(func(name string) string {
		return map[string]string{"REPORTS_STORE": "nope"}[name]
	})
	if err == nil || !strings.Contains(err.Error(), "REPORTS_STORE") || !strings.Contains(err.Error(), "LLM_API_KEY") {
		t.Fatalf("storage problems must be listed with the rest, got: %v", err)
	}
}

func TestLoadExposesTheStorageSettings(t *testing.T) {
	env := map[string]string{"LLM_API_KEY": "k", "ALLOWED_ORIGINS": "*", "DATA_DIR": "/srv/data"}
	cfg, err := Load(func(key string) string { return env[key] })
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Storage.Reports != "jsonl" || cfg.Storage.DataDir != "/srv/data" || cfg.DataDir != "/srv/data" {
		t.Fatalf("cfg.Storage = %+v, DataDir = %q", cfg.Storage, cfg.DataDir)
	}
}

func TestLoadStorageAcceptsCSVForReportsAndEvents(t *testing.T) {
	env := map[string]string{"REPORTS_STORE": "csv", "EVENTS_STORE": "CSV"}
	storage, err := LoadStorage(func(key string) string { return env[key] })
	if err != nil || storage.Reports != "csv" || storage.Events != "csv" {
		t.Fatalf("storage = %+v, err = %v", storage, err)
	}
}

func TestNotionIsNoLongerAStoreAndTheErrorSaysWhereItWent(t *testing.T) {
	for _, env := range []map[string]string{{"REPORTS_STORE": "notion"}, {"EVENTS_STORE": "notion"}} {
		_, err := LoadStorage(func(key string) string { return env[key] })
		if err == nil || !strings.Contains(err.Error(), "notion") || !strings.Contains(err.Error(), "npm run dashboard -- -to notion") {
			t.Errorf("%v must be refused with a pointer to the Notion publisher, got: %v", env, err)
		}
	}
}

func TestLoadNotionNeedsTheTokenAndTheCoursesDatabaseAndNamesEveryMissingOne(t *testing.T) {
	settings, err := LoadNotion(func(key string) string {
		return map[string]string{"NOTION_TOKEN": " secret_x ", "NOTION_COURSES_DATABASE_ID": "FEDCBA98-7654-3210-FEDC-BA9876543210"}[key]
	})
	if err != nil || settings.Token != "secret_x" || settings.CoursesDatabase != "fedcba9876543210fedcba9876543210" {
		t.Fatalf("settings = %+v, err = %v", settings, err)
	}
	_, err = LoadNotion(func(string) string { return "" })
	if err == nil || !strings.Contains(err.Error(), "NOTION_TOKEN") || !strings.Contains(err.Error(), "NOTION_COURSES_DATABASE_ID") {
		t.Fatalf("every missing variable must be named, got %v", err)
	}
	if _, err := LoadNotion(func(key string) string {
		return map[string]string{"NOTION_TOKEN": "x", "NOTION_COURSES_DATABASE_ID": "not-an-id"}[key]
	}); err == nil || strings.Contains(err.Error(), "not-an-id") {
		t.Errorf("a bad id is refused without echoing it: %v", err)
	}
}

func TestNotionApiUrlMustBeHTTPSOrLoopback(t *testing.T) {
	for url, ok := range map[string]bool{
		"https://api.notion.com": true, "http://127.0.0.1:9999": true, "http://localhost:9999": true,
		"http://evil.example.com": false, "ftp://x": false, "api.notion.com": false,
	} {
		env := map[string]string{"NOTION_TOKEN": "t", "NOTION_COURSES_DATABASE_ID": strings.Repeat("a", 32), "NOTION_API_URL": url}
		if _, err := LoadNotion(func(key string) string { return env[key] }); (err == nil) != ok {
			t.Errorf("%s: err = %v, want ok=%v", url, err, ok)
		}
	}
}
