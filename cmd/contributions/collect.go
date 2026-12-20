package contributions

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/pixincreate/gito/internal/contributions"
	"github.com/spf13/cobra"
)

func newCollectCmd(cfg *contributions.Config) *cobra.Command {
	var flags contributions.Config
	var dryRun, refresh bool
	cmd := &cobra.Command{
		Use:   "collect",
		Short: "Collect or resume a snapshot with Git and gh",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("username") {
				cfg.Username = flags.Username
			}
			if cmd.Flags().Changed("repo") {
				cfg.Repos, cfg.Git = flags.Repos, nil
			}
			if cmd.Flags().Changed("email") {
				cfg.Emails = flags.Emails
			}
			if cmd.Flags().Changed("alias") {
				cfg.Aliases = flags.Aliases
			}
			config, err := cmd.Flags().GetString("config")
			if err != nil {
				return err
			}
			if config == "" && flags.Username == "" && len(flags.Repos) == 0 {
				if err := prompt(cmd, cfg); err != nil {
					return err
				}
			}
			return contributions.Collect(cmd.Context(), *cfg, dryRun, refresh)
		},
	}
	cmd.Flags().StringVar(&flags.Username, "username", "", "GitHub login")
	cmd.Flags().StringSliceVar(&flags.Repos, "repo", nil, "owner/name or ssh:// URL (repeatable)")
	cmd.Flags().StringSliceVar(&flags.Emails, "email", nil, "commit email (repeatable)")
	cmd.Flags().StringSliceVar(&flags.Aliases, "alias", nil, "Git name for uncertain matches (repeatable)")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "check access and sample GitHub data without saving")
	cmd.Flags().BoolVar(&refresh, "refresh", false, "keep the previous archive and start a fresh snapshot")
	cmd.MarkFlagsMutuallyExclusive("refresh", "dry-run")
	return cmd
}

func prompt(cmd *cobra.Command, cfg *contributions.Config) error {
	in := bufio.NewScanner(cmd.InOrStdin())
	ask := func(label string) (string, error) {
		if _, err := fmt.Fprint(cmd.OutOrStdout(), label); err != nil {
			return "", fmt.Errorf("write prompt: %w", err)
		}
		if !in.Scan() {
			return "", in.Err()
		}
		return strings.TrimSpace(in.Text()), nil
	}
	list := func(label string) ([]string, error) {
		text, err := ask(label)
		return strings.Fields(strings.ReplaceAll(text, ",", " ")), err
	}
	var err error
	if cfg.Username, err = ask("GitHub username: "); err != nil {
		return err
	}
	if cfg.Repos, err = list("Repositories (owner/name or ssh:// URL): "); err != nil {
		return err
	}
	if !cmd.Flags().Changed("email") {
		cfg.Emails, err = list("Commit emails (optional): ")
	}
	return err
}
