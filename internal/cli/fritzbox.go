package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/ubunatic/smarthome/internal/fritzbox"
	"github.com/ubunatic/smarthome/internal/termqr"
	"github.com/ubunatic/smarthome/internal/webos"
)

// FritzboxOptions holds persistent options for fritzbox subcommands.
type FritzboxOptions struct {
	IP         string
	MAC        string
	Device     string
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
	pflags.StringVar(&opts.Device, "device", "", "Target device name (e.g. 'example-pc', 'tv', or named device in config.json)")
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
		newFritzboxImportCmd(opts),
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

func resolveTargetHost(ctx context.Context, client *fritzbox.TR064Client, opts *FritzboxOptions) (targetIP string, targetDesc string, err error) {
	ip := opts.IP
	mac := opts.MAC
	device := opts.Device

	// If device name specified, look up in config.json or default devices
	if device != "" {
		devices, _ := webos.LoadDevicesConfig(opts.ConfigPath)
		if dev, ok := devices[strings.ToLower(device)]; ok {
			if mac == "" && dev.MAC != "" {
				mac = dev.MAC
			}
			if ip == "" && dev.IP != "" {
				ip = dev.IP
			}
		} else if strings.EqualFold(device, "tv") {
			tvCfg, _ := webos.LoadTvConfig(opts.ConfigPath)
			if tvCfg != nil {
				if ip == "" && tvCfg.Host != "" {
					ip = tvCfg.Host
				}
				if mac == "" && tvCfg.MAC != "" {
					mac = tvCfg.MAC
				}
			}
		} else {
			return "", "", fmt.Errorf("unknown device %q", device)
		}
	}

	// If no device, IP, or MAC was specified, try falling back to TV config
	if ip == "" && mac == "" {
		tvCfg, _ := webos.LoadTvConfig(opts.ConfigPath)
		if tvCfg != nil {
			ip = tvCfg.Host
			mac = tvCfg.MAC
			if device == "" {
				device = tvCfg.Name
				if device == "" {
					device = "tv"
				}
			}
		}
	}

	// If MAC is provided, try to resolve IP dynamically via TR-064 Hosts:1
	if mac != "" {
		devHost, err := client.GetSpecificHostEntryByMAC(ctx, mac)
		if err == nil && devHost != nil && devHost.IPAddress != "" {
			name := devHost.HostName
			if name == "" {
				name = device
			}
			if name != "" {
				targetDesc = fmt.Sprintf("%s (%s, MAC: %s)", name, devHost.IPAddress, mac)
			} else {
				targetDesc = fmt.Sprintf("%s (MAC: %s)", devHost.IPAddress, mac)
			}
			return devHost.IPAddress, targetDesc, nil
		}
		// If TR-064 MAC lookup returned an error or empty IP, but we have an IP, use it
		if ip != "" {
			if device != "" {
				targetDesc = fmt.Sprintf("%s (%s, MAC: %s)", device, ip, mac)
			} else {
				targetDesc = fmt.Sprintf("%s (MAC: %s)", ip, mac)
			}
			return ip, targetDesc, nil
		}
		if err != nil {
			return "", "", fmt.Errorf("resolving MAC %s: %w", mac, err)
		}
		return "", "", fmt.Errorf("no IP address found for MAC %s", mac)
	}

	if ip == "" {
		return "", "", fmt.Errorf("target host required (specify via --ip, --mac, or --device)")
	}

	if device != "" {
		targetDesc = fmt.Sprintf("%s (%s)", device, ip)
	} else {
		targetDesc = ip
	}
	return ip, targetDesc, nil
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

			targetIP, targetDesc, err := resolveTargetHost(ctx, client, opts)
			if err != nil {
				return err
			}

			entry, err := client.GetHostEntryByIP(ctx, targetIP)
			if err != nil {
				return fmt.Errorf("get host status for %s: %w", targetDesc, err)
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

			targetIP, targetDesc, err := resolveTargetHost(ctx, client, opts)
			if err != nil {
				return err
			}

			res, err := client.AddTicketTimeToHostEntryByIP(ctx, targetIP)
			if err != nil {
				return fmt.Errorf("add bonus time for %s: %w", targetDesc, err)
			}

			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Bonus time added (+45m) for %s!\n", targetDesc)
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

			targetIP, targetDesc, err := resolveTargetHost(ctx, client, opts)
			if err != nil {
				return err
			}

			if err := client.DisallowWANAccessByIP(ctx, targetIP, true); err != nil {
				return fmt.Errorf("block internet for %s: %w", targetDesc, err)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Internet access blocked for %s.\n", targetDesc)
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

			targetIP, targetDesc, err := resolveTargetHost(ctx, client, opts)
			if err != nil {
				return err
			}

			if err := client.DisallowWANAccessByIP(ctx, targetIP, false); err != nil {
				return fmt.Errorf("unblock internet for %s: %w", targetDesc, err)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Internet access unblocked for %s.\n", targetDesc)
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
			if mac == "" && opts.Device != "" {
				devices, _ := webos.LoadDevicesConfig(opts.ConfigPath)
				if dev, ok := devices[strings.ToLower(opts.Device)]; ok && dev.MAC != "" {
					mac = dev.MAC
				} else if strings.EqualFold(opts.Device, "tv") {
					tvCfg, _ := webos.LoadTvConfig(opts.ConfigPath)
					if tvCfg != nil && tvCfg.MAC != "" {
						mac = tvCfg.MAC
					}
				}
			}
			if mac == "" && opts.IP == "" {
				tvCfg, _ := webos.LoadTvConfig(opts.ConfigPath)
				if tvCfg != nil && tvCfg.MAC != "" {
					mac = tvCfg.MAC
				}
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
				return fmt.Errorf("MAC address required (specify via --mac, argument, or --device)")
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
