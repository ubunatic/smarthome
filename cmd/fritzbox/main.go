package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ubunatic/smarthome/internal/fritzbox"
	"github.com/ubunatic/smarthome/internal/termqr"
)

const (
	defaultIP  = ""
	defaultURL = "https://fritz.box:49443"
	usageText  = `Usage: fritzbox <command> [options]

Commands:
  status   Show filter and time budget status for a host
  extend   Add 45-minute bonus ticket to a host
  block    Block WAN/internet access for a host
  unblock  Unblock WAN/internet access for a host
  share    Display FRITZ!Box configuration QR code for app pairing (alias: qr)

Options:
  -ip string
        Target host IPv4 address (or configure default)
  -host string
        FRITZ!Box base URL (default "https://fritz.box:49443")
  -config string
        Path to credentials JSON (defaults to ~/.config/smarthome/fritzbox.json)
  -role string
        Credential role to use for a multi-role config file (default "admin")
`
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usageText)
		os.Exit(1)
	}

	subcmd := os.Args[1]

	statusCmd := flag.NewFlagSet("status", flag.ExitOnError)
	statusIP := statusCmd.String("ip", defaultIP, "Target host IPv4 address")
	statusHost := statusCmd.String("host", defaultURL, "FRITZ!Box base URL")
	statusConfig := statusCmd.String("config", "", "Path to credentials JSON")
	statusRole := statusCmd.String("role", fritzbox.DefaultRole, "Credential role to use for a multi-role config file")

	statusCmd.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: fritzbox status [options]\n\nShow filter and time budget status for a host.\n\nOptions:\n")
		statusCmd.PrintDefaults()
	}

	extendCmd := flag.NewFlagSet("extend", flag.ExitOnError)
	extendIP := extendCmd.String("ip", defaultIP, "Target host IPv4 address")
	extendHost := extendCmd.String("host", defaultURL, "FRITZ!Box base URL")
	extendConfig := extendCmd.String("config", "", "Path to credentials JSON")
	extendRole := extendCmd.String("role", fritzbox.DefaultRole, "Credential role to use for a multi-role config file")
	extendCmd.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: fritzbox extend [options]\n\nAdd 45-minute bonus ticket to a host.\n\nOptions:\n")
		extendCmd.PrintDefaults()
	}

	blockCmd := flag.NewFlagSet("block", flag.ExitOnError)
	blockIP := blockCmd.String("ip", defaultIP, "Target host IPv4 address")
	blockHost := blockCmd.String("host", defaultURL, "FRITZ!Box base URL")
	blockConfig := blockCmd.String("config", "", "Path to credentials JSON")
	blockRole := blockCmd.String("role", fritzbox.DefaultRole, "Credential role to use for a multi-role config file")
	blockCmd.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: fritzbox block [options]\n\nBlock WAN/internet access for a host.\n\nOptions:\n")
		blockCmd.PrintDefaults()
	}

	unblockCmd := flag.NewFlagSet("unblock", flag.ExitOnError)
	unblockIP := unblockCmd.String("ip", defaultIP, "Target host IPv4 address")
	unblockHost := unblockCmd.String("host", defaultURL, "FRITZ!Box base URL")
	unblockConfig := unblockCmd.String("config", "", "Path to credentials JSON")
	unblockRole := unblockCmd.String("role", fritzbox.DefaultRole, "Credential role to use for a multi-role config file")
	unblockCmd.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: fritzbox unblock [options]\n\nUnblock WAN/internet access for a host.\n\nOptions:\n")
		unblockCmd.PrintDefaults()
	}

	shareCmd := flag.NewFlagSet("share", flag.ExitOnError)
	shareHost := shareCmd.String("host", defaultURL, "FRITZ!Box base URL")
	shareConfig := shareCmd.String("config", "", "Path to credentials JSON")
	shareRole := shareCmd.String("role", fritzbox.DefaultRole, "Credential role to use for a multi-role config file")
	sharePin := shareCmd.String("pin", "", "6-digit pairing PIN (auto-generated if empty)")
	shareSecret := shareCmd.String("secret", fritzbox.DefaultAppSecret, "App pairing shared secret")
	shareFormat := shareCmd.String("format", "half", "Render format: half (default), sextant, quad, full")
	shareHalf := shareCmd.Bool("half", false, "Use 1x2 Unicode half-blocks (default)")
	shareSextant := shareCmd.Bool("sextant", false, "Use 2x3 Unicode legacy computing sextant blocks")
	shareQuad := shareCmd.Bool("quad", false, "Use 2x2 Unicode quadrant blocks")
	shareFull := shareCmd.Bool("full", false, "Use 1x1 full module blocks (██ or spaces)")
	shareBoth := shareCmd.Bool("both", false, "Render both standard and inverted QR variants side-by-side")
	shareInvert := shareCmd.Bool("invert", false, "Invert QR code (for dark terminal backgrounds)")
	shareInvertShort := shareCmd.Bool("i", false, "Invert QR code (shorthand)")
	shareRaw := shareCmd.Bool("raw", false, "Encode raw JSON credentials instead of encrypted envelope")
	shareURI := shareCmd.Bool("uri", false, "Wrap encrypted payload in smarthome://pair deep link URI for system camera scanners")
	shareCmd.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: fritzbox share [options]\n\nDisplay FRITZ!Box configuration QR code for app pairing.\n\nOptions:\n")
		shareCmd.PrintDefaults()
	}

	switch subcmd {
	case "status":
		statusCmd.Parse(os.Args[2:])
		cfg, err := fritzbox.LoadConfig(*statusConfig, *statusRole)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading credentials: %v\n", err)
			os.Exit(1)
		}
		host := *statusHost
		if cfg.Host != "" && *statusHost == defaultURL {
			host = cfg.Host
		}
		client := fritzbox.NewTR064Client(host, cfg.User, cfg.Pass)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		entry, err := client.GetHostEntryByIP(ctx, *statusIP)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to get host status for %s: %v\n", *statusIP, err)
			os.Exit(1)
		}

		fmt.Printf("Host Status for %s (%s):\n", entry.HostName, *statusIP)
		fmt.Printf("  Profile ID:         %s\n", entry.FilterProfileID)
		fmt.Printf("  WAN Access:         %s\n", entry.WANAccess)
		fmt.Printf("  Time Used:          %d min\n", entry.TimeUsed)
		fmt.Printf("  Time Max:           %d min\n", entry.TimeMax)
		fmt.Printf("  Ticket Valid:       %d min\n", entry.TicketValid)
		fmt.Printf("  Tickets In Advance: %d\n", entry.TicketsInAdvance)
		fmt.Printf("  Is Time Shared:     %v\n", entry.IsTimeShared)

	case "extend":
		extendCmd.Parse(os.Args[2:])
		cfg, err := fritzbox.LoadConfig(*extendConfig, *extendRole)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading credentials: %v\n", err)
			os.Exit(1)
		}
		host := *extendHost
		if cfg.Host != "" && *extendHost == defaultURL {
			host = cfg.Host
		}
		client := fritzbox.NewTR064Client(host, cfg.User, cfg.Pass)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		res, err := client.AddTicketTimeToHostEntryByIP(ctx, *extendIP)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to add bonus time for %s: %v\n", *extendIP, err)
			os.Exit(1)
		}

		fmt.Printf("Bonus time added (+45m) for %s!\n", *extendIP)
		fmt.Printf("  Time Used:          %d min\n", res.TimeUsed)
		fmt.Printf("  Time Max:           %d min\n", res.TimeMax)
		fmt.Printf("  Ticket Valid:       %d min\n", res.TicketValid)
		fmt.Printf("  Tickets In Advance: %d\n", res.TicketsInAdvance)

	case "block":
		blockCmd.Parse(os.Args[2:])
		cfg, err := fritzbox.LoadConfig(*blockConfig, *blockRole)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading credentials: %v\n", err)
			os.Exit(1)
		}
		host := *blockHost
		if cfg.Host != "" && *blockHost == defaultURL {
			host = cfg.Host
		}
		client := fritzbox.NewTR064Client(host, cfg.User, cfg.Pass)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := client.DisallowWANAccessByIP(ctx, *blockIP, true); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to block internet for %s: %v\n", *blockIP, err)
			os.Exit(1)
		}
		fmt.Printf("Internet access blocked for %s.\n", *blockIP)

	case "unblock":
		unblockCmd.Parse(os.Args[2:])
		cfg, err := fritzbox.LoadConfig(*unblockConfig, *unblockRole)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading credentials: %v\n", err)
			os.Exit(1)
		}
		host := *unblockHost
		if cfg.Host != "" && *unblockHost == defaultURL {
			host = cfg.Host
		}
		client := fritzbox.NewTR064Client(host, cfg.User, cfg.Pass)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := client.DisallowWANAccessByIP(ctx, *unblockIP, false); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to unblock internet for %s: %v\n", *unblockIP, err)
			os.Exit(1)
		}
		fmt.Printf("Internet access unblocked for %s.\n", *unblockIP)

	case "share", "qr":
		shareCmd.Parse(os.Args[2:])
		cfg, err := fritzbox.LoadConfig(*shareConfig, *shareRole)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading credentials: %v\n", err)
			os.Exit(1)
		}
		if cfg.Host == "" || *shareHost != defaultURL {
			cfg.Host = *shareHost
		}

		var payload string
		today := time.Now()
		pin := *sharePin
		invert := *shareInvert || *shareInvertShort

		if *shareRaw {
			host, port, err := fritzbox.ParseHostAndPort(cfg.Host)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error parsing host: %v\n", err)
				os.Exit(1)
			}
			creds := fritzbox.ShareCredentials{
				Host:     host,
				Port:     port,
				Username: cfg.User,
				Password: cfg.Pass,
			}
			rawBytes, _ := json.Marshal(creds)
			payload = string(rawBytes)
			fmt.Println("FRITZ!Box Account QR Code (Raw JSON):")
		} else {
			if pin == "" {
				pin, err = fritzbox.GeneratePairingCode()
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error generating pairing PIN: %v\n", err)
					os.Exit(1)
				}
			}
			payload, err = fritzbox.EncryptSharePayload(cfg, pin, *shareSecret, today)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error encrypting share payload: %v\n", err)
				os.Exit(1)
			}
			if *shareURI {
				payload = "smarthome://pair?p=" + payload
			}
			fmt.Println("FRITZ!Box Account Pairing QR Code:")
			fmt.Printf("  Pairing PIN: %s (valid for today: %s)\n\n", pin, today.Format("2006-01-02"))
		}

		format, err := termqr.ParseFormat(*shareFormat)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		if *shareSextant {
			format = termqr.FormatSextants
		} else if *shareQuad {
			format = termqr.FormatQuadrants
		} else if *shareFull {
			format = termqr.FormatBlocks
		} else if *shareHalf {
			format = termqr.FormatHalfBlocks
		}

		opts := []termqr.Option{
			termqr.WithFormat(format),
			termqr.WithInvert(invert),
		}

		if *shareBoth {
			if err := termqr.PrintSideBySide(payload, opts...); err != nil {
				fmt.Fprintf(os.Stderr, "Error rendering QR code: %v\n", err)
				os.Exit(1)
			}
		} else {
			if err := termqr.Print(payload, opts...); err != nil {
				fmt.Fprintf(os.Stderr, "Error rendering QR code: %v\n", err)
				os.Exit(1)
			}
		}

		if !*shareRaw {
			fmt.Printf("\n🔑 Pairing PIN: %s (valid for today: %s)\n", pin, today.Format("2006-01-02"))
			fmt.Printf("Scan the QR code above with the Smarthome app, then enter the 6-digit PIN.\n")
		}

	case "-h", "--help", "help":
		fmt.Print(usageText)

	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n%s", subcmd, usageText)
		os.Exit(1)
	}
}
