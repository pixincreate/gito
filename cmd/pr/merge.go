package pr

import (
	"fmt"

	"github.com/pixincreate/gito/internal/cli"
	"github.com/spf13/cobra"
)

func newMergeCmd() *cobra.Command {
	var method string
	var deleteBranch bool
	cmd := &cobra.Command{
		Use:   "merge <pr_number>",
		Short: "Merge a pull request",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if method != "merge" && method != "squash" && method != "rebase" {
				return fmt.Errorf("invalid --method value %q, expected merge|squash|rebase", method)
			}

			repo, client, err := cli.RepoClient(cmd)
			if err != nil {
				return err
			}

			pr, err := client.MergePullRequest(repo, args[0], method, deleteBranch)
			if err != nil {
				return fmt.Errorf("failed to merge PR: %w", err)
			}

			out := cmd.OutOrStdout()
			if _, err := fmt.Fprintf(out, "Merged PR #%d: %s\nURL: %s\n", pr.Number, pr.Title, pr.HTMLURL); err != nil {
				return err
			}
			if deleteBranch {
				_, err = fmt.Fprintln(out, "Head branch deleted")
			}

			return err
		},
	}
	cmd.Flags().StringVar(&method, "method", "merge", "merge method: merge, squash, or rebase")
	cmd.Flags().BoolVar(&deleteBranch, "delete-branch", false, "delete source branch after merge")
	return cmd
}
