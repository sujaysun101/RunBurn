package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSummarizeRunSample(t *testing.T) {
	mux := newMux()
	body, _ := json.Marshal(RunSample{DistanceKm: 10.0, DurationSec: 3000, AvgHR: 150, ElevationM: 80})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/runs/summarize", bytes.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var out RunSummary
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.PaceSecPerKm != 300.0 {
		t.Fatalf("expected 300 sec/km, got %v", out.PaceSecPerKm)
	}

	bad, _ := json.Marshal(RunSample{DistanceKm: -5, DurationSec: 3000, AvgHR: 150})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/runs/summarize", bytes.NewReader(bad)))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", rec.Code)
	}
}
