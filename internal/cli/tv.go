package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/ubunatic/smarthome/internal/fritzbox"
	"github.com/ubunatic/smarthome/internal/termqr"
	"github.com/ubunatic/smarthome/internal/webos"
)

const defaultTVHost = "tv.local"

// TVOptions holds persistent options for TV subcommands.
type TVOptions struct {
	Host       string
	MAC        string
	ConfigPath string
	Timeout    time.Duration
}

// TVShareOptions holds flags for the TV share/QR command.
type TVShareOptions struct {
	Format  string
	Half    bool
	Sextant bool
	Quad    bool
	Full    bool
	Both    bool
	Invert  bool
	URI     bool
	Raw     bool
}

// NewTVCmd returns the tv / example-tv command group.
func NewTVCmd() *cobra.Command {
	opts := &TVOptions{}

	cmd := &cobra.Command{
		Use:     "tv",
		Aliases: []string{"example-tv"},
		Short:   "LG webOS TV (Example TV) control and configuration",
		Long:    "Control LG webOS TVs, power management (Wake-on-LAN / Turn Off), playback, app launching, SSDP discovery, and QR sharing.",
	}

	pflags := cmd.PersistentFlags()
	pflags.StringVar(&opts.Host, "host", "", "IP or hostname of TV (default from config or 'tv.local')")
	pflags.StringVar(&opts.MAC, "mac", "", "MAC address of TV for Wake-on-LAN (default from config)")
	pflags.StringVar(&opts.ConfigPath, "config", "", "Path to config file (~/.config/smarthome/config.json)")
	pflags.DurationVar(&opts.Timeout, "timeout", 30*time.Second, "Timeout for TV commands")

	cmd.AddCommand(
		newTVOnCmd(opts),
		newTVOffCmd(opts),
		newTVPairCmd(opts),
		newTVPlayCmd(opts),
		newTVPauseCmd(opts),
		newTVVolumeCmd(opts),
		newTVGetVolumeCmd(opts),
		newTVVolumeUpCmd(opts),
		newTVVolumeDownCmd(opts),
		newTVMuteCmd(opts),
		newTVAppsCmd(opts),
		newTVTagesschauCmd(opts),
		newTVArdCmd(opts),
		newTVLaunchCmd(opts),
		newTVOpenCmd(opts),
		newTVDiscoverCmd(opts),
		newTVConfigCmd(opts),
		newTVShareCmd(opts),
		newTVBonusCmd(opts),
		newTVBlockCmd(opts),
		newTVUnblockCmd(opts),
		newTVNowCmd(opts),
	)

	return cmd
}

func resolveTVParams(opts *TVOptions) (host string, mac string, name string, err error) {
	cfgPath := opts.ConfigPath
	if cfgPath == "" {
		cfgPath, _ = webos.DefaultConfigPath()
	}
	persisted, _ := webos.LoadTvConfig(cfgPath)

	host = opts.Host
	if host == "" {
		if persisted != nil && persisted.Host != "" {
			host = persisted.Host
		} else {
			host = defaultTVHost
		}
	}

	mac = opts.MAC
	if mac == "" && persisted != nil {
		mac = persisted.MAC
	}

	if persisted != nil {
		name = persisted.Name
	}

	return host, mac, name, nil
}

// resolveWakeMACs returns the MAC addresses to wake the TV with. An explicit --mac
// wins on its own; otherwise the configured MAC plus the discovered Wi-Fi and wired
// MACs are used. It fails with a hint when no MAC is known, so nothing is sent.
func resolveWakeMACs(opts *TVOptions) ([]string, error) {
	if opts.MAC != "" {
		return webos.WakeTargets(opts.MAC)
	}
	cfgPath := opts.ConfigPath
	if cfgPath == "" {
		cfgPath, _ = webos.DefaultConfigPath()
	}
	persisted, _ := webos.LoadTvConfig(cfgPath)
	if persisted == nil {
		return webos.WakeTargets()
	}
	return webos.WakeTargets(persisted.MAC, persisted.WifiMAC, persisted.WiredMAC)
}

