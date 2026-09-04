package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ubunatic/smarthome/internal/fritzbox"
	"github.com/ubunatic/smarthome/internal/webos"
)

const (
	defaultHost = "tv.local"
	defaultMAC  = webos.DefaultMAC
	usageText   = `Usage: example-tv [-host <ip>] [-mac <mac>] <command>

Commands:
  on      Turn on Example TV via Wake-on-LAN
  off     Turn off Example TV (pairs automatically if needed)
  pair    Pair with Example TV and save the client-key
  play    Resume/play media playback
  pause   Pause media playback
  apps        List installed applications / launch points
  tagesschau  Launch Tagesschau app
  ard         Launch ARD Mediathek app
  discover    Discover webOS TVs on the local network via SSDP
  bonus       Add 45-minute bonus time (+45m) via FRITZ!Box TR-064
  block       Block internet access via FRITZ!Box TR-064
  unblock     Unblock internet access via FRITZ!Box TR-064
  launch      Launch an application by ID (optional: JSON params)
  open        Open a URL / target URI
`
)

func main() {
	hostFlag := flag.String("host", defaultHost, "IP or hostname of Example TV")
	macFlag := flag.String("mac", defaultMAC, "MAC address of Example TV for Wake-on-LAN")
	timeoutFlag := flag.Duration("timeout", 30*time.Second, "Timeout for command completion (includes user pairing prompt approval)")
	flag.Usage = func() {
		fmt.Fprint(os.Stderr, usageText)
		flag.PrintDefaults()
	}
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		flag.Usage()
		os.Exit(1)
	}

	subcmd := args[0]

	keyStorePath, err := webos.DefaultKeyStorePath()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error resolving key store path: %v\n", err)
		os.Exit(1)
	}

	keyStore := webos.FileKeyStore{Path: keyStorePath}
	client := webos.NewClient(*hostFlag, keyStore)

	ctx, cancel := context.WithTimeout(context.Background(), *timeoutFlag)
	defer cancel()

	switch subcmd {
	case "on":
		fmt.Printf("Waking up Example TV (MAC: %s)...\n", *macFlag)
		if err := webos.WakeOnLan(*macFlag, webos.DefaultBroadcast); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to send Wake-on-LAN packet: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Wake-on-LAN magic packet sent.")

	case "pair":
		fmt.Printf("Connecting to %s to pair (check TV screen if prompted)...\n", *hostFlag)
		key, err := client.Pair(ctx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Pairing failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Pairing successful! Client key saved to %s (key: %s)\n", keyStorePath, key)

	case "off":
		fmt.Printf("Turning off %s...\n", *hostFlag)
		if err := client.TurnOff(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to turn off TV: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Example TV is turning off.")

	case "play":
		fmt.Printf("Sending play to %s...\n", *hostFlag)
		if err := client.Play(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to send play: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Play sent.")

	case "pause":
		fmt.Printf("Sending pause to %s...\n", *hostFlag)
		if err := client.Pause(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to send pause: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Pause sent.")

	case "apps":
		fmt.Printf("Querying launch points from %s...\n", *hostFlag)
		payload, err := client.ListLaunchPoints(ctx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to list launch points: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(payload))

	case "tagesschau":
		fmt.Printf("Launching Tagesschau on %s...\n", *hostFlag)
		if err := client.LaunchTagesschau(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to launch Tagesschau: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Tagesschau launched.")

	case "ard":
		fmt.Printf("Launching ARD Mediathek on %s...\n", *hostFlag)
		if err := client.LaunchArd(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to launch ARD Mediathek: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("ARD Mediathek launched.")

	case "discover":
		fmt.Println("Scanning local network for webOS TVs via SSDP...")
		tvs, err := webos.DiscoverTVs(ctx, 3*time.Second)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Discovery failed: %v\n", err)
			os.Exit(1)
		}
		if len(tvs) == 0 {
			fmt.Println("No webOS TVs found on the local network.")
			return
		}
		fmt.Printf("Discovered %d TV(s):\n", len(tvs))
		for i, tv := range tvs {
			fmt.Printf("\n[%d] %s\n", i+1, tv.Name)
			fmt.Printf("    Host:         %s\n", tv.Host)
			if tv.ModelName != "" {
				fmt.Printf("    Model:        %s (%s)\n", tv.ModelName, tv.ModelNumber)
			}
			// Attempt to resolve MAC address via SSAP
			tvClient := webos.NewClient(tv.Host, keyStore)
			wifiMAC, wiredMAC, err := tvClient.ResolveMacAddress(ctx)
			if err == nil {
				if wifiMAC != "" {
					fmt.Printf("    Wi-Fi MAC:    %s\n", wifiMAC)
				}
				if wiredMAC != "" {
					fmt.Printf("    Wired MAC:    %s\n", wiredMAC)
				}
			} else {
				fmt.Printf("    MAC:          (query failed: %v)\n", err)
			}
		}

	case "bonus":
		fmt.Printf("Extending bonus time (+45m) for %s via FRITZ!Box TR-064...\n", *hostFlag)
		cfg, err := fritzbox.LoadConfig("", fritzbox.DefaultRole)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to load FRITZ!Box credentials: %v\n", err)
			os.Exit(1)
		}
		host := fritzbox.DefaultBaseURL
		if cfg.Host != "" {
			host = cfg.Host
		}
		fbClient := fritzbox.NewTR064Client(host, cfg.User, cfg.Pass)
		res, err := fbClient.AddTicketTimeToHostEntryByIP(ctx, *hostFlag)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to add bonus time: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Bonus time added (+45m) for %s!\n", *hostFlag)
		fmt.Printf("  Time Used:          %d min\n", res.TimeUsed)
		fmt.Printf("  Time Max:           %d min\n", res.TimeMax)
		fmt.Printf("  Ticket Valid:       %d min\n", res.TicketValid)
		fmt.Printf("  Tickets In Advance: %d\n", res.TicketsInAdvance)

	case "block":
		fmt.Printf("Blocking internet access for %s via FRITZ!Box TR-064...\n", *hostFlag)
		cfg, err := fritzbox.LoadConfig("", fritzbox.DefaultRole)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to load FRITZ!Box credentials: %v\n", err)
			os.Exit(1)
		}
		host := fritzbox.DefaultBaseURL
		if cfg.Host != "" {
			host = cfg.Host
		}
		fbClient := fritzbox.NewTR064Client(host, cfg.User, cfg.Pass)
		if err := fbClient.DisallowWANAccessByIP(ctx, *hostFlag, true); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to block internet: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Internet access blocked for %s.\n", *hostFlag)

	case "unblock":
		fmt.Printf("Unblocking internet access for %s via FRITZ!Box TR-064...\n", *hostFlag)
		cfg, err := fritzbox.LoadConfig("", fritzbox.DefaultRole)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to load FRITZ!Box credentials: %v\n", err)
			os.Exit(1)
		}
		host := fritzbox.DefaultBaseURL
		if cfg.Host != "" {
			host = cfg.Host
		}
		fbClient := fritzbox.NewTR064Client(host, cfg.User, cfg.Pass)
		if err := fbClient.DisallowWANAccessByIP(ctx, *hostFlag, false); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to unblock internet: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Internet access unblocked for %s.\n", *hostFlag)

	case "launch":
		if len(args) < 2 {
			fmt.Fprintf(os.Stderr, "Usage: example-tv launch <appId> [params-json]\n")
			os.Exit(1)
		}
		appID := args[1]
		var params map[string]any
		if len(args) >= 3 {
			if err := json.Unmarshal([]byte(args[2]), &params); err != nil {
				fmt.Fprintf(os.Stderr, "Invalid params JSON: %v\n", err)
				os.Exit(1)
			}
		}
		fmt.Printf("Launching %s on %s...\n", appID, *hostFlag)
		resp, err := client.LaunchAppWithParams(ctx, appID, params)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to launch app: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(resp))

	case "open":
		if len(args) < 2 {
			fmt.Fprintf(os.Stderr, "Usage: example-tv open <target-uri>\n")
			os.Exit(1)
		}
		target := args[1]
		fmt.Printf("Opening target %s on %s...\n", target, *hostFlag)
		resp, err := client.Open(ctx, target)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to open target: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(resp))

	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", subcmd)
		flag.Usage()
		os.Exit(1)
	}
}
