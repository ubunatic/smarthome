package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"github.com/ubunatic/smarthome/internal/fritzbox"
	"github.com/ubunatic/smarthome/internal/termqr"
)

// FritzboxOptions holds persistent options for fritzbox subcommands.
type FritzboxOptions struct {
	IP         string
	MAC        string
	Host       string
	ConfigPath string
	Role       string
	Timeout    time.Duration
}

// FritzboxShareOptions holds options for fritzbox share command.
type FritzboxShareOptions struct {
	PIN     string
	Secret  string
	Format  string
	Half    bool
	Sextant bool
	Quad    bool
	Full    bool
	Both    bool
	Invert  bool
	Raw     bool
	URI     bool
}

// NewFritzboxCmd returns the fritzbox command group.
func NewFritzboxCmd() *cobra.Command {
	opts := &FritzboxOptions{}

	cmd := &cobra.Command{
		Use:     "fritzbox",
		Aliases: []string{"fritz", "internet"},
		Short:   "FRITZ!Box TR-064 parental control and pairing management",
		Long:    "Manage FRITZ!Box parental control tickets, WAN blocking/unblocking, and pairing QR codes via TR-064.",
	}

	pflags := cmd.PersistentFlags()
	pflags.StringVar(&opts.IP, "ip", "", "Target host IPv4 address")
	pflags.StringVar(&opts.MAC, "mac", "", "Target host MAC address")
	pflags.StringVar(&opts.Host, "host", fritzbox.DefaultBaseURL, "FRITZ!Box base URL")
	pflags.StringVar(&opts.ConfigPath, "config", "", "Path to credentials JSON (defaults to ~/.config/smarthome/fritzbox.json)")
	pflags.StringVar(&opts.Role, "role", fritzbox.DefaultRole, "Credential role to use for a multi-role config file")
	pflags.DurationVar(&opts.Timeout, "timeout", 10*time.Second, "Timeout for TR-064 requests")

	cmd.AddCommand(
		newFritzboxStatusCmd(opts),
		newFritzboxExtendCmd(opts),
		newFritzboxBlockCmd(opts),
		newFritzboxUnblockCmd(opts),
		newFritzboxShareCmd(opts),
		newFritzboxWakeCmd(opts),
	)

	return cmd
}

func loadFritzboxClient(opts *FritzboxOptions) (*fritzbox.TR064Client, error) {
	cfg, err := fritzbox.LoadConfig(opts.ConfigPath, opts.Role)
	if err != nil {
		return nil, fmt.Errorf("loading credentials: %w", err)
	}
	host := opts.Host
	if cfg.Host != "" && (host == "" || host == fritzbox.DefaultBaseURL) {
		host = cfg.Host
	}
	return fritzbox.NewTR064Client(host, cfg.User, cfg.Pass), nil
}

func newFritzboxStatusCmd(opts *FritzboxOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "status",
		Short:        "Show filter and time budget status for a host",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := loadFritzboxClient(opts)
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			var entry *fritzbox.HostEntry
			targetDesc := opts.IP

			if opts.MAC != "" {
				filterEntry, devHost, err := client.GetHostEntryByMAC(ctx, opts.MAC)
				if err != nil {
					return fmt.Errorf("get host status for MAC %s: %w", opts.MAC, err)
				}
				entry = filterEntry
				targetDesc = fmt.Sprintf("%s (MAC: %s)", devHost.IPAddress, opts.MAC)
			} else {
				filterEntry, err := client.GetHostEntryByIP(ctx, opts.IP)
				if err != nil {
					return fmt.Errorf("get host status for %s: %w", opts.IP, err)
				}
				entry = filterEntry
			}

			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Host Status for %s (%s):\n", entry.HostName, targetDesc)
			fmt.Fprintf(out, "  Profile ID:         %s\n", entry.FilterProfileID)
			fmt.Fprintf(out, "  WAN Access:         %s\n", entry.WANAccess)
			fmt.Fprintf(out, "  Time Used:          %d min\n", entry.TimeUsed)
			fmt.Fprintf(out, "  Time Max:           %d min\n", entry.TimeMax)
			fmt.Fprintf(out, "  Ticket Valid:       %d min\n", entry.TicketValid)
			fmt.Fprintf(out, "  Tickets In Advance: %d\n", entry.TicketsInAdvance)
			fmt.Fprintf(out, "  Is Time Shared:     %v\n", entry.IsTimeShared)
			return nil
		},
	}
}

