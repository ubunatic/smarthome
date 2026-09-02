package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ubunatic/smarthome/internal/webos"
)

const (
	defaultHost = "198.51.100.50"
	usageText   = `Usage: example-tv [-host <ip>] <command>

Commands:
  off     Turn off Example TV (pairs automatically if needed)
  pair    Pair with Example TV and save the client-key
  play    Resume/play media playback
  pause   Pause media playback
`
)

func main() {
	hostFlag := flag.String("host", defaultHost, "IP or hostname of Example TV")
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

	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", subcmd)
		flag.Usage()
		os.Exit(1)
	}
}
