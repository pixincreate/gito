package pr

import (
	"fmt"
	"strings"

	"github.com/pixincreate/gito/internal/cli"
	"github.com/spf13/cobra"
)

func newReviewersCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "reviewers <pr_number>",
		Short: "List requested reviewers for a pull request",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, client, err := cli.RepoClient(cmd)
			if err != nil {
				return err
			}

			reviewers, err := client.GetPullRequestReviewers(repo, args[0])
			if err != nil {
				return fmt.Errorf("failed to get reviewers: %w", err)
			}

			text := "No requested reviewers"
			if len(reviewers) > 0 {
				text = strings.Join(reviewers, "\n")
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), text)
			return err
		},
	}
}