// tvConfigPath returns the config file used by the TV commands.
func tvConfigPath(opts *TVOptions) string {
	if opts.ConfigPath != "" {
		return opts.ConfigPath
	}
	path, _ := webos.DefaultConfigPath()
	return path
}

func getWebOSClient(opts *TVOptions) (*webos.Client, error) {
	host, _, _, err := resolveTVParams(opts)
	if err != nil {
		return nil, err
	}
	keyStorePath, err := webos.DefaultKeyStorePath()
	if err != nil {
		return nil, fmt.Errorf("resolving key store path: %w", err)
	}
	keyStore := webos.FileKeyStore{Path: keyStorePath}
	return webos.NewClient(host, keyStore), nil
}

func newTVOnCmd(opts *TVOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "on",
		Short:        "Turn on TV via Wake-on-LAN",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			targets, err := resolveWakeMACs(opts)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()

			if len(targets) == 1 {
				fmt.Fprintf(out, "Waking up TV (MAC: %s)...\n", targets[0])
			} else {
				fmt.Fprintf(out, "Waking up TV (MACs: %s)...\n", strings.Join(targets, ", "))
			}

			if err := webos.WakeOnLanMulti(webos.DefaultBroadcast, targets...); err != nil {
				return fmt.Errorf("send Wake-on-LAN packet: %w", err)
			}
			fmt.Fprintln(out, "Wake-on-LAN magic packet sent.")
			return nil
		},
	}
}

func newTVOffCmd(opts *TVOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "off",
		Short:        "Turn off TV",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := getWebOSClient(opts)
			if err != nil {
				return err
			}
			host, _, _, _ := resolveTVParams(opts)
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Turning off %s...\n", host)

			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			if err := client.TurnOff(ctx); err != nil {
				return fmt.Errorf("turning off TV: %w", err)
			}
			fmt.Fprintln(out, "TV is turning off.")
			return nil
		},
	}
}

func newTVPairCmd(opts *TVOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "pair",
		Short:        "Pair with TV and save client key",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := getWebOSClient(opts)
			if err != nil {
				return err
			}
			host, _, _, _ := resolveTVParams(opts)
			keyStorePath, _ := webos.DefaultKeyStorePath()
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Connecting to %s to pair (check TV screen if prompted)...\n", host)

			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			key, err := client.Pair(ctx)
			if err != nil {
				return fmt.Errorf("pairing failed: %w", err)
			}
			fmt.Fprintf(out, "Pairing successful! Client key saved to %s (key: %s)\n", keyStorePath, key)
			return nil
		},
	}
}

func newTVPlayCmd(opts *TVOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "play",
		Short:        "Resume media playback",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := getWebOSClient(opts)
			if err != nil {
				return err
			}
			host, _, _, _ := resolveTVParams(opts)
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Sending play to %s...\n", host)

			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			if err := client.Play(ctx); err != nil {
				return fmt.Errorf("send play: %w", err)
			}
			fmt.Fprintln(out, "Play sent.")
			return nil
		},
	}
}

func newTVPauseCmd(opts *TVOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "pause",
		Short:        "Pause media playback",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := getWebOSClient(opts)
			if err != nil {
				return err
			}
			host, _, _, _ := resolveTVParams(opts)
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Sending pause to %s...\n", host)

			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			if err := client.Pause(ctx); err != nil {
				return fmt.Errorf("send pause: %w", err)
			}
			fmt.Fprintln(out, "Pause sent.")
			return nil
		},
	}
}

