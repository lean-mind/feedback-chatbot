// Package httpapi exposes the feedback service over HTTP for the embeddable widget.
package httpapi

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/leanmind/sirvi-feedback/internal/feedback"
)

// Large enough for the biggest valid conversation: 30 messages of 2000 multi-byte runes.
const maxBodyBytes = 256 * 1024

type Service interface {
	Reply(ctx context.Context, conversation feedback.Conversation) (feedback.Turn, error)
	Reports(ctx context.Context, courseID string) ([]feedback.Report, error)
}

type Options struct {
	// AllowedOrigins lists the course sites that may call the chat. "*" allows any origin.
	AllowedOrigins []string
	// AdminToken protects the reports endpoint. Empty disables it.
	AdminToken string
	// RateLimitPerMinute caps chat requests per client IP.
	RateLimitPerMinute int
	// TrustProxy reads the client IP from X-Forwarded-For (Coolify runs behind Traefik).
	TrustProxy bool
	// WidgetDir serves the built widget under /widget/. Empty disables it.
	WidgetDir string
}

type handler struct {
	service Service
	options Options
	limiter *rateLimiter
}

func NewHandler(service Service, options Options) http.Handler {
	h := &handler{
		service: service,
		options: options,
		limiter: newRateLimiter(options.RateLimitPerMinute, time.Now),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/feedback/chat", h.withCORS(h.chat))
	mux.HandleFunc("OPTIONS /api/feedback/chat", h.withCORS(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.HandleFunc("GET /api/feedback/reports", h.reports)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	if options.WidgetDir != "" {
		mux.Handle("GET /widget/", widgetAssets(options.WidgetDir))
	}
	return securityHeaders(mux)
}

func (h *handler) chat(w http.ResponseWriter, r *http.Request) {
	if !h.limiter.allow(h.clientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "rate-limited")
		return
	}

	var conversation feedback.Conversation
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&conversation); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, "request-too-large")
			return
		}
		writeError(w, http.StatusBadRequest, "invalid-request")
		return
	}

	turn, err := h.service.Reply(r.Context(), conversation)
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, turn)
	case errors.Is(err, feedback.ErrInvalidConversation):
		writeError(w, http.StatusBadRequest, "invalid-request")
	case errors.Is(err, feedback.ErrModelUnavailable):
		slog.Warn("language model unavailable", "error", err)
		writeError(w, http.StatusBadGateway, "upstream")
	case errors.Is(err, feedback.ErrInvalidModelOutput):
		slog.Warn("invalid model output", "error", err)
		writeError(w, http.StatusBadGateway, "invalid-model-output")
	default:
		slog.Error("chat failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal")
	}
}

func (h *handler) reports(w http.ResponseWriter, r *http.Request) {
	if h.options.AdminToken == "" {
		http.NotFound(w, r)
		return
	}
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if subtle.ConstantTimeCompare([]byte(token), []byte(h.options.AdminToken)) != 1 {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	reports, err := h.service.Reports(r.Context(), r.URL.Query().Get("courseId"))
	if err != nil {
		slog.Error("list reports failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal")
		return
	}
	writeJSON(w, http.StatusOK, reports)
}

// withCORS answers only to the configured course sites. Requests without Origin (curl,
// server-to-server) are allowed and still rate limited.
func (h *handler) withCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			if !h.originAllowed(origin) {
				writeError(w, http.StatusForbidden, "origin-not-allowed")
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Set("Access-Control-Max-Age", "600")
			w.Header().Add("Vary", "Origin")
		}
		next(w, r)
	}
}

func (h *handler) originAllowed(origin string) bool {
	return slices.Contains(h.options.AllowedOrigins, "*") || slices.Contains(h.options.AllowedOrigins, origin)
}

// clientIP takes the right-most X-Forwarded-For entry: the one appended by our own proxy,
// which a client cannot forge.
func (h *handler) clientIP(r *http.Request) string {
	if h.options.TrustProxy {
		if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
			parts := strings.Split(forwarded, ",")
			return strings.TrimSpace(parts[len(parts)-1])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func widgetAssets(dir string) http.Handler {
	files := http.StripPrefix("/widget/", http.FileServer(http.Dir(dir)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Cache-Control", "public, max-age=300")
		files.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
