package pr

import (
	"fmt"
	"strings"

	"github.com/pixincreate/gito/internal/cli"
	"github.com/spf13/cobra"
)

func newViewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "view <pr_number>",
		Short: "View pull request details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, client, err := cli.RepoClient(cmd)
			if err != nil {
				return err
			}

			pr, err := client.GetPullRequest(repo, args[0])
			if err != nil {
				return fmt.Errorf("failed to fetch PR: %w", err)
			}

			_, err = fmt.Fprintf(cmd.OutOrStdout(), `Number: %d
Title: %s
Author: %s
State: %s
Branch: %s ← %s
Body: %s
URL: %s
Created: %s
Labels: %s
Assignees: %s
`, pr.Number, pr.Title, pr.Author, pr.State, pr.Base.Ref, pr.Head.Ref, pr.Body, pr.HTMLURL,
				pr.CreatedAt.Format("2006-01-02T15:04:05Z07:00"), strings.Join(pr.Labels, ", "), strings.Join(pr.Assignees, ", "))
			return err
		},
	}
}