func newTVVolumeCmd(opts *TVOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "volume [level]",
		Aliases:      []string{"vol"},
		Short:        "Get or set TV volume level (0-100)",
		SilenceUsage: true,
		Args:         cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := getWebOSClient(opts)
			if err != nil {
				return err
			}
			host, _, _, _ := resolveTVParams(opts)
			out := cmd.OutOrStdout()

			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			if len(args) == 0 {
				status, err := client.GetVolume(ctx)
				if err != nil {
					return fmt.Errorf("get volume: %w", err)
				}
				muteStr := "unmuted"
				if status.Muted {
					muteStr = "muted"
				}
				fmt.Fprintf(out, "Volume on %s: %d%% (%s)\n", host, status.Volume, muteStr)
				return nil
			}

			var vol int
			if _, err := fmt.Sscanf(args[0], "%d", &vol); err != nil || vol < 0 || vol > 100 {
				return fmt.Errorf("invalid volume level %q (expected 0-100)", args[0])
			}

			fmt.Fprintf(out, "Setting volume on %s to %d...\n", host, vol)
			if err := client.SetVolume(ctx, vol); err != nil {
				return fmt.Errorf("set volume: %w", err)
			}
			fmt.Fprintf(out, "Volume set to %d.\n", vol)
			return nil
		},
	}
}

func newTVGetVolumeCmd(opts *TVOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "get-volume",
		Aliases:      []string{"volume-get", "vol-get"},
		Short:        "Get TV volume level and mute status",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := getWebOSClient(opts)
			if err != nil {
				return err
			}
			host, _, _, _ := resolveTVParams(opts)
			out := cmd.OutOrStdout()

			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			status, err := client.GetVolume(ctx)
			if err != nil {
				return fmt.Errorf("get volume: %w", err)
			}
			muteStr := "unmuted"
			if status.Muted {
				muteStr = "muted"
			}
			fmt.Fprintf(out, "Volume on %s: %d%% (%s)\n", host, status.Volume, muteStr)
			return nil
		},
	}
}

func newTVVolumeUpCmd(opts *TVOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "volume-up",
		Aliases:      []string{"volup", "vol+", "up"},
		Short:        "Increase TV volume",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := getWebOSClient(opts)
			if err != nil {
				return err
			}
			host, _, _, _ := resolveTVParams(opts)
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Sending volume up to %s...\n", host)

			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			if err := client.VolumeUp(ctx); err != nil {
				return fmt.Errorf("send volume up: %w", err)
			}
			fmt.Fprintln(out, "Volume up sent.")
			return nil
		},
	}
}

func newTVVolumeDownCmd(opts *TVOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "volume-down",
		Aliases:      []string{"voldown", "vol-", "down"},
		Short:        "Decrease TV volume",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := getWebOSClient(opts)
			if err != nil {
				return err
			}
			host, _, _, _ := resolveTVParams(opts)
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Sending volume down to %s...\n", host)

			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			if err := client.VolumeDown(ctx); err != nil {
				return fmt.Errorf("send volume down: %w", err)
			}
			fmt.Fprintln(out, "Volume down sent.")
			return nil
		},
	}
}

func newTVMuteCmd(opts *TVOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "mute [on|off]",
		Short:        "Mute or unmute TV audio",
		SilenceUsage: true,
		Args:         cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			mute := true
			if len(args) == 1 {
				switch args[0] {
				case "off", "false", "0", "unmute":
					mute = false
				case "on", "true", "1", "mute":
					mute = true
				default:
					return fmt.Errorf("invalid mute argument %q (expected on or off)", args[0])
				}
			}

			client, err := getWebOSClient(opts)
			if err != nil {
				return err
			}
			host, _, _, _ := resolveTVParams(opts)
			out := cmd.OutOrStdout()
			actionStr := "muting"
			if !mute {
				actionStr = "unmuting"
			}
			fmt.Fprintf(out, "Sending %s to %s...\n", actionStr, host)

			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			if err := client.SetMute(ctx, mute); err != nil {
				return fmt.Errorf("send mute: %w", err)
			}
			if mute {
				fmt.Fprintln(out, "Mute sent (muted).")
			} else {
				fmt.Fprintln(out, "Mute sent (unmuted).")
			}
			return nil
		},
	}
}

func newTVAppsCmd(opts *TVOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "apps",
		Short:        "List installed applications / launch points",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := getWebOSClient(opts)
			if err != nil {
				return err
			}
			host, _, _, _ := resolveTVParams(opts)
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Querying launch points from %s...\n", host)

			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			payload, err := client.ListLaunchPoints(ctx)
			if err != nil {
				return fmt.Errorf("list launch points: %w", err)
			}
			fmt.Fprintln(out, string(payload))
			return nil
		},
	}
}

