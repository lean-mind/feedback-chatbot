package httpapi

import (
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakeDashboard struct {
	started   int
	busy      bool
	state     string
	at        time.Time
	failure   string
	page      []byte
	pageErr   error
	pageReads int
}

func (d *fakeDashboard) Start() bool {
	if d.busy {
		return false
	}
	d.started++
	d.state = "running"
	return true
}

func (d *fakeDashboard) Status() (string, time.Time, string) { return d.state, d.at, d.failure }

func (d *fakeDashboard) Page() ([]byte, error) {
	d.pageReads++
	return d.page, d.pageErr
}

func dashboardHandler(d *fakeDashboard, token string) http.Handler {
	return newTestHandler(&fakeService{}, func(o *Options) {
		o.Dashboard = d
		o.AdminToken = token
	})
}

func adminRequest(method, path string) *http.Request {
	request := httptest.NewRequest(method, path, nil)
	request.Header.Set("Authorization", "Bearer admin-secret")
	return request
}

func TestRefreshStartsOneRunAndAnswersAccepted(t *testing.T) {
	d := &fakeDashboard{}
	handler := dashboardHandler(d, "admin-secret")

	response := serve(handler, adminRequest(http.MethodPost, "/api/feedback/dashboard"))

	if response.Code != http.StatusAccepted || d.started != 1 {
		t.Fatalf("status = %d, runs = %d; want 202 and one run", response.Code, d.started)
	}
	if !strings.Contains(response.Body.String(), `"state":"running"`) {
		t.Fatalf("body = %s", response.Body)
	}

	d.busy = true
	again := serve(handler, adminRequest(http.MethodPost, "/api/feedback/dashboard"))
	if again.Code != http.StatusAccepted || d.started != 1 {
		t.Fatalf("a refresh during a run = %d with %d runs; want 202 and still one run", again.Code, d.started)
	}
}

func TestDashboardStatus(t *testing.T) {
	at := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	d := &fakeDashboard{state: "failed", at: at, failure: "synthesis-failed"}

	response := serve(dashboardHandler(d, "admin-secret"), adminRequest(http.MethodGet, "/api/feedback/dashboard/status"))

	body := response.Body.String()
	for _, want := range []string{`"state":"failed"`, `"generatedAt":"2026-12-03T10:00:00Z"`, `"error":"synthesis-failed"`} {
		if response.Code != http.StatusOK || !strings.Contains(body, want) {
			t.Fatalf("status %d, body %s; want %s", response.Code, body, want)
		}
	}

	none := serve(dashboardHandler(&fakeDashboard{state: "none"}, "admin-secret"), adminRequest(http.MethodGet, "/api/feedback/dashboard/status"))
	if strings.Contains(none.Body.String(), "generatedAt") || strings.Contains(none.Body.String(), "error") {
		t.Fatalf("an empty status must not carry a date or an error: %s", none.Body)
	}
}

func TestDashboardPage(t *testing.T) {
	d := &fakeDashboard{page: []byte("<!doctype html><title>Dashboard</title>")}
	handler := dashboardHandler(d, "admin-secret")

	response := serve(handler, adminRequest(http.MethodGet, "/api/feedback/dashboard"))

	if response.Code != http.StatusOK || response.Body.String() != string(d.page) {
		t.Fatalf("status %d, body %s", response.Code, response.Body)
	}
	if got := response.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := response.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q: student feedback must never be cached", got)
	}

	d.page, d.pageErr = nil, fs.ErrNotExist
	missing := serve(handler, adminRequest(http.MethodGet, "/api/feedback/dashboard"))
	if missing.Code != http.StatusNotFound || !strings.Contains(missing.Body.String(), "no-dashboard") {
		t.Fatalf("status %d, body %s; want 404 no-dashboard before the first run", missing.Code, missing.Body)
	}

	d.pageErr = errors.New("disk")
	broken := serve(handler, adminRequest(http.MethodGet, "/api/feedback/dashboard"))
	if broken.Code != http.StatusInternalServerError || strings.Contains(broken.Body.String(), "disk") {
		t.Fatalf("status %d, body %s; want 500 without the cause", broken.Code, broken.Body)
	}
}

