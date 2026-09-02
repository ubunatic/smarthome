package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ubunatic/smarthome/internal/fritzbox"
)

const (
	defaultIP  = "198.51.100.50"
	defaultURL = "https://fritz.box:49443"
	usageText  = `Usage: fritzbox <command> [options]

Commands:
  status   Show filter and time budget status for a host
  extend   Add 45-minute bonus ticket to a host
  block    Block WAN/internet access for a host
  unblock  Unblock WAN/internet access for a host

Options:
  -ip string
        Target host IPv4 address (default "198.51.100.50")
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

	extendCmd := flag.NewFlagSet("extend", flag.ExitOnError)
	extendIP := extendCmd.String("ip", defaultIP, "Target host IPv4 address")
	extendHost := extendCmd.String("host", defaultURL, "FRITZ!Box base URL")
	extendConfig := extendCmd.String("config", "", "Path to credentials JSON")
	extendRole := extendCmd.String("role", fritzbox.DefaultRole, "Credential role to use for a multi-role config file")

	blockCmd := flag.NewFlagSet("block", flag.ExitOnError)
	blockIP := blockCmd.String("ip", defaultIP, "Target host IPv4 address")
	blockHost := blockCmd.String("host", defaultURL, "FRITZ!Box base URL")
	blockConfig := blockCmd.String("config", "", "Path to credentials JSON")
	blockRole := blockCmd.String("role", fritzbox.DefaultRole, "Credential role to use for a multi-role config file")

	unblockCmd := flag.NewFlagSet("unblock", flag.ExitOnError)
	unblockIP := unblockCmd.String("ip", defaultIP, "Target host IPv4 address")
	unblockHost := unblockCmd.String("host", defaultURL, "FRITZ!Box base URL")
	unblockConfig := unblockCmd.String("config", "", "Path to credentials JSON")
	unblockRole := unblockCmd.String("role", fritzbox.DefaultRole, "Credential role to use for a multi-role config file")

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

	case "-h", "--help", "help":
		fmt.Print(usageText)

	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n%s", subcmd, usageText)
		os.Exit(1)
	}
}
