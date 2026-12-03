package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
)

const validBody = `{"context":{"moment":"course-start","courseId":"agentes-java"},
	"messages":[{"role":"user","content":"Quiero aprender agentes"}]}`

type fakeService struct {
	turn       feedback.Turn
	err        error
	got        feedback.Conversation
	reports    []feedback.Report
	listCourse string
	events     []feedback.Event
	eventErr   error
}

func (s *fakeService) RecordEvent(_ context.Context, event feedback.Event) error {
	if s.eventErr != nil {
		return s.eventErr
	}
	s.events = append(s.events, event)
	return nil
}

func (s *fakeService) Events(_ context.Context, courseID string) ([]feedback.Event, error) {
	s.listCourse = courseID
	return s.events, nil
}

func (s *fakeService) Reply(_ context.Context, conversation feedback.Conversation) (feedback.Turn, error) {
	s.got = conversation
	return s.turn, s.err
}

func (s *fakeService) Reports(_ context.Context, courseID string) ([]feedback.Report, error) {
	s.listCourse = courseID
	return s.reports, nil
}

func newTestHandler(service *fakeService, mutate func(*Options)) http.Handler {
	options := Options{
		AllowedOrigins:     []string{"https://curso.leanmind.es"},
		AdminToken:         "admin-secret",
		RateLimitPerMinute: 100,
	}
	if mutate != nil {
		mutate(&options)
	}
	return NewHandler(service, options)
}

func chatRequest(body, origin string) *http.Request {
	request := httptest.NewRequest(http.MethodPost, "/api/feedback/chat", strings.NewReader(body))
	if origin != "" {
		request.Header.Set("Origin", origin)
	}
	return request
}

func serve(handler http.Handler, request *http.Request) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestChatReturnsTheTurnToAnAllowedOrigin(t *testing.T) {
	service := &fakeService{turn: feedback.Turn{Reply: "¡Genial!"}}
	response := serve(newTestHandler(service, nil), chatRequest(validBody, "https://curso.leanmind.es"))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", response.Code, response.Body)
	}
	if got := response.Header().Get("Access-Control-Allow-Origin"); got != "https://curso.leanmind.es" {
		t.Fatalf("Access-Control-Allow-Origin = %q", got)
	}
	var turn feedback.Turn
	if err := json.Unmarshal(response.Body.Bytes(), &turn); err != nil || turn.Reply != "¡Genial!" {
		t.Fatalf("turn = %+v err %v", turn, err)
	}
	if service.got.Context.CourseID != "agentes-java" || len(service.got.Messages) != 1 {
		t.Fatalf("service got %+v", service.got)
	}
}

func TestChatMapsFailuresToStatusCodes(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		wantError  string
	}{
		{name: "malformed json", body: "{", wantStatus: http.StatusBadRequest, wantError: "invalid-request"},
		{name: "oversized body", body: `{"x":"` + strings.Repeat("a", maxBodyBytes) + `"}`, wantStatus: http.StatusRequestEntityTooLarge, wantError: "request-too-large"},
		{name: "invalid conversation", body: validBody, err: feedback.ErrInvalidConversation, wantStatus: http.StatusBadRequest, wantError: "invalid-request"},
		{name: "model unavailable", body: validBody, err: feedback.ErrModelUnavailable, wantStatus: http.StatusBadGateway, wantError: "upstream"},
		{name: "invalid model output", body: validBody, err: feedback.ErrInvalidModelOutput, wantStatus: http.StatusBadGateway, wantError: "invalid-model-output"},
		{name: "unexpected failure", body: validBody, err: errors.New("disk full"), wantStatus: http.StatusInternalServerError, wantError: "internal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := serve(newTestHandler(&fakeService{err: tt.err}, nil), chatRequest(tt.body, ""))
			if response.Code != tt.wantStatus || !strings.Contains(response.Body.String(), tt.wantError) {
				t.Fatalf("got %d %s, want %d %s", response.Code, response.Body, tt.wantStatus, tt.wantError)
			}
		})
	}
}

