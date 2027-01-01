package main

import (
	"embed"
	"html/template"
	"math"
	"net/http"
	"strconv"
	"strings"
)

//go:embed templates/*.html
var webTemplatesFS embed.FS

var webTemplates = template.Must(template.ParseFS(webTemplatesFS, "templates/*.html"))

type YAMLFinding struct {
	Severity string
	RuleID   string
	Message  string
}

type FlakinessPageData struct {
	HasResult   bool
	Error       string
	Runner      string
	TotalRuns   string
	FlakyRuns   string
	AvgMin      string
	FlakyPct    float64
	WastedMin   float64
	WastedUSD   float64
}

type ScannerPageData struct {
	HasResult bool
	Error     string
	YAML      string
	Findings  []YAMLFinding
}

func scanWorkflowYAML(yamlText string) []YAMLFinding {
	findings := make([]YAMLFinding, 0)
	if !strings.Contains(yamlText, "timeout-minutes:") {
		findings = append(findings, YAMLFinding{"medium", "MISSING_TIMEOUT", "No timeout-minutes set; stalled jobs can burn up to 360 minutes."})
	}
	if !strings.Contains(yamlText, "concurrency:") {
		findings = append(findings, YAMLFinding{"medium", "MISSING_CONCURRENCY", "No concurrency block; superseded pushes keep burning runner minutes."})
	}
	if !strings.Contains(yamlText, "actions/cache") && !strings.Contains(yamlText, "cache:") {
		findings = append(findings, YAMLFinding{"medium", "MISSING_CACHE", "No dependency caching detected; repeated installs inflate spend."})
	}
	if strings.Contains(yamlText, "macos-latest") {
		findings = append(findings, YAMLFinding{"high", "EXPENSIVE_MACOS_RUNNER", "Uses macos-latest (10x ubuntu-latest per-minute rate)."})
	}
	if strings.Contains(yamlText, "pull_request_target") {
		findings = append(findings, YAMLFinding{"high", "PR_TARGET_RISK", "Uses pull_request_target; verify untrusted PR code is never executed with secrets."})
	}
	return findings
}

func registerWebRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		_ = webTemplates.ExecuteTemplate(w, "index.html", nil)
	})

	mux.HandleFunc("POST /ui/scan", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 256<<10)
		_ = r.ParseForm()
		yamlText := r.FormValue("yaml")
		data := ScannerPageData{YAML: yamlText}
		if strings.TrimSpace(yamlText) == "" {
			data.Error = "Paste a GitHub Actions workflow YAML to audit."
		} else {
			data.HasResult = true
			data.Findings = scanWorkflowYAML(yamlText)
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = webTemplates.ExecuteTemplate(w, "scan_result.html", data)
	})

	mux.HandleFunc("POST /ui/flakiness", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		runner := r.FormValue("runner")
		totalS := r.FormValue("total_runs")
		flakyS := r.FormValue("flaky_runs")
		avgS := r.FormValue("avg_min")
		data := FlakinessPageData{Runner: runner, TotalRuns: totalS, FlakyRuns: flakyS, AvgMin: avgS}

		rate, ok := runnerRateUSDPerMin[runner]
		total, err1 := strconv.Atoi(totalS)
		flaky, err2 := strconv.Atoi(flakyS)
		avg, err3 := strconv.ParseFloat(avgS, 64)
		if !ok || err1 != nil || err2 != nil || err3 != nil || total <= 0 || flaky < 0 || flaky > total || avg <= 0 || math.IsNaN(avg) || math.IsInf(avg, 0) {
			data.Error = "Enter valid positive numbers and a supported GitHub Actions runner."
		} else {
			data.HasResult = true
			data.FlakyPct = math.Round((float64(flaky)/float64(total))*10000) / 100
			data.WastedMin = math.Round((float64(flaky)*avg)*100) / 100
			data.WastedUSD = math.Round((data.WastedMin*rate)*100) / 100
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = webTemplates.ExecuteTemplate(w, "flakiness_result.html", data)
	})
}
