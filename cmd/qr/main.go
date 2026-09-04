package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
	"github.com/ubunatic/smarthome/internal/termqr"
)

func parseRecoveryLevel(level string) qrcode.RecoveryLevel {
	switch strings.ToUpper(strings.TrimSpace(level)) {
	case "L", "LOW":
		return qrcode.Low
	case "M", "MEDIUM":
		return qrcode.Medium
	case "H", "HIGH":
		return qrcode.High
	case "Q", "HIGHEST":
		return qrcode.Highest
	default:
		return qrcode.Medium
	}
}

func main() {
	var (
		invert      bool
		sideBySide  bool
		quadrants   bool
		sextant     bool
		sextants    bool
		half        bool
		full        bool
		blocks      bool
		quietZone   int
		levelStr    string
	)

	flag.BoolVar(&sideBySide, "both", false, "Render both standard (b/w) and inverted (w/b) variants side-by-side")
	flag.BoolVar(&sideBySide, "side-by-side", false, "Render both standard and inverted variants side-by-side (alias)")
	flag.BoolVar(&invert, "invert", false, "Invert dark and light modules (recommended for dark terminal backgrounds)")
	flag.BoolVar(&invert, "i", false, "Invert dark and light modules (shorthand)")
	flag.BoolVar(&half, "half", false, "Use 1x2 Unicode half-blocks (default)")
	flag.BoolVar(&quadrants, "quad", false, "Use 2x2 Unicode quadrant blocks")
	flag.BoolVar(&quadrants, "quadrants", false, "Use 2x2 Unicode quadrant blocks (alias)")
	flag.BoolVar(&sextant, "sextant", false, "Use 2x3 Unicode legacy computing sextant blocks")
	flag.BoolVar(&sextants, "sextants", false, "Use 2x3 Unicode legacy computing sextant blocks (alias)")
	flag.BoolVar(&full, "full", false, "Use 1x1 full module blocks (██ or spaces)")
	flag.BoolVar(&blocks, "blocks", false, "Use 1x1 full module blocks (alias)")
	flag.IntVar(&quietZone, "quiet-zone", termqr.DefaultQuietZone, "Quiet zone border size in modules")
	flag.IntVar(&quietZone, "q", termqr.DefaultQuietZone, "Quiet zone border size in modules (shorthand)")
	flag.StringVar(&levelStr, "level", "M", "QR error recovery level: L (7%), M (15%), H (25%), Q (30%)")
	flag.StringVar(&levelStr, "l", "M", "QR error recovery level (shorthand)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: qr [options] [text or URL]\n\n")
		fmt.Fprintf(os.Stderr, "Renders QR codes in terminal using Unicode 1x2 half-blocks, 2x3 sextants, 2x2 quadrants, or 1x1 blocks.\n")
		fmt.Fprintf(os.Stderr, "If no text is provided as an argument, input is read from standard input.\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	var content string
	args := flag.Args()
	if len(args) > 0 {
		content = strings.Join(args, " ")
	} else {
		// Read from stdin
		stat, err := os.Stdin.Stat()
		if err == nil && (stat.Mode()&os.ModeCharDevice) != 0 {
			// Interactive terminal with no pipe and no args
			flag.Usage()
			os.Exit(1)
		}
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading from stdin: %v\n", err)
			os.Exit(1)
		}
		content = strings.TrimRight(string(data), "\r\n")
	}

	if content == "" {
		fmt.Fprintf(os.Stderr, "Error: content to encode is empty\n")
		os.Exit(1)
	}

	format := termqr.FormatHalfBlocks
	if sextant || sextants {
		format = termqr.FormatSextants
	} else if quadrants {
		format = termqr.FormatQuadrants
	} else if full || blocks {
		format = termqr.FormatBlocks
	} else if half {
		format = termqr.FormatHalfBlocks
	}

	opts := []termqr.Option{
		termqr.WithFormat(format),
		termqr.WithInvert(invert),
		termqr.WithQuietZone(quietZone),
		termqr.WithRecoveryLevel(parseRecoveryLevel(levelStr)),
	}

	if sideBySide {
		if err := termqr.PrintSideBySide(content, opts...); err != nil {
			fmt.Fprintf(os.Stderr, "Error generating QR code: %v\n", err)
			os.Exit(1)
		}
	} else {
		if err := termqr.Print(content, opts...); err != nil {
			fmt.Fprintf(os.Stderr, "Error generating QR code: %v\n", err)
			os.Exit(1)
		}
	}
}
