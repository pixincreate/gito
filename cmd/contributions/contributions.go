// Package contributions defines the contribution archive commands.
package contributions

import (
	"encoding/json"
	"os"

	"github.com/pixincreate/gito/internal/contributions"
	"github.com/spf13/cobra"
)

// NewCmd builds the contributions command and its subcommands.
func NewCmd() *cobra.Command {
	var config, out string
	var cfg contributions.Config
	cmd := &cobra.Command{
		Use:     "contributions",
		Aliases: []string{"contrib"},
		Short:   "Archive contributions and report on saved activity",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			cfg = contributions.Config{}
			if config != "" {
				data, err := os.ReadFile(config)
				if err != nil {
					return err
				}
				if err := json.Unmarshal(data, &cfg); err != nil {
					return err
				}
			}
			if out != "" {
				cfg.Out = out
			}
			if cfg.Out == "" {
				cfg.Out = "contributions"
			}
			return nil
		},
	}
	cmd.PersistentFlags().StringVar(&config, "config", "", "read options from a JSON file")
	cmd.PersistentFlags().StringVar(&out, "out", "", "output directory (default contributions)")
	cmd.AddCommand(newCollectCmd(&cfg), newVerifyCmd(), newReportCmd(&cfg))
	return cmd
}
