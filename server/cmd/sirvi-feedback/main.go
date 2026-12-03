// Command sirvi-feedback serves the Sirvi feedback chatbot API and its embeddable widget.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/composition"
	"github.com/lean-mind/feedback-chatbot/server/internal/config"
	"github.com/lean-mind/feedback-chatbot/server/internal/dashboardjob"
	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
	"github.com/lean-mind/feedback-chatbot/server/internal/httpapi"
	"github.com/lean-mind/feedback-chatbot/server/internal/llm"
	"github.com/lean-mind/feedback-chatbot/server/internal/storage"
)

func main() {
	// The runtime image has no shell or curl, so the binary checks its own health.
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck())
	}
	if err := run(); err != nil {
		// A configuration error can hold several problems, one per line: log each on its own.
		for _, problem := range strings.Split(err.Error(), "\n") {
			slog.Error("server stopped", "error", problem)
		}
		os.Exit(1)
	}
}

func healthcheck() int {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	client := http.Client{Timeout: 3 * time.Second}
	response, err := client.Get("http://127.0.0.1:" + port + "/healthz")
	if err != nil {
		return 1
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

func run() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	if err := storage.CheckWritable(cfg.DataDir); err != nil {
		return err
	}
	stores, err := composition.Open(cfg.Storage)
	if err != nil {
		return err
	}
	model := llm.New(cfg.Provider, cfg.APIKey, cfg.Model)
	service := feedback.NewService(model, stores.Reports, stores.Events, time.Now)
	// The dashboard page lives in its own folder so it never mixes with the stores' files.
	dashboard := dashboardjob.New(service, model, filepath.Join(cfg.DataDir, "dashboard"), time.Now)
	server := &http.Server{
		Addr: net.JoinHostPort(cfg.Host, cfg.Port),
		Handler: httpapi.NewHandler(service, httpapi.Options{
			AllowedOrigins:          cfg.AllowedOrigins,
			AdminToken:              cfg.AdminToken,
			RateLimitPerMinute:      cfg.RateLimitPerMinute,
			EventRateLimitPerMinute: cfg.EventRateLimitPerMinute,
			TrustProxy:              cfg.TrustProxy,
			WidgetDir:               cfg.WidgetDir,
			Dashboard:               dashboard,
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      90 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errs := make(chan error, 1)
	go func() {
		slog.Info("sirvi feedback listening", "addr", server.Addr,
			"provider", cfg.Provider.Name, "model", model.Model())
		errs <- server.ListenAndServe()
	}()

	select {
	case err := <-errs:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}
