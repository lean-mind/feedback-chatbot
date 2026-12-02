package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/leanmind/sirvi-feedback/internal/feedback"
)

const validBody = `{"context":{"moment":"course-start","courseId":"agentes-java"},
	"messages":[{"role":"user","content":"Quiero aprender agentes"}]}`

type fakeService struct {
	turn       feedback.Turn
	err        error
	got        feedback.Conversation
	reports    []feedback.Report
	listCourse string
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
