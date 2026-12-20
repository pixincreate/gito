package contributions

import (
	"github.com/pixincreate/gito/internal/contributions"
	"github.com/spf13/cobra"
)

func newVerifyCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "verify ARCHIVE",
		Short: "Check saved records against collection checkpoints",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return contributions.Verify(args[0])
		},
	}
}
