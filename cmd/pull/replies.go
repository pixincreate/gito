package pull

import (
	"fmt"

	"github.com/pixincreate/gito/internal/cli"
	"github.com/spf13/cobra"
)

func newRepliesCmd() *cobra.Command {
	var body string
	cmd := &cobra.Command{
		Use:   "replies <pr_number> <comment_id>",
		Short: "Reply to a pull request review comment",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if body == "" {
				return fmt.Errorf("--body is required")
			}

			repo, client, err := cli.RepoClient(cmd)
			if err != nil {
				return err
			}

			reply, err := client.ReplyToPullRequestComment(repo, args[0], args[1], body)
			if err != nil {
				return fmt.Errorf("failed to reply to comment: %w", err)
			}

			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Reply created: %s\n", reply.HTMLURL)
			return err
		},
	}
	cmd.Flags().StringVar(&body, "body", "", "reply body")
	if err := cmd.MarkFlagRequired("body"); err != nil {
		panic(err) // The flag must be registered above.
	}
	return cmd
}
