package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Version holds the current companion CLI release version.
var Version = "0.1.0-phase1"

// NewVersionCmd returns the version subcommand.
func NewVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:          "version",
		Short:        "Print the Smarthome companion CLI version",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprintf(cmd.OutOrStdout(), "smarthome version %s\n", Version)
			return nil
		},
	}
}