func newTVTagesschauCmd(opts *TVOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "tagesschau",
		Short:        "Launch Tagesschau app",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := getWebOSClient(opts)
			if err != nil {
				return err
			}
			host, _, _, _ := resolveTVParams(opts)
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Launching Tagesschau on %s...\n", host)

			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			if err := client.LaunchTagesschau(ctx); err != nil {
				return fmt.Errorf("launch Tagesschau: %w", err)
			}
			fmt.Fprintln(out, "Tagesschau launched.")
			return nil
		},
	}
}

func newTVArdCmd(opts *TVOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "ard",
		Short:        "Launch ARD Mediathek app",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := getWebOSClient(opts)
			if err != nil {
				return err
			}
			host, _, _, _ := resolveTVParams(opts)
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Launching ARD Mediathek on %s...\n", host)

			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			if err := client.LaunchArd(ctx); err != nil {
				return fmt.Errorf("launch ARD Mediathek: %w", err)
			}
			fmt.Fprintln(out, "ARD Mediathek launched.")
			return nil
		},
	}
}

func newTVLaunchCmd(opts *TVOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "launch <appId> [params-json]",
		Short:        "Launch an application by ID or alias (tagesschau, ard)",
		Args:         cobra.MinimumNArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			appID := args[0]
			client, err := getWebOSClient(opts)
			if err != nil {
				return err
			}
			host, _, _, _ := resolveTVParams(opts)
			out := cmd.OutOrStdout()

			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			switch appID {
			case "tagesschau":
				fmt.Fprintf(out, "Launching Tagesschau on %s...\n", host)
				if err := client.LaunchTagesschau(ctx); err != nil {
					return fmt.Errorf("launch Tagesschau: %w", err)
				}
				fmt.Fprintln(out, "Tagesschau launched.")
				return nil
			case "ard":
				fmt.Fprintf(out, "Launching ARD Mediathek on %s...\n", host)
				if err := client.LaunchArd(ctx); err != nil {
					return fmt.Errorf("launch ARD Mediathek: %w", err)
				}
				fmt.Fprintln(out, "ARD Mediathek launched.")
				return nil
			}

			var params map[string]any
			if len(args) >= 2 {
				if err := json.Unmarshal([]byte(args[1]), &params); err != nil {
					return fmt.Errorf("invalid params JSON: %w", err)
				}
			}

			fmt.Fprintf(out, "Launching %s on %s...\n", appID, host)
			resp, err := client.LaunchAppWithParams(ctx, appID, params)
			if err != nil {
				return fmt.Errorf("launch app %s: %w", appID, err)
			}
			fmt.Fprintln(out, string(resp))
			return nil
		},
	}
}

func newTVOpenCmd(opts *TVOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "open <target-uri>",
		Short:        "Open a URL or target URI on the TV",
		Args:         cobra.ExactArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			target := args[0]
			client, err := getWebOSClient(opts)
			if err != nil {
				return err
			}
			host, _, _, _ := resolveTVParams(opts)
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Opening target %s on %s...\n", target, host)

			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			resp, err := client.Open(ctx, target)
			if err != nil {
				return fmt.Errorf("open target: %w", err)
			}
			fmt.Fprintln(out, string(resp))
			return nil
		},
	}
}

