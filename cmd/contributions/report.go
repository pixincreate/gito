package contributions

import (
	"github.com/pixincreate/gito/internal/contributions"
	"github.com/spf13/cobra"
)

func newReportCmd(cfg *contributions.Config) *cobra.Command {
	var since, until string
	cmd := &cobra.Command{
		Use:   "report ARCHIVE",
		Short: "Write summary.json and report.md from one archive",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return contributions.Report(args[0], cfg.Out, since, until, cfg.Themes)
		},
	}
	cmd.Flags().StringVar(&since, "since", "", "first UTC activity date (YYYY-MM-DD)")
	cmd.Flags().StringVar(&until, "until", "", "last UTC activity date (YYYY-MM-DD)")
	return cmd
}
