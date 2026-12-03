// Package httpapi exposes the feedback service over HTTP for the embeddable widget.
package httpapi

import (
	"context"
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/export"
	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
)

// Large enough for the biggest valid conversation: 30 messages of 2000 multi-byte runes.
const (
	maxBodyBytes  = 256 * 1024
	maxEventBytes = 4 * 1024
)

// dashboardConsole is the page where an administrator signs in with the token to generate and read
// the dashboard from the browser. It holds no data: everything comes from the API, with the token
// in a header.
//
//go:embed dashboard_console.html
var dashboardConsole []byte

// consoleSecurityHeaders keep the page, and the token typed in it, from leaking or being framed.
var consoleSecurityHeaders = map[string]string{
	"Cache-Control":   "no-store",
	"Referrer-Policy": "no-referrer",
	"X-Frame-Options": "DENY",
	"Content-Security-Policy": "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; " +
		"connect-src 'self'; img-src data:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'",
}

var downloadNamePattern = regexp.MustCompile(`^[a-z0-9-]{1,64}$`)

type Service interface {
	Reply(ctx context.Context, conversation feedback.Conversation) (feedback.Turn, error)
	Reports(ctx context.Context, courseID string) ([]feedback.Report, error)
	RecordEvent(ctx context.Context, event feedback.Event) error
	Events(ctx context.Context, courseID string) ([]feedback.Event, error)
}

// Dashboard lets an operator refresh and download the synthesised dashboard. A refresh takes
// minutes, so Start only begins it in the background and Status tells how it is going.
type Dashboard interface {
	// Start begins a refresh. It returns false, doing nothing, when one is already running.
	Start() bool
	// Status gives the state (none, running, ready, failed), when the current page was written
	// and, when failed, a short code.
	Status() (state string, generatedAt time.Time, failure string)
	// Page returns the last dashboard.html; its error wraps fs.ErrNotExist when there is none.
	Page() ([]byte, error)
}

type Options struct {
	// AllowedOrigins lists the course sites that may call the chat. "*" allows any origin.
	AllowedOrigins []string
	// AdminToken protects the reports endpoint. Empty disables it.
	AdminToken string
	// RateLimitPerMinute caps chat requests per client IP.
	RateLimitPerMinute int
	// EventRateLimitPerMinute caps usage events per client IP, apart from the chat limit.
	EventRateLimitPerMinute int
	// TrustProxy reads the client IP from X-Forwarded-For (Coolify runs behind Traefik).
	TrustProxy bool
	// WidgetDir serves the built widget under /widget/. Empty disables it.
	WidgetDir string
	// Dashboard enables the admin dashboard routes. Nil leaves them out.
	Dashboard Dashboard
}

type handler struct {
	service      Service
	options      Options
	limiter      *rateLimiter
	eventLimiter *rateLimiter
}

