package pr

import (
	"fmt"

	"github.com/pixincreate/gito/internal/cli"
	"github.com/spf13/cobra"
)

func newDiffCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "diff <pr_number>",
		Short: "Get pull request diff",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, client, err := cli.RepoClient(cmd)
			if err != nil {
				return err
			}

			diff, err := client.GetPullRequestDiff(repo, args[0])
			if err != nil {
				return fmt.Errorf("failed to get PR diff: %w", err)
			}

			_, err = fmt.Fprint(cmd.OutOrStdout(), diff)
			return err
		},
	}
}