func newTVDiscoverCmd(opts *TVOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "discover",
		Short:        "Discover webOS TVs on the local network via SSDP",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			fmt.Fprintln(out, "Scanning local network for webOS TVs via SSDP...")

			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			tvs, err := webos.DiscoverTVs(ctx, 3*time.Second)
			if err != nil {
				return fmt.Errorf("discovery failed: %w", err)
			}
			if len(tvs) == 0 {
				fmt.Fprintln(out, "No webOS TVs found on the local network.")
				return nil
			}

			keyStorePath, _ := webos.DefaultKeyStorePath()
			keyStore := webos.FileKeyStore{Path: keyStorePath}

			cfgPath := tvConfigPath(opts)
			persisted, _ := webos.LoadTvConfig(cfgPath)

			fmt.Fprintf(out, "Discovered %d TV(s):\n", len(tvs))
			for i, tv := range tvs {
				fmt.Fprintf(out, "\n[%d] %s\n", i+1, tv.Name)
				fmt.Fprintf(out, "    Host:         %s\n", tv.Host)
				if tv.ModelName != "" {
					fmt.Fprintf(out, "    Model:        %s (%s)\n", tv.ModelName, tv.ModelNumber)
				}
				tvClient := webos.NewClient(tv.Host, keyStore)
				wifiMAC, wiredMAC, err := tvClient.ResolveMacAddress(ctx)
				if err != nil {
					fmt.Fprintf(out, "    MAC:          (query failed: %v)\n", err)
					continue
				}
				if wifiMAC != "" {
					fmt.Fprintf(out, "    Wi-Fi MAC:    %s\n", wifiMAC)
				}
				if wiredMAC != "" {
					fmt.Fprintf(out, "    Wired MAC:    %s\n", wiredMAC)
				}

				// Save only for the configured TV, or the single TV found when none is configured.
				isConfigured := persisted != nil && persisted.Host != "" && persisted.Host == tv.Host
				isOnlyTV := len(tvs) == 1 && (persisted == nil || persisted.Host == "")
				if !isConfigured && !isOnlyTV {
					continue
				}
				cfg := persisted
				if cfg == nil {
					cfg = &webos.TvConfig{}
				}
				cfg.Host = tv.Host
				cfg.WifiMAC = webos.CanonicalMAC(wifiMAC)
				cfg.WiredMAC = webos.CanonicalMAC(wiredMAC)
				if cfg.MAC == "" {
					cfg.MAC = webos.CanonicalMAC(wiredMAC)
					if cfg.MAC == "" {
						cfg.MAC = webos.CanonicalMAC(wifiMAC)
					}
				}
				if err := webos.SaveTvConfig(cfgPath, cfg); err != nil {
					return fmt.Errorf("save discovered TV MACs to %s: %w", cfgPath, err)
				}
				persisted = cfg
				fmt.Fprintf(out, "    Saved to:     %s\n", cfgPath)
			}
			return nil
		},
	}
}