func TestCORS(t *testing.T) {
	t.Run("preflight from an allowed origin", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodOptions, "/api/feedback/chat", nil)
		request.Header.Set("Origin", "https://curso.leanmind.es")
		response := serve(newTestHandler(&fakeService{}, nil), request)

		if response.Code != http.StatusNoContent {
			t.Fatalf("status = %d", response.Code)
		}
		if response.Header().Get("Access-Control-Allow-Methods") != "POST, OPTIONS" {
			t.Fatalf("headers = %v", response.Header())
		}
	})

	t.Run("requests from other origins are rejected before calling the model", func(t *testing.T) {
		service := &fakeService{}
		response := serve(newTestHandler(service, nil), chatRequest(validBody, "https://evil.example"))

		if response.Code != http.StatusForbidden || service.got.Context.CourseID != "" {
			t.Fatalf("status = %d, service called = %v", response.Code, service.got.Context.CourseID != "")
		}
		if response.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Fatal("disallowed origin received CORS headers")
		}
	})

	t.Run("wildcard allows any origin", func(t *testing.T) {
		handler := newTestHandler(&fakeService{}, func(o *Options) { o.AllowedOrigins = []string{"*"} })
		response := serve(handler, chatRequest(validBody, "https://otro-curso.example"))
		if response.Code != http.StatusOK {
			t.Fatalf("status = %d", response.Code)
		}
	})
}

func TestChatIsRateLimitedPerClientIP(t *testing.T) {
	handler := newTestHandler(&fakeService{}, func(o *Options) {
		o.RateLimitPerMinute = 2
		o.TrustProxy = true
	})
	send := func(forwardedFor string) int {
		request := chatRequest(validBody, "")
		request.Header.Set("X-Forwarded-For", forwardedFor)
		return serve(handler, request).Code
	}

	if send("1.1.1.1, 10.0.0.1") != http.StatusOK || send("2.2.2.2, 10.0.0.1") != http.StatusOK {
		t.Fatal("first requests should pass")
	}
	if code := send("3.3.3.3, 10.0.0.1"); code != http.StatusTooManyRequests {
		t.Fatalf("third request from the same proxied client = %d, want 429", code)
	}
	if code := send("10.0.0.2"); code != http.StatusOK {
		t.Fatalf("another client = %d, want 200", code)
	}
}

func TestRateLimitWindowResets(t *testing.T) {
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	limiter := newRateLimiter(1, func() time.Time { return now })

	if !limiter.allow("ip") || limiter.allow("ip") {
		t.Fatal("expected one request per window")
	}
	now = now.Add(time.Minute)
	if !limiter.allow("ip") {
		t.Fatal("window should reset after a minute")
	}
}

func TestReports(t *testing.T) {
	reports := []feedback.Report{{CourseID: "agentes-java", Summary: "Bien"}}
	tests := []struct {
		name       string
		token      string
		adminToken string
		wantStatus int
	}{
		{name: "valid admin token", token: "Bearer admin-secret", adminToken: "admin-secret", wantStatus: http.StatusOK},
		{name: "missing token", adminToken: "admin-secret", wantStatus: http.StatusUnauthorized},
		{name: "wrong token", token: "Bearer nope", adminToken: "admin-secret", wantStatus: http.StatusUnauthorized},
		{name: "disabled without admin token", token: "Bearer ", adminToken: "", wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &fakeService{reports: reports}
			handler := newTestHandler(service, func(o *Options) { o.AdminToken = tt.adminToken })
			request := httptest.NewRequest(http.MethodGet, "/api/feedback/reports?courseId=agentes-java", nil)
			if tt.token != "" {
				request.Header.Set("Authorization", tt.token)
			}
			response := serve(handler, request)

			if response.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, tt.wantStatus)
			}
			if tt.wantStatus == http.StatusOK {
				if service.listCourse != "agentes-java" || !strings.Contains(response.Body.String(), "Bien") {
					t.Fatalf("course = %q body = %s", service.listCourse, response.Body)
				}
			}
		})
	}
}

