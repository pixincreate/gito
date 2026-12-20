package github

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/pixincreate/gito/internal/command"
)

// NewCurlClient uses curl and a GitHub access token for REST requests.
func NewCurlClient(ctx context.Context, token string) Client {
	request := func(method, endpoint, accept string, fields map[string]string) ([]byte, error) {
		args := []string{
			"-L", "--no-progress-meter", "-w", "\n%{http_code}", "-X", method,
			"-H", "Accept: " + accept,
			"-H", "Authorization: Bearer " + token,
			"-H", "X-GitHub-Api-Version: " + apiVersion,
		}
		if fields != nil {
			body, err := json.Marshal(fields)
			if err != nil {
				return nil, fmt.Errorf("failed to marshal request: %w", err)
			}
			args = append(args, "-d", string(body))
		}
		args = append(args, "https://api.github.com"+endpoint)
		out, err := command.Output(ctx, "curl", args...)
		if err != nil {
			return nil, fmt.Errorf("curl failed: %w", err)
		}
		lines := strings.Split(string(out), "\n")
		status := strings.TrimSpace(lines[len(lines)-1])
		// Only remove curl's status line. Whitespace is part of a raw diff.
		body := strings.Join(lines[:len(lines)-1], "\n")
		if status >= "400" {
			return nil, fmt.Errorf("API request failed (HTTP %s): %s", status, body)
		}
		return []byte(body), nil
	}
	return restClient{request: request}
}