func newTVConfigCmd(opts *TVOptions) *cobra.Command {
	var cfgSetHost string
	var cfgSetMAC string
	var cfgSetName string

	cmd := &cobra.Command{
		Use:          "config",
		Short:        "View or set TV configuration (~/.config/smarthome/config.json)",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgPath := opts.ConfigPath
			if cfgPath == "" {
				var err error
				cfgPath, err = webos.DefaultConfigPath()
				if err != nil {
					return fmt.Errorf("resolving default config path: %w", err)
				}
			}

			persistedTvCfg, _ := webos.LoadTvConfig(cfgPath)
			out := cmd.OutOrStdout()

			if cfgSetHost != "" || cfgSetMAC != "" || cfgSetName != "" {
				current := persistedTvCfg
				if current == nil {
					current = &webos.TvConfig{}
				}
				if cfgSetHost != "" {
					current.Host = cfgSetHost
				}
				if cfgSetMAC != "" {
					current.MAC = webos.CanonicalMAC(cfgSetMAC)
				}
				if cfgSetName != "" {
					current.Name = cfgSetName
				}
				if err := webos.SaveTvConfig(cfgPath, current); err != nil {
					return fmt.Errorf("save TV config to %s: %w", cfgPath, err)
				}
				fmt.Fprintf(out, "TV config saved to %s:\n", cfgPath)
				fmt.Fprintf(out, "  Host: %s\n", current.Host)
				fmt.Fprintf(out, "  MAC:  %s\n", current.MAC)
				printTvMACs(out, current)
				if current.Name != "" {
					fmt.Fprintf(out, "  Name: %s\n", current.Name)
				}
				return nil
			}

			if persistedTvCfg == nil {
				fmt.Fprintln(out, "No TV configuration found. Set with: smarthome tv config --host <ip> --mac <mac> [--name <name>]")
			} else {
				fmt.Fprintf(out, "TV Configuration (%s):\n", cfgPath)
				fmt.Fprintf(out, "  Host: %s\n", persistedTvCfg.Host)
				fmt.Fprintf(out, "  MAC:  %s\n", persistedTvCfg.MAC)
				printTvMACs(out, persistedTvCfg)
				if persistedTvCfg.Name != "" {
					fmt.Fprintf(out, "  Name: %s\n", persistedTvCfg.Name)
				}
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&cfgSetHost, "host", "", "Set TV IP or hostname")
	cmd.Flags().StringVar(&cfgSetMAC, "mac", "", "Set TV MAC address")
	cmd.Flags().StringVar(&cfgSetName, "name", "", "Set TV friendly name")

	// Add 'get' and 'set' subcommands
	cmd.AddCommand(&cobra.Command{
		Use:          "get",
		Short:        "Print current TV configuration",
		SilenceUsage: true,
		RunE: func(c *cobra.Command, args []string) error {
			cfgPath := opts.ConfigPath
			if cfgPath == "" {
				cfgPath, _ = webos.DefaultConfigPath()
			}
			persisted, err := webos.LoadTvConfig(cfgPath)
			if err != nil {
				return fmt.Errorf("loading TV config: %w", err)
			}
			out := c.OutOrStdout()
			if persisted == nil {
				fmt.Fprintln(out, "No TV configuration found.")
				return nil
			}
			fmt.Fprintf(out, "TV Configuration (%s):\n", cfgPath)
			fmt.Fprintf(out, "  Host: %s\n", persisted.Host)
			fmt.Fprintf(out, "  MAC:  %s\n", persisted.MAC)
			printTvMACs(out, persisted)
			if persisted.Name != "" {
				fmt.Fprintf(out, "  Name: %s\n", persisted.Name)
			}
			return nil
		},
	})

	setCmd := &cobra.Command{
		Use:          "set",
		Short:        "Set TV configuration parameters",
		SilenceUsage: true,
		RunE: func(c *cobra.Command, args []string) error {
			cfgPath := opts.ConfigPath
			if cfgPath == "" {
				cfgPath, _ = webos.DefaultConfigPath()
			}
			current, _ := webos.LoadTvConfig(cfgPath)
			if current == nil {
				current = &webos.TvConfig{}
			}
			if cfgSetHost != "" {
				current.Host = cfgSetHost
			}
			if cfgSetMAC != "" {
				current.MAC = webos.CanonicalMAC(cfgSetMAC)
			}
			if cfgSetName != "" {
				current.Name = cfgSetName
			}
			if err := webos.SaveTvConfig(cfgPath, current); err != nil {
				return fmt.Errorf("save TV config: %w", err)
			}
			out := c.OutOrStdout()
			fmt.Fprintf(out, "TV config saved to %s:\n", cfgPath)
			fmt.Fprintf(out, "  Host: %s\n", current.Host)
			fmt.Fprintf(out, "  MAC:  %s\n", current.MAC)
			printTvMACs(out, current)
			if current.Name != "" {
				fmt.Fprintf(out, "  Name: %s\n", current.Name)
			}
			return nil
		},
	}
	setCmd.Flags().StringVar(&cfgSetHost, "host", "", "Set TV IP or hostname")
	setCmd.Flags().StringVar(&cfgSetMAC, "mac", "", "Set TV MAC address")
	setCmd.Flags().StringVar(&cfgSetName, "name", "", "Set TV friendly name")
	cmd.AddCommand(setCmd)

	return cmd
}

// printTvMACs prints the discovered Wi-Fi and wired MACs when they are known.
func printTvMACs(out io.Writer, cfg *webos.TvConfig) {
	if cfg.WifiMAC != "" {
		fmt.Fprintf(out, "  Wi-Fi MAC: %s\n", cfg.WifiMAC)
	}
	if cfg.WiredMAC != "" {
		fmt.Fprintf(out, "  Wired MAC: %s\n", cfg.WiredMAC)
	}
}

func newTVShareCmd(opts *TVOptions) *cobra.Command {
	shareOpts := &TVShareOptions{}

	cmd := &cobra.Command{
		Use:          "share",
		Aliases:      []string{"qr"},
		Short:        "Print TV configuration QR code for app import",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			host, mac, name, err := resolveTVParams(opts)
			if err != nil {
				return err
			}
			persisted, _ := webos.LoadTvConfig(tvConfigPath(opts))

			tvCfg := &webos.TvConfig{
				Host: host,
				MAC:  webos.CanonicalMAC(mac),
				Name: name,
			}
			if persisted != nil {
				tvCfg.WifiMAC = persisted.WifiMAC
				tvCfg.WiredMAC = persisted.WiredMAC
			}

			var payload string
			if shareOpts.Raw {
				payload, err = webos.EncodeTvConfigJSON(tvCfg)
				if err != nil {
					return fmt.Errorf("encoding JSON payload: %w", err)
				}
			} else if shareOpts.URI || tvCfg.WifiMAC != "" || tvCfg.WiredMAC != "" {
				// Compact tv1 carries only the primary MAC; the URI form keeps the discovered ones.
				payload = webos.EncodeTvConfigURI(tvCfg)
			} else {
				payload = webos.EncodeTvConfig(tvCfg)
			}

			out := cmd.OutOrStdout()
			fmt.Fprintln(out, "TV Configuration Sharing QR Code:")
			fmt.Fprintf(out, "  Host: %s\n", tvCfg.Host)
			fmt.Fprintf(out, "  MAC:  %s\n", tvCfg.MAC)
			printTvMACs(out, tvCfg)
			if tvCfg.Name != "" {
				fmt.Fprintf(out, "  Name: %s\n", tvCfg.Name)
			}
			fmt.Fprintf(out, "  Payload: %s\n\n", payload)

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
				termqr.WithInvert(shareOpts.Invert),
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

			fmt.Fprintln(out, "\nScan this QR code with the Smarthome app to import TV settings.")
			return nil
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&shareOpts.Format, "format", "half", "Render format: half (default), sextant, quad, full")
	flags.BoolVar(&shareOpts.Half, "half", false, "Use 1x2 Unicode half-blocks (default)")
	flags.BoolVar(&shareOpts.Sextant, "sextant", false, "Use 2x3 Unicode legacy computing sextant blocks")
	flags.BoolVar(&shareOpts.Quad, "quad", false, "Use 2x2 Unicode quadrant blocks")
	flags.BoolVar(&shareOpts.Full, "full", false, "Use 1x1 full module blocks (██ or spaces)")
	flags.BoolVar(&shareOpts.Both, "both", false, "Render both standard and inverted QR variants side-by-side")
	flags.BoolVarP(&shareOpts.Invert, "invert", "i", false, "Invert QR code (for dark terminal backgrounds)")
	flags.BoolVar(&shareOpts.URI, "uri", false, "Wrap TV config in smarthome://tv deep link")
	flags.BoolVar(&shareOpts.Raw, "raw", false, "Output standard JSON envelope instead of compact format")

	return cmd
}

func newTVBonusCmd(opts *TVOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "bonus",
		Short:        "Add 45-minute bonus time (+45m) via FRITZ!Box TR-064 for the configured TV",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			host, _, _, _ := resolveTVParams(opts)
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Extending bonus time (+45m) for %s via FRITZ!Box TR-064...\n", host)

			cfg, err := fritzbox.LoadConfig("", fritzbox.DefaultRole)
			if err != nil {
				return fmt.Errorf("load FRITZ!Box credentials: %w", err)
			}
			fbHost := fritzbox.DefaultBaseURL
			if cfg.Host != "" {
				fbHost = cfg.Host
			}
			fbClient := fritzbox.NewTR064Client(fbHost, cfg.User, cfg.Pass)

			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			res, err := fbClient.AddTicketTimeToHostEntryByIP(ctx, host)
			if err != nil {
				return fmt.Errorf("add bonus time: %w", err)
			}
			fmt.Fprintf(out, "Bonus time added (+45m) for %s!\n", host)
			fmt.Fprintf(out, "  Time Used:          %d min\n", res.TimeUsed)
			fmt.Fprintf(out, "  Time Max:           %d min\n", res.TimeMax)
			fmt.Fprintf(out, "  Ticket Valid:       %d min\n", res.TicketValid)
			fmt.Fprintf(out, "  Tickets In Advance: %d\n", res.TicketsInAdvance)
			return nil
		},
	}
}

