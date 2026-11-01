package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/ubunatic/smarthome/internal/fritzbox"
)

// FritzboxImportOptions holds options for the fritzbox import command.
type FritzboxImportOptions struct {
	PIN    string
	Secret string
	Force  bool
}

func newFritzboxImportCmd(opts *FritzboxOptions) *cobra.Command {
	importOpts := &FritzboxImportOptions{}

	cmd := &cobra.Command{
		Use:   "import [payload]",
		Short: "Import a FRITZ!Box account copied from the app and store it on this machine",
		Long: `Decrypts an account payload copied from the Smarthome app's QR dialog and stores
the account in the credentials file (default ~/.config/smarthome/fritzbox.json,
readable only by you). Use --role to choose the account slot.

Without a payload argument, the payload is read from standard input. The 6-digit
pairing PIN is read from standard input unless --pin is set. Payloads are only valid
on the day they were created.`,
		Example: `  smarthome fritzbox import 'sh1:...'
  smarthome fritzbox import --role smarthome`,
		SilenceUsage: true,
		Args:         cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runFritzboxImport(cmd, args, opts, importOpts)
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&importOpts.PIN, "pin", "", "6-digit pairing PIN (prompted if empty)")
	flags.StringVar(&importOpts.Secret, "secret", fritzbox.DefaultAppSecret, "App pairing shared secret")
	flags.BoolVar(&importOpts.Force, "force", false, "Replace existing credentials for the role")

	return cmd
}

func runFritzboxImport(cmd *cobra.Command, args []string, opts *FritzboxOptions, importOpts *FritzboxImportOptions) error {
	in := bufio.NewReader(cmd.InOrStdin())
	prompt := cmd.ErrOrStderr()

	var payload string
	if len(args) == 1 {
		payload = args[0]
	} else {
		fmt.Fprint(prompt, "Payload: ")
		line, err := readInputLine(in)
		if err != nil {
			return fmt.Errorf("reading payload: %w", err)
		}
		payload = line
	}

	pin := importOpts.PIN
	if pin == "" {
		fmt.Fprint(prompt, "Pairing PIN: ")
		line, err := readInputLine(in)
		if err != nil {
			return fmt.Errorf("reading pairing PIN: %w", err)
		}
		pin = line
	}

	cfg, err := fritzbox.DecryptSharePayload(strings.TrimSpace(payload), pin, importOpts.Secret, time.Now())
	if err != nil {
		return fmt.Errorf("decrypting payload: %w", err)
	}

	path, err := fritzbox.SaveConfig(opts.ConfigPath, opts.Role, cfg, importOpts.Force)
	if errors.Is(err, fritzbox.ErrCredentialsExist) {
		return fmt.Errorf("%w (use --force to replace them, or --role for another slot)", err)
	}
	if err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Imported FRITZ!Box account %q (%s) as role %q into %s\n", cfg.User, cfg.Host, opts.Role, path)
	return nil
}

// readInputLine returns one trimmed line and accepts a last line without newline.
func readInputLine(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n')
	if err != nil && (!errors.Is(err, io.EOF) || line == "") {
		return "", err
	}
	return strings.TrimSpace(line), nil
}
