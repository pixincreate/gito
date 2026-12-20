// Package config detects and validates GitHub repository names.
package config

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/pixincreate/gito/internal/command"
)

var repoPattern = regexp.MustCompile(`^[a-zA-Z0-9-]+/[a-zA-Z0-9_.-]+$`)

// ValidRepo reports whether repo has the expected owner/name format.
func ValidRepo(repo string) bool {
	_, name, _ := strings.Cut(repo, "/")
	return repoPattern.MatchString(repo) && name != "." && name != ".."
}

// DetectRepo reads the repository name from the Git origin remote.
func DetectRepo(ctx context.Context) (string, error) {
	out, err := command.Output(ctx, "git", "remote", "get-url", "origin")
	if err != nil {
		return "", fmt.Errorf("failed to get git remote: %w", err)
	}

	url := strings.TrimSpace(string(out))
	url = strings.TrimPrefix(url, "git@github.com:")
	url = strings.TrimSuffix(url, ".git")
	url = strings.TrimPrefix(url, "https://github.com/")

	if !ValidRepo(url) {
		return "", fmt.Errorf("could not parse repository from remote: %s", url)
	}

	return url, nil
}