func newTVBlockCmd(opts *TVOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "block",
		Short:        "Block internet access via FRITZ!Box TR-064 for the configured TV",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			host, _, _, _ := resolveTVParams(opts)
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Blocking internet access for %s via FRITZ!Box TR-064...\n", host)

			cfg, err := fritzbox.LoadConfig("", fritzbox.DefaultRole)
			if err != nil {
				return fmt.Errorf("load FRITZ!Box credentials: %w", err)
			}
			fbHost := fritzbox.DefaultBaseURL
			if cfg.Host != "" {
				fbHost = cfg.Host
			}
			fbClient := fritzbox.NewTR064Client(fbHost, cfg.User, cfg.Pass)

			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			if err := fbClient.DisallowWANAccessByIP(ctx, host, true); err != nil {
				return fmt.Errorf("block internet: %w", err)
			}
			fmt.Fprintf(out, "Internet access blocked for %s.\n", host)
			return nil
		},
	}
}

func newTVUnblockCmd(opts *TVOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "unblock",
		Short:        "Unblock internet access via FRITZ!Box TR-064 for the configured TV",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			host, _, _, _ := resolveTVParams(opts)
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Unblocking internet access for %s via FRITZ!Box TR-064...\n", host)

			cfg, err := fritzbox.LoadConfig("", fritzbox.DefaultRole)
			if err != nil {
				return fmt.Errorf("load FRITZ!Box credentials: %w", err)
			}
			fbHost := fritzbox.DefaultBaseURL
			if cfg.Host != "" {
				fbHost = cfg.Host
			}
			fbClient := fritzbox.NewTR064Client(fbHost, cfg.User, cfg.Pass)

			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			if err := fbClient.DisallowWANAccessByIP(ctx, host, false); err != nil {
				return fmt.Errorf("unblock internet: %w", err)
			}
			fmt.Fprintf(out, "Internet access unblocked for %s.\n", host)
			return nil
		},
	}
}