func NewHandler(service Service, options Options) http.Handler {
	h := &handler{
		service:      service,
		options:      options,
		limiter:      newRateLimiter(options.RateLimitPerMinute, time.Now),
		eventLimiter: newRateLimiter(options.EventRateLimitPerMinute, time.Now),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/feedback/chat", h.withCORS(h.chat))
	mux.HandleFunc("OPTIONS /api/feedback/chat", h.withCORS(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.HandleFunc("POST /api/feedback/events", h.withCORS(h.recordEvent))
	mux.HandleFunc("OPTIONS /api/feedback/events", h.withCORS(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.HandleFunc("GET /api/feedback/events", h.withAdmin(h.events))
	mux.HandleFunc("GET /api/feedback/events.csv", h.withAdmin(h.eventsCSV))
	mux.HandleFunc("GET /api/feedback/reports", h.withAdmin(h.reports))
	mux.HandleFunc("GET /api/feedback/reports.csv", h.withAdmin(h.reportsCSV))
	if options.Dashboard != nil {
		mux.HandleFunc("POST /api/feedback/dashboard", h.withAdmin(h.refreshDashboard))
		mux.HandleFunc("GET /api/feedback/dashboard", h.withAdmin(h.dashboardPage))
		mux.HandleFunc("GET /api/feedback/dashboard/status", h.withAdmin(h.dashboardStatus))
		if options.AdminToken != "" {
			mux.HandleFunc("GET /dashboard", h.dashboardConsolePage)
		}
	}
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
		writeRateLimited(w, h.limiter)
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

func (h *handler) recordEvent(w http.ResponseWriter, r *http.Request) {
	if !h.eventLimiter.allow(h.clientIP(r)) {
		writeRateLimited(w, h.eventLimiter)
		return
	}
	var event feedback.Event
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxEventBytes)).Decode(&event); err != nil {
		writeError(w, http.StatusBadRequest, "invalid-request")
		return
	}
	switch err := h.service.RecordEvent(r.Context(), event); {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, feedback.ErrInvalidEvent):
		writeError(w, http.StatusBadRequest, "invalid-request")
	default:
		slog.Error("record event failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal")
	}
}

func (h *handler) events(w http.ResponseWriter, r *http.Request) {
	events, ok := h.listEvents(w, r)
	if ok {
		writeJSON(w, http.StatusOK, events)
	}
}

func (h *handler) eventsCSV(w http.ResponseWriter, r *http.Request) {
	events, ok := h.listEvents(w, r)
	if !ok {
		return
	}
	writeCSVHeaders(w, "sirvi-events", r.URL.Query().Get("courseId"))
	if err := export.WriteEventsCSV(w, events); err != nil {
		slog.Error("write events csv failed", "error", err)
	}
}

func (h *handler) listEvents(w http.ResponseWriter, r *http.Request) ([]feedback.Event, bool) {
	events, err := h.service.Events(r.Context(), r.URL.Query().Get("courseId"))
	if err != nil {
		slog.Error("list events failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal")
		return nil, false
	}
	return events, true
}

func (h *handler) reports(w http.ResponseWriter, r *http.Request) {
	reports, ok := h.listReports(w, r)
	if ok {
		writeJSON(w, http.StatusOK, reports)
	}
}

func (h *handler) reportsCSV(w http.ResponseWriter, r *http.Request) {
	reports, ok := h.listReports(w, r)
	if !ok {
		return
	}
	writeCSVHeaders(w, "sirvi-reports", r.URL.Query().Get("courseId"))
	if err := export.WriteReportsCSV(w, reports); err != nil {
		slog.Error("write reports csv failed", "error", err)
	}
}

func (h *handler) listReports(w http.ResponseWriter, r *http.Request) ([]feedback.Report, bool) {
	reports, err := h.service.Reports(r.Context(), r.URL.Query().Get("courseId"))
	if err != nil {
		slog.Error("list reports failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal")
		return nil, false
	}
	return reports, true
}

// withAdmin protects the export endpoints with the admin token. Without one they do not exist.
func (h *handler) withAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Student feedback must never sit in a browser or proxy cache, answer or not.
		w.Header().Set("Cache-Control", "no-store")
		if h.options.AdminToken == "" {
			http.NotFound(w, r)
			return
		}
		token, ok := bearerToken(r.Header.Get("Authorization"))
		if !ok || subtle.ConstantTimeCompare([]byte(token), []byte(h.options.AdminToken)) != 1 {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next(w, r)
	}
}

func (h *handler) dashboardConsolePage(w http.ResponseWriter, _ *http.Request) {
	for name, value := range consoleSecurityHeaders {
		w.Header().Set(name, value)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(dashboardConsole)
}

func (h *handler) refreshDashboard(w http.ResponseWriter, _ *http.Request) {
	// Asking again during a run is not an error: it is the same run, so the answer is the same.
	h.options.Dashboard.Start()
	h.dashboardStatus(w, nil)
}

func (h *handler) dashboardStatus(w http.ResponseWriter, _ *http.Request) {
	state, generatedAt, failure := h.options.Dashboard.Status()
	status := map[string]string{"state": state}
	if !generatedAt.IsZero() {
		status["generatedAt"] = generatedAt.UTC().Format(time.RFC3339)
	}
	if failure != "" {
		status["error"] = failure
	}
	code := http.StatusOK
	if state == "running" {
		code = http.StatusAccepted
	}
	writeJSON(w, code, status)
}

func (h *handler) dashboardPage(w http.ResponseWriter, _ *http.Request) {
	page, err := h.options.Dashboard.Page()
	switch {
	case err == nil:
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	case errors.Is(err, fs.ErrNotExist):
		writeError(w, http.StatusNotFound, "no-dashboard")
	default:
		slog.Error("read dashboard failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal")
	}
}

// writeCSVHeaders names the download after the course; any other value becomes "all" so the
// query string never reaches the header unescaped.
func writeCSVHeaders(w http.ResponseWriter, prefix, courseID string) {
	scope := "all"
	if downloadNamePattern.MatchString(courseID) {
		scope = courseID
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+prefix+"-"+scope+`.csv"`)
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

// bearerToken reads "Authorization: Bearer <token>". The scheme is case-insensitive (RFC 7235);
// a bare token without a scheme is not accepted.
func bearerToken(header string) (string, bool) {
	scheme, token, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	return token, true
}

func writeRateLimited(w http.ResponseWriter, limiter *rateLimiter) {
	w.Header().Set("Retry-After", strconv.Itoa(limiter.retryAfter()))
	writeError(w, http.StatusTooManyRequests, "rate-limited")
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
