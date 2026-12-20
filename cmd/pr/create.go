package pr

import (
	"fmt"

	"github.com/pixincreate/gito/internal/cli"
	"github.com/pixincreate/gito/internal/github"
	"github.com/spf13/cobra"
)

func newCreateCmd() *cobra.Command {
	var request github.PullRequest
	cmd := &cobra.Command{
		Use:   "create <title>",
		Short: "Create a new pull request",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, client, err := cli.RepoClient(cmd)
			if err != nil {
				return err
			}
			request.Title = args[0]
			pr, err := client.CreatePullRequest(repo, request)
			if err != nil {
				return fmt.Errorf("failed to create PR: %w", err)
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "PR created successfully: %s\n", pr.HTMLURL)
			return err
		},
	}
	cmd.Flags().StringVar(&request.Body, "body", "", "PR body/description")
	cmd.Flags().StringVar(&request.Base.Ref, "base", "main", "base branch")
	cmd.Flags().StringVar(&request.Head.Ref, "head", "", "head branch")
	cmd.Flags().StringSliceVar(&request.Labels, "label", nil, "labels (can be repeated)")
	cmd.Flags().StringSliceVar(&request.Assignees, "assignee", nil, "assignees (can be repeated)")
	cmd.Flags().StringSliceVar(&request.Reviewers, "reviewer", nil, "reviewers (can be repeated)")
	return cmd
}
