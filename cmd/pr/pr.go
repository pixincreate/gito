// Package pr defines the pull request management commands.
package pr

import "github.com/spf13/cobra"

// NewCmd builds the pr command and its subcommands.
func NewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pr",
		Short: "Manage pull requests",
		Long:  "Commands for creating and managing GitHub pull requests",
	}
	cmd.AddCommand(newCreateCmd(), newListCmd(), newViewCmd(), newDiffCmd(),
		newReviewersCmd(), newMergeCmd(), newCloseCmd())
	return cmd
}
