package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"sync/atomic"
	"time"
)

// Published GitHub Actions standard hosted runner per-minute USD rates.
var runnerRateUSDPerMin = map[string]float64{
	"ubuntu-latest":  0.008,
	"ubuntu-4-core":  0.016,
	"windows-latest": 0.016,
	"macos-latest":   0.080,
}

type WorkflowRunStat struct {
	Workflow    string  `json:"workflow"`
	Runner      string  `json:"runner"`
	TotalRuns   int     `json:"total_runs"`
	FlakyRuns   int     `json:"flaky_runs"`
	AvgMin      float64 `json:"avg_min"`
	RetryMin    float64 `json:"retry_min"`
	UsesCache   bool    `json:"uses_cache"`
}

type WorkflowAuditResult struct {
	Workflow           string  `json:"workflow"`
	FlakinessRatePct   float64 `json:"flakiness_rate_pct"`
	MonthlySpendUSD    float64 `json:"monthly_spend_usd"`
	WastedRetryUSD     float64 `json:"wasted_retry_usd"`
	EstCacheSavingsUSD float64 `json:"est_cache_savings_usd"`
	Severity           string  `json:"severity"`
}

var (
	ciAuditsTotal        atomic.Int64
	ciWasteCentsDetected atomic.Int64
)

func auditWorkflowStat(s WorkflowRunStat) (WorkflowAuditResult, error) {
	if s.Workflow == "" {
		return WorkflowAuditResult{}, fmt.Errorf("workflow name is required")
	}
	rate, ok := runnerRateUSDPerMin[s.Runner]
	if !ok {
		return WorkflowAuditResult{}, fmt.Errorf("unsupported runner %q", s.Runner)
	}
	if s.TotalRuns <= 0 || s.FlakyRuns < 0 || s.FlakyRuns > s.TotalRuns {
		return WorkflowAuditResult{}, fmt.Errorf("invalid run counts for %q", s.Workflow)
	}
	if math.IsNaN(s.AvgMin) || math.IsInf(s.AvgMin, 0) || s.AvgMin <= 0 || math.IsNaN(s.RetryMin) || math.IsInf(s.RetryMin, 0) || s.RetryMin < 0 {
		return WorkflowAuditResult{}, fmt.Errorf("invalid duration metrics for %q", s.Workflow)
	}

	flakyPct := math.Round((float64(s.FlakyRuns)/float64(s.TotalRuns))*10000) / 100
	spend := math.Round((float64(s.TotalRuns)*s.AvgMin*rate)*100) / 100
	retryWaste := math.Round((s.RetryMin*rate)*100) / 100
	cacheSavings := 0.0
	if !s.UsesCache {
		cacheSavings = math.Round((spend*0.20)*100) / 100
	}

	sev := "low"
	if flakyPct >= 15 || retryWaste+cacheSavings >= 50 {
		sev = "high"
	} else if flakyPct >= 5 || retryWaste+cacheSavings >= 15 {
		sev = "medium"
	}

	return WorkflowAuditResult{
		Workflow:           s.Workflow,
		FlakinessRatePct:   flakyPct,
		MonthlySpendUSD:    spend,
		WastedRetryUSD:     retryWaste,
		EstCacheSavingsUSD: cacheSavings,
		Severity:           sev,
	}, nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	registerWebRoutes(mux)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "runburn-ci-api"})
	})
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = fmt.Fprintf(w,
			"# HELP runburn_ci_audits_total Total GitHub Actions CI audits completed\n# TYPE runburn_ci_audits_total counter\nrunburn_ci_audits_total %d\n# HELP runburn_ci_waste_cents_detected_total Estimated CI waste in USD cents\n# TYPE runburn_ci_waste_cents_detected_total counter\nrunburn_ci_waste_cents_detected_total %d\n",
			ciAuditsTotal.Load(), ciWasteCentsDetected.Load(),
		)
	})
	mux.HandleFunc("POST /api/ci/audit", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		var stat WorkflowRunStat
		if err := json.NewDecoder(r.Body).Decode(&stat); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
			return
		}
		res, err := auditWorkflowStat(stat)
		if err != nil {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
			return
		}
		ciAuditsTotal.Add(1)
		ciWasteCentsDetected.Add(int64(math.Round((res.WastedRetryUSD + res.EstCacheSavingsUSD) * 100)))
		writeJSON(w, http.StatusOK, res)
	})
	return mux
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8096"
	}
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           newMux(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
	}
	log.Printf("runburn-ci-api listening on :%s", port)
	log.Fatal(srv.ListenAndServe())
}
