package pull

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/pixincreate/gito/internal/cli"
	"github.com/spf13/cobra"
)

func newCommentsCmd() *cobra.Command {
	var path string
	cmd := &cobra.Command{
		Use:   "comments <pr_number>",
		Short: "Fetch review comments from a pull request",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			repo, client, err := cli.RepoClient(cmd)
			if err != nil {
				return err
			}

			comments, err := client.GetPullRequestComments(repo, args[0])
			if err != nil {
				return fmt.Errorf("failed to get comments: %w", err)
			}

			output := cmd.OutOrStdout()
			if path != "" {
				f, createErr := os.Create(path)
				if createErr != nil {
					return fmt.Errorf("failed to create output file: %w", createErr)
				}
				defer func() { err = errors.Join(err, f.Close()) }()
				output = f
			}

			for _, comment := range comments {
				_, err := fmt.Fprintf(output, `Author: %s
PR Number: %s
Diff: %s
Review comment: %s
URL: %s
Created At: %s
Author Association: %s
%s
`, comment.Author, args[0], comment.DiffHunk, comment.Body, comment.HTMLURL,
					comment.CreatedAt.Format("2006-01-02T15:04:05Z07:00"), comment.AuthorAssociation, strings.Repeat("-", 80))
				if err != nil {
					return fmt.Errorf("write review comments: %w", err)
				}
			}

			return nil
		},
	}
	cmd.Flags().StringVar(&path, "output", "", "output file path (optional)")
	return cmd
}
