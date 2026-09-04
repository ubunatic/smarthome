package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
	"github.com/spf13/cobra"
	"github.com/ubunatic/smarthome/internal/termqr"
)

// QROptions contains the flags for rendering QR codes.
type QROptions struct {
	Format    string
	Half      bool
	Sextant   bool
	Quad      bool
	Full      bool
	Both      bool
	Invert    bool
	QuietZone int
	Level     string
}

// ParseRecoveryLevel converts a string into qrcode.RecoveryLevel.
func ParseRecoveryLevel(level string) qrcode.RecoveryLevel {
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

// NewQRCmd returns the standalone QR printer command.
func NewQRCmd() *cobra.Command {
	opts := &QROptions{}

	cmd := &cobra.Command{
		Use:   "qr [text or URL]",
		Short: "Render QR codes in terminal using Unicode blocks",
		Long: `Renders QR codes in terminal using Unicode 1x2 half-blocks, 2x3 sextants, 2x2 quadrants, or 1x1 full blocks.
If no text is provided as an argument, input is read from standard input.`,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runQR(cmd, args, opts)
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&opts.Format, "format", "half", "Render format: half (default), sextant, quad, full")
	flags.BoolVar(&opts.Half, "half", false, "Use 1x2 Unicode half-blocks (default)")
	flags.BoolVar(&opts.Sextant, "sextant", false, "Use 2x3 Unicode legacy computing sextant blocks")
	flags.BoolVar(&opts.Quad, "quad", false, "Use 2x2 Unicode quadrant blocks")
	flags.BoolVar(&opts.Full, "full", false, "Use 1x1 full module blocks (██ or spaces)")
	flags.BoolVar(&opts.Both, "both", false, "Render both standard (b/w) and inverted (w/b) variants side-by-side")
	flags.BoolVarP(&opts.Invert, "invert", "i", false, "Invert dark and light modules (for dark terminal backgrounds)")
	flags.IntVarP(&opts.QuietZone, "quiet-zone", "q", termqr.DefaultQuietZone, "Quiet zone border size in modules")
	flags.StringVarP(&opts.Level, "level", "l", "M", "QR error recovery level: L (7%), M (15%), H (25%), Q (30%)")

	return cmd
}

func runQR(cmd *cobra.Command, args []string, opts *QROptions) error {
	var content string
	if len(args) > 0 {
		content = strings.Join(args, " ")
	} else {
		in := cmd.InOrStdin()
		if f, ok := in.(*os.File); ok {
			stat, err := f.Stat()
			if err == nil && (stat.Mode()&os.ModeCharDevice) != 0 {
				return fmt.Errorf("no content provided (pass as argument or pipe via stdin)")
			}
		}
		data, err := io.ReadAll(in)
		if err != nil {
			return fmt.Errorf("reading from stdin: %w", err)
		}
		content = strings.TrimRight(string(data), "\r\n")
	}

	if content == "" {
		return fmt.Errorf("content to encode is empty")
	}

	format, err := termqr.ParseFormat(opts.Format)
	if err != nil {
		return fmt.Errorf("parse format: %w", err)
	}
	if opts.Sextant {
		format = termqr.FormatSextants
	} else if opts.Quad {
		format = termqr.FormatQuadrants
	} else if opts.Full {
		format = termqr.FormatBlocks
	} else if opts.Half {
		format = termqr.FormatHalfBlocks
	}

	termOpts := []termqr.Option{
		termqr.WithFormat(format),
		termqr.WithInvert(opts.Invert),
		termqr.WithQuietZone(opts.QuietZone),
		termqr.WithRecoveryLevel(ParseRecoveryLevel(opts.Level)),
	}

	out := cmd.OutOrStdout()
	if opts.Both {
		if err := termqr.FprintSideBySide(out, content, termOpts...); err != nil {
			return fmt.Errorf("generating qr code: %w", err)
		}
	} else {
		if err := termqr.Fprint(out, content, termOpts...); err != nil {
			return fmt.Errorf("generating qr code: %w", err)
		}
	}

	return nil
}
