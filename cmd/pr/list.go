package pr

import (
	"fmt"
	"strings"

	"github.com/pixincreate/gito/internal/cli"
	"github.com/spf13/cobra"
)

func newListCmd() *cobra.Command {
	var state string
	var limit int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List pull requests",
		RunE: func(cmd *cobra.Command, args []string) error {
			if state != "open" && state != "closed" && state != "all" {
				return fmt.Errorf("invalid --state value %q, expected open|closed|all", state)
			}
			if limit <= 0 {
				return fmt.Errorf("--limit must be greater than 0")
			}

			repo, client, err := cli.RepoClient(cmd)
			if err != nil {
				return err
			}

			prs, err := client.ListPullRequests(repo, state, limit)
			if err != nil {
				return fmt.Errorf("failed to list PRs: %w", err)
			}

			out := cmd.OutOrStdout()
			if _, err := fmt.Fprintf(out, "%-8s %-60s %-20s %-20s\n", "#NUMBER", "TITLE", "AUTHOR", "CREATED"); err != nil {
				return err
			}
			for _, pr := range prs {
				title := pr.Title
				if len([]rune(title)) > 60 {
					title = string([]rune(title)[:57]) + "..."
				}
				title = strings.ReplaceAll(title, "\n", " ")
				if _, err := fmt.Fprintf(out, "%-8d %-60s %-20s %-20s\n", pr.Number, title, pr.Author, pr.CreatedAt.Format("2006-01-02 15:04")); err != nil {
					return err
				}
			}

			return nil
		},
	}
	cmd.Flags().StringVar(&state, "state", "open", "PR state: open, closed, or all")
	cmd.Flags().IntVar(&limit, "limit", 30, "maximum number of PRs to list")
	return cmd
}
