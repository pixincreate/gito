// Package cmd builds the gito command tree.
package cmd

import (
	"github.com/pixincreate/gito/cmd/contributions"
	"github.com/pixincreate/gito/cmd/pr"
	"github.com/pixincreate/gito/cmd/pull"
	"github.com/spf13/cobra"
)

// New builds the root command for the given release version.
func New(version string) *cobra.Command {
	root := &cobra.Command{
		Use:   "gito",
		Short: "GitHub automation CLI tool",
		Long: `Gito manages GitHub pull requests, review comments, and contribution archives.
GitHub contribution collection requires gh. Reports and verification run offline.

Backend selection for pr and pull:
  - Uses 'gh' CLI if installed and authenticated
  - Falls back to 'curl' with GITHUB_PAT environment variable
  - Override with --backend=gh or --backend=curl`,
		Version: version,
	}
	root.PersistentFlags().BoolP("verbose", "v", false, "verbose output")
	root.PersistentFlags().String("backend", "auto", "backend to use: gh, curl, or auto")
	for _, group := range []*cobra.Command{pr.NewCmd(), pull.NewCmd()} {
		group.PersistentFlags().String("repo", "", "repository in owner/repo format")
		root.AddCommand(group)
	}
	root.AddCommand(contributions.NewCmd())
	return root
}