func newFritzboxExtendCmd(opts *FritzboxOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "extend",
		Aliases:      []string{"bonus"},
		Short:        "Add 45-minute bonus ticket to a host",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := loadFritzboxClient(opts)
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			res, err := client.AddTicketTimeToHostEntryByIP(ctx, opts.IP)
			if err != nil {
				return fmt.Errorf("add bonus time for %s: %w", opts.IP, err)
			}

			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Bonus time added (+45m) for %s!\n", opts.IP)
			fmt.Fprintf(out, "  Time Used:          %d min\n", res.TimeUsed)
			fmt.Fprintf(out, "  Time Max:           %d min\n", res.TimeMax)
			fmt.Fprintf(out, "  Ticket Valid:       %d min\n", res.TicketValid)
			fmt.Fprintf(out, "  Tickets In Advance: %d\n", res.TicketsInAdvance)
			return nil
		},
	}
}

func newFritzboxBlockCmd(opts *FritzboxOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "block",
		Short:        "Block WAN/internet access for a host",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := loadFritzboxClient(opts)
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			if err := client.DisallowWANAccessByIP(ctx, opts.IP, true); err != nil {
				return fmt.Errorf("block internet for %s: %w", opts.IP, err)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Internet access blocked for %s.\n", opts.IP)
			return nil
		},
	}
}

func newFritzboxUnblockCmd(opts *FritzboxOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "unblock",
		Short:        "Unblock WAN/internet access for a host",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := loadFritzboxClient(opts)
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			if err := client.DisallowWANAccessByIP(ctx, opts.IP, false); err != nil {
				return fmt.Errorf("unblock internet for %s: %w", opts.IP, err)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Internet access unblocked for %s.\n", opts.IP)
			return nil
		},
	}
}

func newFritzboxWakeCmd(opts *FritzboxOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "wake [mac]",
		Aliases:      []string{"wol"},
		Short:        "Send Wake-on-LAN request via FRITZ!Box TR-064",
		SilenceUsage: true,
		Args:         cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := loadFritzboxClient(opts)
			if err != nil {
				return err
			}
			mac := opts.MAC
			if len(args) == 1 {
				mac = args[0]
			}
			if mac == "" && opts.IP != "" {
				ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
				defer cancel()
				entry, err := client.GetHostEntryByIP(ctx, opts.IP)
				if err == nil && entry != nil {
					// resolve MAC
					_ = entry
				}
			}
			if mac == "" {
				return fmt.Errorf("MAC address required (specify via --mac or argument)")
			}

			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Sending Wake-on-LAN via FRITZ!Box for MAC %s...\n", mac)
			if err := client.WakeOnLANByMACAddress(ctx, mac); err != nil {
				return fmt.Errorf("FRITZ!Box Wake-on-LAN failed: %w", err)
			}
			fmt.Fprintf(out, "FRITZ!Box Wake-on-LAN request sent for MAC %s.\n", mac)
			return nil
		},
	}
}

