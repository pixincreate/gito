package github

import (
	"context"
	"fmt"
	"strings"

	"github.com/pixincreate/gito/internal/command"
)

// API runs gh api and returns the response without decoding it.
func API(ctx context.Context, args ...string) ([]byte, error) {
	return command.Output(ctx, "gh", append([]string{"api"}, args...)...)
}

type ghClient struct {
	restClient
	run func(...string) ([]byte, error)
}

// NewGHClient uses the credentials configured for gh.
func NewGHClient(ctx context.Context) Client {
	c := ghClient{run: func(args ...string) ([]byte, error) {
		return command.Output(ctx, "gh", args...)
	}}
	c.request = func(method, endpoint, accept string, fields map[string]string) ([]byte, error) {
		args := []string{"-X", method, "-H", "Accept: " + accept, "-H", "X-GitHub-Api-Version: " + apiVersion}
		for key, value := range fields {
			args = append(args, "-f", key+"="+value)
		}
		return API(ctx, append(args, endpoint)...)
	}
	return c
}

// Use gh pr create to set labels, assignees, and reviewers in one command.
func (c ghClient) CreatePullRequest(repo string, pr PullRequest) (*PullRequest, error) {
	args := []string{"pr", "create", "--repo", repo, "--title", pr.Title}
	if pr.Body != "" {
		args = append(args, "--body", pr.Body)
	}
	if pr.Base.Ref != "" {
		args = append(args, "--base", pr.Base.Ref)
	}
	if pr.Head.Ref != "" {
		args = append(args, "--head", pr.Head.Ref)
	}
	for _, label := range pr.Labels {
		args = append(args, "--label", label)
	}
	for _, assignee := range pr.Assignees {
		args = append(args, "--assignee", assignee)
	}
	for _, reviewer := range pr.Reviewers {
		args = append(args, "--reviewer", reviewer)
	}
	out, err := c.run(args...)
	if err != nil {
		return nil, fmt.Errorf("gh pr create failed: %w", err)
	}
	return &PullRequest{HTMLURL: strings.TrimSpace(string(out))}, nil
}
