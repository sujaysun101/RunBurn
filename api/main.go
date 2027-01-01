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

type RunSample struct {
	DistanceKm  float64 `json:"distance_km"`
	DurationSec int     `json:"duration_sec"`
	AvgHR       int     `json:"avg_hr"`
	ElevationM  float64 `json:"elevation_m"`
}

type RunSummary struct {
	PaceSecPerKm float64 `json:"pace_sec_per_km"`
	EffortLoad   float64 `json:"effort_load"`
}

var ingestedRuns atomic.Int64

func validateAndSummarize(s RunSample) (RunSummary, error) {
	if math.IsNaN(s.DistanceKm) || math.IsInf(s.DistanceKm, 0) || s.DistanceKm <= 0 || s.DistanceKm > 500 {
		return RunSummary{}, fmt.Errorf("distance_km must be finite and in (0, 500]")
	}
	if s.DurationSec <= 0 || s.DurationSec > 86400*3 {
		return RunSummary{}, fmt.Errorf("duration_sec out of bounds")
	}
	if s.AvgHR < 0 || s.AvgHR > 240 {
		return RunSummary{}, fmt.Errorf("avg_hr must be in [0, 240]")
	}
	if math.IsNaN(s.ElevationM) || math.IsInf(s.ElevationM, 0) || s.ElevationM < -500 || s.ElevationM > 20000 {
		return RunSummary{}, fmt.Errorf("elevation_m out of bounds")
	}
	pace := math.Round((float64(s.DurationSec)/s.DistanceKm)*100) / 100
	load := math.Round((float64(s.DurationSec)/60.0)*(math.Max(1.0, float64(s.AvgHR)/120.0))*100) / 100
	return RunSummary{PaceSecPerKm: pace, EffortLoad: load}, nil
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
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "runburn-api"})
	})
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = fmt.Fprintf(w, "# HELP runburn_ingested_runs_total Validated run telemetry entries\n# TYPE runburn_ingested_runs_total counter\nrunburn_ingested_runs_total %d\n", ingestedRuns.Load())
	})
	mux.HandleFunc("POST /api/runs/summarize", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		var sample RunSample
		if err := json.NewDecoder(r.Body).Decode(&sample); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
			return
		}
		summary, err := validateAndSummarize(sample)
		if err != nil {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
			return
		}
		ingestedRuns.Add(1)
		writeJSON(w, http.StatusOK, summary)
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
	log.Printf("runburn-api listening on :%s", port)
	log.Fatal(srv.ListenAndServe())
}