func newFritzboxShareCmd(opts *FritzboxOptions) *cobra.Command {
	shareOpts := &FritzboxShareOptions{}

	cmd := &cobra.Command{
		Use:          "share",
		Aliases:      []string{"qr"},
		Short:        "Display FRITZ!Box configuration QR code for app pairing",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := fritzbox.LoadConfig(opts.ConfigPath, opts.Role)
			if err != nil {
				return fmt.Errorf("loading credentials: %w", err)
			}
			if cfg.Host == "" || (opts.Host != "" && opts.Host != fritzbox.DefaultBaseURL) {
				cfg.Host = opts.Host
			}

			var payload string
			today := time.Now()
			pin := shareOpts.PIN
			invert := shareOpts.Invert
			out := cmd.OutOrStdout()

			if shareOpts.Raw {
				host, port, err := fritzbox.ParseHostAndPort(cfg.Host)
				if err != nil {
					return fmt.Errorf("parsing host: %w", err)
				}
				creds := fritzbox.ShareCredentials{
					Host:     host,
					Port:     port,
					Username: cfg.User,
					Password: cfg.Pass,
				}
				rawBytes, _ := json.Marshal(creds)
				payload = string(rawBytes)
				fmt.Fprintln(out, "FRITZ!Box Account QR Code (Raw JSON):")
			} else {
				if pin == "" {
					pin, err = fritzbox.GeneratePairingCode()
					if err != nil {
						return fmt.Errorf("generating pairing PIN: %w", err)
					}
				}
				payload, err = fritzbox.EncryptSharePayload(cfg, pin, shareOpts.Secret, today)
				if err != nil {
					return fmt.Errorf("encrypting share payload: %w", err)
				}
				if shareOpts.URI {
					payload = "smarthome://pair?p=" + payload
				}
				fmt.Fprintln(out, "FRITZ!Box Account Pairing QR Code:")
				fmt.Fprintf(out, "  Pairing PIN: %s (valid for today: %s)\n\n", pin, today.Format("2006-01-02"))
			}

			format, err := termqr.ParseFormat(shareOpts.Format)
			if err != nil {
				return fmt.Errorf("parse format: %w", err)
			}
			if shareOpts.Sextant {
				format = termqr.FormatSextants
			} else if shareOpts.Quad {
				format = termqr.FormatQuadrants
			} else if shareOpts.Full {
				format = termqr.FormatBlocks
			} else if shareOpts.Half {
				format = termqr.FormatHalfBlocks
			}

			termOpts := []termqr.Option{
				termqr.WithFormat(format),
				termqr.WithInvert(invert),
			}

			if shareOpts.Both {
				if err := termqr.FprintSideBySide(out, payload, termOpts...); err != nil {
					return fmt.Errorf("rendering QR code: %w", err)
				}
			} else {
				if err := termqr.Fprint(out, payload, termOpts...); err != nil {
					return fmt.Errorf("rendering QR code: %w", err)
				}
			}

			if !shareOpts.Raw {
				fmt.Fprintf(out, "\n🔑 Pairing PIN: %s (valid for today: %s)\n", pin, today.Format("2006-01-02"))
				fmt.Fprintln(out, "Scan the QR code above with the Smarthome app, then enter the 6-digit PIN.")
			}

			return nil
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&shareOpts.PIN, "pin", "", "6-digit pairing PIN (auto-generated if empty)")
	flags.StringVar(&shareOpts.Secret, "secret", fritzbox.DefaultAppSecret, "App pairing shared secret")
	flags.StringVar(&shareOpts.Format, "format", "half", "Render format: half (default), sextant, quad, full")
	flags.BoolVar(&shareOpts.Half, "half", false, "Use 1x2 Unicode half-blocks (default)")
	flags.BoolVar(&shareOpts.Sextant, "sextant", false, "Use 2x3 Unicode legacy computing sextant blocks")
	flags.BoolVar(&shareOpts.Quad, "quad", false, "Use 2x2 Unicode quadrant blocks")
	flags.BoolVar(&shareOpts.Full, "full", false, "Use 1x1 full module blocks (██ or spaces)")
	flags.BoolVar(&shareOpts.Both, "both", false, "Render both standard and inverted QR variants side-by-side")
	flags.BoolVarP(&shareOpts.Invert, "invert", "i", false, "Invert QR code (for dark terminal backgrounds)")
	flags.BoolVar(&shareOpts.Raw, "raw", false, "Encode raw JSON credentials instead of encrypted envelope")
	flags.BoolVar(&shareOpts.URI, "uri", false, "Wrap encrypted payload in smarthome://pair deep link URI for system camera scanners")

	return cmd
}
