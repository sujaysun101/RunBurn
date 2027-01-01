package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestGoWebFrontendRoutes(t *testing.T) {
	mux := newMux()

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Workflow Cost Scanner") {
		t.Fatalf("expected landing page 200, got %d", rec.Code)
	}

	form := url.Values{"yaml": {"jobs:\n  build:\n    runs-on: macos-latest\n"}}
	req := httptest.NewRequest(http.MethodPost, "/ui/scan", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "EXPENSIVE_MACOS_RUNNER") {
		t.Fatalf("expected EXPENSIVE_MACOS_RUNNER finding, got %d", rec.Code)
	}

	calc := url.Values{"runner": {"macos-latest"}, "total_runs": {"200"}, "flaky_runs": {"25"}, "avg_min": {"8.5"}}
	req = httptest.NewRequest(http.MethodPost, "/ui/flakiness", strings.NewReader(calc.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "$17.00") {
		t.Fatalf("expected $17.00 wasted spend, got %d", rec.Code)
	}
}