func newTVNowCmd(opts *TVOptions) *cobra.Command {
	return &cobra.Command{
		Use:          "now",
		Aliases:      []string{"current", "show", "channel"},
		Short:        "Display current playing show, channel, or foreground app",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := getWebOSClient(opts)
			if err != nil {
				return err
			}
			host, _, _, _ := resolveTVParams(opts)
			out := cmd.OutOrStdout()

			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			now, err := client.GetNowPlaying(ctx)
			if err != nil {
				return fmt.Errorf("get now playing: %w", err)
			}

			fmt.Fprintf(out, "Now playing on %s:\n", host)
			if now.Title != "" {
				fmt.Fprintf(out, "  Title:    %s\n", now.Title)
			}
			if now.Subtitle != "" && now.Subtitle != now.Title {
				fmt.Fprintf(out, "  Details:  %s\n", now.Subtitle)
			}
			if now.AppName != "" {
				fmt.Fprintf(out, "  App:      %s\n", now.AppName)
			}
			if now.Channel != nil {
				if now.Channel.ChannelName != "" {
					fmt.Fprintf(out, "  Channel:  %s\n", now.Channel.ChannelName)
				}
				if now.Channel.ChannelNumber != "" {
					fmt.Fprintf(out, "  Number:   %s\n", now.Channel.ChannelNumber)
				}
			}
			return nil
		},
	}
}
