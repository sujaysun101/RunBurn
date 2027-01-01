package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestListWorkflowRuns(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/sujaysun101/RunBurn/actions/runs" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Fatalf("missing bearer token header")
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(GitHubRunsResponse{
			TotalCount: 1,
			WorkflowRuns: []GitHubWorkflowRun{
				{
					ID:         42,
					Name:       "CI",
					Conclusion: "success",
					RunAttempt: 2,
					CreatedAt:  time.Now().Add(-5 * time.Minute),
					UpdatedAt:  time.Now(),
				},
			},
		})
	}))
	defer srv.Close()

	client := NewGitHubActionsClient("test-token")
	client.BaseURL = srv.URL
	resp, err := client.ListWorkflowRuns(context.Background(), "sujaysun101", "RunBurn", 25)
	if err != nil {
		t.Fatal(err)
	}
	if resp.TotalCount != 1 || len(resp.WorkflowRuns) != 1 || resp.WorkflowRuns[0].RunAttempt != 2 {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if _, err := client.ListWorkflowRuns(context.Background(), "", "RunBurn", 25); err == nil {
		t.Fatal("expected error for blank owner")
	}
}
