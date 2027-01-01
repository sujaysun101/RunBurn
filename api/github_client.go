package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// GitHubWorkflowRun models the relevant subset of GitHub Actions REST API runs payload.
type GitHubWorkflowRun struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	Conclusion string    `json:"conclusion"`
	RunAttempt int       `json:"run_attempt"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type GitHubRunsResponse struct {
	TotalCount   int                 `json:"total_count"`
	WorkflowRuns []GitHubWorkflowRun `json:"workflow_runs"`
}

// GitHubActionsClient fetches workflow run telemetry over HTTPS with explicit timeouts.
type GitHubActionsClient struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

func NewGitHubActionsClient(token string) *GitHubActionsClient {
	return &GitHubActionsClient{
		BaseURL: "https://api.github.com",
		Token:   strings.TrimSpace(token),
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *GitHubActionsClient) ListWorkflowRuns(ctx context.Context, owner, repo string, perPage int) (*GitHubRunsResponse, error) {
	if strings.TrimSpace(owner) == "" || strings.TrimSpace(repo) == "" {
		return nil, fmt.Errorf("owner and repo are required")
	}
	if perPage <= 0 || perPage > 100 {
		perPage = 50
	}
	u := fmt.Sprintf("%s/repos/%s/%s/actions/runs?per_page=%d",
		strings.TrimRight(c.BaseURL, "/"),
		url.PathEscape(owner),
		url.PathEscape(repo),
		perPage,
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github api returned status %d", resp.StatusCode)
	}
	var out GitHubRunsResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return &out, nil
}
