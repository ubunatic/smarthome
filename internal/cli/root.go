package cli

import (
	"os"

	"github.com/spf13/cobra"
)

// RootOptions contains global flags for the smarthome CLI.
type RootOptions struct {
	ConfigPath string
}

// NewRootCmd creates and returns the root cobra.Command for smarthome.
func NewRootCmd() *cobra.Command {
	opts := &RootOptions{}

	rootCmd := &cobra.Command{
		Use:   "smarthome",
		Short: "Smarthome companion CLI for LG webOS TV and FRITZ!Box management",
		Long: `Smarthome companion CLI application for managing LG webOS TVs (Example TV),
FRITZ!Box parental control & tickets, and generating terminal QR codes.`,
		SilenceUsage: true,
		Version:      Version,
	}

	rootCmd.PersistentFlags().StringVarP(&opts.ConfigPath, "config", "c", "", "Path to configuration file")

	tvCmd := NewTVCmd()
	fritzboxCmd := NewFritzboxCmd()
	qrCmd := NewQRCmd()
	versionCmd := NewVersionCmd()

	rootCmd.AddCommand(tvCmd, fritzboxCmd, qrCmd, versionCmd)

	return rootCmd
}

// Execute runs the root smarthome command with os.Args[1:].
func Execute() error {
	cmd := NewRootCmd()
	return cmd.Execute()
}

// ExecuteTV runs the tv/example-tv command with the given args (for backwards compatibility).
func ExecuteTV(args []string) error {
	cmd := NewTVCmd()
	cmd.SetArgs(args)
	return cmd.Execute()
}

// ExecuteFritzbox runs the fritzbox command with the given args (for backwards compatibility).
func ExecuteFritzbox(args []string) error {
	cmd := NewFritzboxCmd()
	cmd.SetArgs(args)
	return cmd.Execute()
}

// ExecuteQR runs the qr command with the given args (for backwards compatibility).
func ExecuteQR(args []string) error {
	cmd := NewQRCmd()
	cmd.SetArgs(args)
	return cmd.Execute()
}

// Main is the standard entrypoint that executes and exits with non-zero on error.
func Main() {
	if err := Execute(); err != nil {
		os.Exit(1)
	}
}