func TestAdminTokenMustUseTheBearerScheme(t *testing.T) {
	tests := []struct {
		name, header string
		want         int
	}{
		{"bearer", "Bearer admin-secret", http.StatusOK},
		{"scheme is case-insensitive", "bearer admin-secret", http.StatusOK},
		{"bare token without a scheme", "admin-secret", http.StatusUnauthorized},
		{"another scheme", "Basic admin-secret", http.StatusUnauthorized},
		{"extra space before the token", "Bearer  admin-secret", http.StatusUnauthorized},
		{"scheme only", "Bearer", http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := newTestHandler(&fakeService{}, nil)
			request := httptest.NewRequest(http.MethodGet, "/api/feedback/reports", nil)
			request.Header.Set("Authorization", tt.header)
			if code := serve(handler, request).Code; code != tt.want {
				t.Fatalf("Authorization %q = %d, want %d", tt.header, code, tt.want)
			}
		})
	}
}

func TestAdminResponsesAreNeverCached(t *testing.T) {
	for _, path := range []string{"/api/feedback/reports", "/api/feedback/reports.csv", "/api/feedback/events", "/api/feedback/events.csv"} {
		for _, token := range []string{"Bearer admin-secret", "Bearer wrong"} {
			handler := newTestHandler(&fakeService{}, nil)
			request := httptest.NewRequest(http.MethodGet, path, nil)
			request.Header.Set("Authorization", token)
			response := serve(handler, request)
			if got := response.Header().Get("Cache-Control"); got != "no-store" {
				t.Errorf("%s with %q (status %d): Cache-Control = %q, want no-store", path, token, response.Code, got)
			}
		}
	}
}

func TestRateLimitedAnswersSayWhenToRetry(t *testing.T) {
	handler := newTestHandler(&fakeService{}, func(o *Options) { o.RateLimitPerMinute = 1 })
	serve(handler, chatRequest(validBody, ""))
	response := serve(handler, chatRequest(validBody, ""))

	if response.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", response.Code)
	}
	seconds, err := strconv.Atoi(response.Header().Get("Retry-After"))
	if err != nil || seconds < 1 || seconds > 60 {
		t.Fatalf("Retry-After = %q, want whole seconds between 1 and 60", response.Header().Get("Retry-After"))
	}
}

func TestHealthAndWidgetAssets(t *testing.T) {
	widgetDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(widgetDir, "sirvi-feedback.js"), []byte("console.log('sirvi')"), 0o600); err != nil {
		t.Fatal(err)
	}
	handler := newTestHandler(&fakeService{}, func(o *Options) { o.WidgetDir = widgetDir })

	health := serve(handler, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if health.Code != http.StatusOK {
		t.Fatalf("healthz = %d", health.Code)
	}

	asset := serve(handler, httptest.NewRequest(http.MethodGet, "/widget/sirvi-feedback.js", nil))
	if asset.Code != http.StatusOK || !strings.Contains(asset.Body.String(), "sirvi") {
		t.Fatalf("widget = %d %s", asset.Code, asset.Body)
	}
	if asset.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatal("widget script must be loadable from any course page")
	}
}

func TestReportsCSV(t *testing.T) {
	reports := []feedback.Report{{ConversationID: "conv-1", CourseID: "agentes-java", Summary: "Bien",
		Concerns: []feedback.Item{{Text: "Ritmo", Topic: feedback.TopicPacing}}}}

	t.Run("exports one row per item for the admin", func(t *testing.T) {
		service := &fakeService{reports: reports}
		request := httptest.NewRequest(http.MethodGet, "/api/feedback/reports.csv?courseId=agentes-java", nil)
		request.Header.Set("Authorization", "Bearer admin-secret")
		response := serve(newTestHandler(service, nil), request)

		if response.Code != http.StatusOK || service.listCourse != "agentes-java" {
			t.Fatalf("status = %d course = %q", response.Code, service.listCourse)
		}
		if got := response.Header().Get("Content-Type"); got != "text/csv; charset=utf-8" {
			t.Fatalf("Content-Type = %q", got)
		}
		if !strings.Contains(response.Header().Get("Content-Disposition"), "sirvi-reports-agentes-java.csv") {
			t.Fatalf("Content-Disposition = %q", response.Header().Get("Content-Disposition"))
		}
		if !strings.Contains(response.Body.String(), "conv-1") || !strings.Contains(response.Body.String(), "pacing") {
			t.Fatalf("body = %s", response.Body)
		}
	})

	t.Run("requires the admin token", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodGet, "/api/feedback/reports.csv", nil)
		if code := serve(newTestHandler(&fakeService{}, nil), request).Code; code != http.StatusUnauthorized {
			t.Fatalf("status = %d", code)
		}
	})
}