func TestDashboardRoutesNeedTheAdminToken(t *testing.T) {
	routes := []struct{ method, path string }{
		{http.MethodPost, "/api/feedback/dashboard"},
		{http.MethodGet, "/api/feedback/dashboard"},
		{http.MethodGet, "/api/feedback/dashboard/status"},
	}
	for _, route := range routes {
		d := &fakeDashboard{page: []byte("secret page")}
		handler := dashboardHandler(d, "admin-secret")

		for name, header := range map[string]string{"missing": "", "wrong": "Bearer nope", "bare": "admin-secret"} {
			request := httptest.NewRequest(route.method, route.path, nil)
			if header != "" {
				request.Header.Set("Authorization", header)
			}
			response := serve(handler, request)
			if response.Code != http.StatusUnauthorized || d.started != 0 || strings.Contains(response.Body.String(), "secret page") {
				t.Fatalf("%s %s with %s token = %d, runs %d; want 401 and nothing started", route.method, route.path, name, response.Code, d.started)
			}
		}
		if got := serve(dashboardHandler(d, ""), adminRequest(route.method, route.path)).Code; got != http.StatusNotFound || d.started != 0 {
			t.Fatalf("%s %s without ADMIN_TOKEN = %d; want 404 (the routes do not exist)", route.method, route.path, got)
		}
	}
}

func TestWithoutADashboardTheRoutesDoNotExist(t *testing.T) {
	handler := newTestHandler(&fakeService{}, nil)
	for _, route := range []struct{ method, path string }{
		{http.MethodPost, "/api/feedback/dashboard"},
		{http.MethodGet, "/api/feedback/dashboard"},
		{http.MethodGet, "/api/feedback/dashboard/status"},
	} {
		if got := serve(handler, adminRequest(route.method, route.path)).Code; got != http.StatusNotFound && got != http.StatusMethodNotAllowed {
			t.Fatalf("%s %s = %d, want 404", route.method, route.path, got)
		}
	}
}

func TestTheConsolePageIsServedWithoutAnyData(t *testing.T) {
	d := &fakeDashboard{page: []byte("secret page")}
	handler := dashboardHandler(d, "admin-secret")

	response := serve(handler, httptest.NewRequest(http.MethodGet, "/dashboard", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: the page only holds the form, the data needs the token", response.Code)
	}
	if got := response.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	body := response.Body.String()
	if strings.Contains(body, "admin-secret") || strings.Contains(body, "secret page") {
		t.Fatal("the page must never carry the token or the dashboard")
	}
	if d.started != 0 || d.pageReads != 0 {
		t.Fatalf("serving the page started %d runs and read the dashboard %d times; it must touch nothing", d.started, d.pageReads)
	}
	for _, want := range []string{"/api/feedback/dashboard", "Authorization", "sandbox"} {
		if !strings.Contains(body, want) {
			t.Fatalf("the page lacks %q: it must call the API with the token in a header and show the dashboard in a sandboxed frame", want)
		}
	}
}

func TestTheConsolePageHasStrictHeaders(t *testing.T) {
	handler := dashboardHandler(&fakeDashboard{}, "admin-secret")

	response := serve(handler, httptest.NewRequest(http.MethodGet, "/dashboard", nil))

	want := map[string]string{
		"Cache-Control":   "no-store",
		"Referrer-Policy": "no-referrer",
		"X-Frame-Options": "DENY",
	}
	for name, value := range want {
		if got := response.Header().Get(name); got != value {
			t.Errorf("%s = %q, want %q", name, got, value)
		}
	}
	csp := response.Header().Get("Content-Security-Policy")
	for _, directive := range []string{"default-src 'none'", "connect-src 'self'", "frame-ancestors 'none'"} {
		if !strings.Contains(csp, directive) {
			t.Errorf("Content-Security-Policy %q lacks %q", csp, directive)
		}
	}
}

func TestTheConsolePageNeedsAnAdminTokenAndADashboard(t *testing.T) {
	withoutToken := serve(dashboardHandler(&fakeDashboard{}, ""), httptest.NewRequest(http.MethodGet, "/dashboard", nil))
	if withoutToken.Code != http.StatusNotFound {
		t.Fatalf("without ADMIN_TOKEN = %d, want 404: there is nothing to sign in to", withoutToken.Code)
	}
	withoutDashboard := serve(newTestHandler(&fakeService{}, nil), httptest.NewRequest(http.MethodGet, "/dashboard", nil))
	if withoutDashboard.Code != http.StatusNotFound {
		t.Fatalf("without a dashboard = %d, want 404", withoutDashboard.Code)
	}
}
