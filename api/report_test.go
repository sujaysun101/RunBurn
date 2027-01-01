package main

import (
	"strings"
	"testing"
)

func TestRenderAuditReports(t *testing.T) {
	items := []WorkflowAuditResult{
		{
			Workflow:           "=cmd|bad",
			Severity:           "high",
			FlakinessRatePct:   12.5,
			MonthlySpendUSD:    80.0,
			WastedRetryUSD:     12.0,
			EstCacheSavingsUSD: 16.0,
		},
	}
	csvOut, err := RenderAuditCSV(items)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(csvOut, "'=cmd|bad") {
		t.Fatalf("expected formula neutralization in CSV, got %s", csvOut)
	}
	mdOut := RenderAuditMarkdown(items)
	if !strings.Contains(mdOut, "RunBurn CI Waste Report") || !strings.Contains(mdOut, "$80.00") {
		t.Fatalf("unexpected markdown report: %s", mdOut)
	}
}
