package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"
)

func csvSafe(val string) string {
	if val != "" {
		switch val[0] {
		case '=', '+', '-', '@', '\t', '\r':
			return "'" + val
		}
	}
	return val
}

func RenderAuditCSV(results []WorkflowAuditResult) (string, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"workflow", "severity", "flakiness_rate_pct", "monthly_spend_usd", "wasted_retry_usd", "est_cache_savings_usd"}); err != nil {
		return "", err
	}
	for _, r := range results {
		row := []string{
			csvSafe(r.Workflow),
			csvSafe(r.Severity),
			fmt.Sprintf("%.2f", r.FlakinessRatePct),
			fmt.Sprintf("%.2f", r.MonthlySpendUSD),
			fmt.Sprintf("%.2f", r.WastedRetryUSD),
			fmt.Sprintf("%.2f", r.EstCacheSavingsUSD),
		}
		if err := w.Write(row); err != nil {
			return "", err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func RenderAuditMarkdown(results []WorkflowAuditResult) string {
	var b strings.Builder
	b.WriteString("# RunBurn CI Waste Report\n\n")
	b.WriteString("| Workflow | Severity | Flakiness % | Monthly Spend | Retry Waste | Est. Cache Savings |\n")
	b.WriteString("|---|---|---:|---:|---:|---:|\n")
	for _, r := range results {
		fmt.Fprintf(&b, "| %s | %s | %.2f%% | $%.2f | $%.2f | $%.2f |\n",
			r.Workflow, r.Severity, r.FlakinessRatePct, r.MonthlySpendUSD, r.WastedRetryUSD, r.EstCacheSavingsUSD)
	}
	return b.String()
}
