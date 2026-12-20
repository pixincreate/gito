package pr

import (
	"fmt"

	"github.com/pixincreate/gito/internal/cli"
	"github.com/spf13/cobra"
)

func newCloseCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "close <pr_number>",
		Short: "Close a pull request without merging",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, client, err := cli.RepoClient(cmd)
			if err != nil {
				return err
			}

			pr, err := client.ClosePullRequest(repo, args[0])
			if err != nil {
				return fmt.Errorf("failed to close PR: %w", err)
			}

			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Closed PR #%d: %s\nURL: %s\n", pr.Number, pr.Title, pr.HTMLURL)
			return err
		},
	}
}
