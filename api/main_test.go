package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuditWorkflowStat(t *testing.T) {
	mux := newMux()
	body, _ := json.Marshal(WorkflowRunStat{
		Workflow:  "ci.yml",
		Runner:    "macos-latest",
		TotalRuns: 100,
		FlakyRuns: 20,
		AvgMin:    10,
		RetryMin:  150,
		UsesCache: false,
	})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/ci/audit", bytes.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var out WorkflowAuditResult
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.FlakinessRatePct != 20.0 || out.MonthlySpendUSD != 80.0 || out.Severity != "high" {
		t.Fatalf("unexpected audit output: %+v", out)
	}

	bad, _ := json.Marshal(WorkflowRunStat{
		Workflow: "ci.yml", Runner: "unknown-runner", TotalRuns: 10, FlakyRuns: 0, AvgMin: 5,
	})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/ci/audit", bytes.NewReader(bad)))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for unknown runner, got %d", rec.Code)
	}
}
