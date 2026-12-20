// Package cli resolves the repository and backend for GitHub commands.
package cli

import (
	"fmt"
	"os"

	"github.com/pixincreate/gito/internal/command"
	"github.com/pixincreate/gito/internal/config"
	"github.com/pixincreate/gito/internal/github"
	"github.com/spf13/cobra"
)

// RepoClient selects the repository and authenticated client for cmd.
func RepoClient(cmd *cobra.Command) (string, github.Client, error) {
	ctx := cmd.Context()
	repo, err := cmd.Flags().GetString("repo")
	if err != nil {
		return "", nil, err
	}
	if repo == "" {
		repo, err = config.DetectRepo(ctx)
		if err != nil {
			return "", nil, fmt.Errorf("failed to detect repository: %w", err)
		}
	} else if !config.ValidRepo(repo) {
		return "", nil, fmt.Errorf("invalid repo format: %s (expected owner/repo)", repo)
	}

	backend, err := cmd.Flags().GetString("backend")
	if err != nil {
		return "", nil, err
	}
	if backend != "curl" {
		if _, err := command.Output(ctx, "gh", "auth", "status"); err == nil {
			return repo, github.NewGHClient(ctx), nil
		}
		if ctx.Err() != nil {
			return "", nil, ctx.Err()
		}
		if backend == "gh" {
			return "", nil, fmt.Errorf("gh CLI is not installed or not authenticated. Install from https://cli.github.com/")
		}
		if _, err := fmt.Fprintln(cmd.ErrOrStderr(), "\033[33mWarning: gh CLI not found or not authenticated, falling back to curl\033[0m"); err != nil {
			return "", nil, fmt.Errorf("write backend warning: %w", err)
		}
	}
	token := os.Getenv("GITHUB_PAT")
	if token == "" {
		return "", nil, fmt.Errorf("GITHUB_PAT environment variable is not set.\n\nSet it with:\n  export GITHUB_PAT=ghp_your_token_here\n\nOr install gh CLI:\n  https://cli.github.com/")
	}
	return repo, github.NewCurlClient(ctx, token), nil
}
