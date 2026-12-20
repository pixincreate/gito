// Package pull defines the pull request review comment commands.
package pull

import "github.com/spf13/cobra"

// NewCmd builds the pull command and its subcommands.
func NewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pull",
		Short: "Pull operations from GitHub",
		Long:  "Commands for pulling data from GitHub repositories",
	}
	cmd.AddCommand(newCommentsCmd(), newRepliesCmd())
	return cmd
}