const validEvent = `{"type":"invitation-shown","courseId":"agentes-java","learnerId":"1ea7e700-aaaa-4bbb",
	"moment":"course-start"}`

func eventRequest(body, origin string) *http.Request {
	request := httptest.NewRequest(http.MethodPost, "/api/feedback/events", strings.NewReader(body))
	if origin != "" {
		request.Header.Set("Origin", origin)
	}
	return request
}

func TestEvents(t *testing.T) {
	t.Run("records an event from an allowed course site", func(t *testing.T) {
		service := &fakeService{}
		response := serve(newTestHandler(service, nil), eventRequest(validEvent, "https://curso.leanmind.es"))

		if response.Code != http.StatusNoContent || len(service.events) != 1 {
			t.Fatalf("status = %d events = %+v", response.Code, service.events)
		}
		if service.events[0].Type != feedback.EventInvitationShown || service.events[0].CourseID != "agentes-java" {
			t.Fatalf("event = %+v", service.events[0])
		}
		if response.Header().Get("Access-Control-Allow-Origin") != "https://curso.leanmind.es" {
			t.Fatal("missing CORS header")
		}
	})

	t.Run("rejects other origins, invalid events and malformed bodies", func(t *testing.T) {
		tests := []struct {
			name    string
			request *http.Request
			service *fakeService
			want    int
		}{
			{name: "foreign origin", request: eventRequest(validEvent, "https://evil.example"), service: &fakeService{}, want: http.StatusForbidden},
			{name: "invalid event", request: eventRequest(validEvent, ""), service: &fakeService{eventErr: feedback.ErrInvalidEvent}, want: http.StatusBadRequest},
			{name: "malformed body", request: eventRequest("{", ""), service: &fakeService{}, want: http.StatusBadRequest},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				if code := serve(newTestHandler(tt.service, nil), tt.request).Code; code != tt.want {
					t.Fatalf("status = %d, want %d", code, tt.want)
				}
			})
		}
	})

	t.Run("has its own rate limit so page views do not block the chat", func(t *testing.T) {
		handler := newTestHandler(&fakeService{}, func(o *Options) {
			o.RateLimitPerMinute = 1
			o.EventRateLimitPerMinute = 2
		})
		for i, want := range []int{http.StatusNoContent, http.StatusNoContent, http.StatusTooManyRequests} {
			if code := serve(handler, eventRequest(validEvent, "")).Code; code != want {
				t.Fatalf("event %d status = %d, want %d", i+1, code, want)
			}
		}
		if code := serve(handler, chatRequest(validBody, "")).Code; code != http.StatusOK {
			t.Fatalf("chat status = %d after events, want 200", code)
		}
	})

	t.Run("exports events as JSON and CSV for the admin", func(t *testing.T) {
		service := &fakeService{events: []feedback.Event{{Type: feedback.EventChatOpened, CourseID: "agentes-java"}}}
		handler := newTestHandler(service, nil)
		for _, path := range []string{"/api/feedback/events?courseId=agentes-java", "/api/feedback/events.csv?courseId=agentes-java"} {
			request := httptest.NewRequest(http.MethodGet, path, nil)
			request.Header.Set("Authorization", "Bearer admin-secret")
			response := serve(handler, request)
			if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "chat-opened") {
				t.Fatalf("%s = %d %s", path, response.Code, response.Body)
			}
			unauthorized := serve(handler, httptest.NewRequest(http.MethodGet, path, nil))
			if unauthorized.Code != http.StatusUnauthorized {
				t.Fatalf("%s without token = %d", path, unauthorized.Code)
			}
		}
	})
}
