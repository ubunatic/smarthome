package termqr

import (
	"fmt"
	"io"
	"os"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

// DefaultQuietZone is the default number of quiet zone module padding on all sides.
const DefaultQuietZone = 2

// quadrantRunes maps the 4-bit module mask (TL:8, TR:4, BL:2, BR:1) to Unicode quadrant characters.
// Bit 3 (0b1000): Top-Left
// Bit 2 (0b0100): Top-Right
// Bit 1 (0b0010): Bottom-Left
// Bit 0 (0b0001): Bottom-Right
var quadrantRunes = [16]rune{
	' ', // 0  (0000) Space / Empty
	'▗', // 1  (0001) Lower Right
	'▖', // 2  (0010) Lower Left
	'▄', // 3  (0011) Lower Half
	'▝', // 4  (0100) Upper Right
	'▐', // 5  (0101) Right Half
	'▞', // 6  (0110) Upper Right & Lower Left
	'▟', // 7  (0111) Upper Right & Lower Left & Lower Right
	'▘', // 8  (1000) Upper Left
	'▚', // 9  (1001) Upper Left & Lower Right
	'▌', // 10 (1010) Left Half
	'▙', // 11 (1011) Upper Left & Lower Left & Lower Right
	'▀', // 12 (1100) Upper Half
	'▜', // 13 (1101) Upper Left & Upper Right & Lower Right
	'▛', // 14 (1110) Upper Left & Upper Right & Lower Left
	'█', // 15 (1111) Full Block
}

// Options configures the terminal QR renderer.
type Options struct {
	// Invert inverts foreground and background modules.
	// When true, light modules and quiet zone are rendered as foreground blocks,
	// and dark modules as spaces. This is ideal for dark terminal backgrounds.
	Invert bool

	// QuietZone specifies the number of border modules (quiet zone) around the QR code.
	// Default is 2.
	QuietZone int

	// RecoveryLevel specifies the QR error correction level (Low, Medium, High, Highest).
	// Default is Medium (qrcode.Medium).
	RecoveryLevel qrcode.RecoveryLevel
}

// Option is a functional option for configuring Options.
type Option func(*Options)

// WithInvert sets whether output is inverted (for dark vs light terminal backgrounds).
func WithInvert(invert bool) Option {
	return func(o *Options) {
		o.Invert = invert
	}
}

// WithQuietZone sets the border quiet zone in module units (e.g. 2).
func WithQuietZone(quietZone int) Option {
	return func(o *Options) {
		if quietZone < 0 {
			quietZone = 0
		}
		o.QuietZone = quietZone
	}
}

// WithRecoveryLevel sets the QR code error correction recovery level.
func WithRecoveryLevel(level qrcode.RecoveryLevel) Option {
	return func(o *Options) {
		o.RecoveryLevel = level
	}
}

// defaultOptions returns the default Options.
func defaultOptions() Options {
	return Options{
		Invert:        false,
		QuietZone:     DefaultQuietZone,
		RecoveryLevel: qrcode.Medium,
	}
}

// Bitmask computes the 4-bit mask for 2x2 modules:
// TL (bit 3, weight 8), TR (bit 2, weight 4), BL (bit 1, weight 2), BR (bit 0, weight 1).
func Bitmask(tl, tr, bl, br bool) int {
	var mask int
	if tl {
		mask |= 8
	}
	if tr {
		mask |= 4
	}
	if bl {
		mask |= 2
	}
	if br {
		mask |= 1
	}
	return mask
}

// RuneForMask returns the Unicode quadrant block rune for a 4-bit mask (0..15).
func RuneForMask(mask int) rune {
	if mask < 0 || mask >= len(quadrantRunes) {
		return ' '
	}
	return quadrantRunes[mask]
}

// QuadrantChar returns the quadrant rune for a 2x2 module cell.
func QuadrantChar(tl, tr, bl, br bool) rune {
	return quadrantRunes[Bitmask(tl, tr, bl, br)]
}

// Render renders a 2D boolean matrix (where true = dark module, false = light module)
// into a compact string using 2x2 Unicode quadrant blocks.
func Render(matrix [][]bool, opts ...Option) string {
	cfg := defaultOptions()
	for _, opt := range opts {
		opt(&cfg)
	}

	h := len(matrix)
	if h == 0 {
		return ""
	}
	w := len(matrix[0])
	if w == 0 {
		return ""
	}

	qz := cfg.QuietZone
	totalH := h + 2*qz
	totalW := w + 2*qz

	getModule := func(x, y int) bool {
		var dark bool
		mx := x - qz
		my := y - qz
		if mx >= 0 && mx < w && my >= 0 && my < h {
			dark = matrix[my][mx]
		} else {
			dark = false // quiet zone is light
		}
		if cfg.Invert {
			return !dark
		}
		return dark
	}

	var sb strings.Builder
	for y := 0; y < totalH; y += 2 {
		for x := 0; x < totalW; x += 2 {
			tl := getModule(x, y)
			tr := getModule(x+1, y)
			bl := getModule(x, y+1)
			br := getModule(x+1, y+1)
			sb.WriteRune(QuadrantChar(tl, tr, bl, br))
		}
		sb.WriteRune('\n')
	}

	return sb.String()
}

// Encode generates a QR code from the given content string and renders it using Unicode quadrant blocks.
func Encode(content string, opts ...Option) (string, error) {
	cfg := defaultOptions()
	for _, opt := range opts {
		opt(&cfg)
	}

	qr, err := qrcode.New(content, cfg.RecoveryLevel)
	if err != nil {
		return "", fmt.Errorf("generating qr code: %w", err)
	}

	return Render(qr.Bitmap(), opts...), nil
}

// Fprint generates and writes the QR code for content to the given writer.
func Fprint(w io.Writer, content string, opts ...Option) error {
	rendered, err := Encode(content, opts...)
	if err != nil {
		return err
	}
	_, err = io.WriteString(w, rendered)
	return err
}

// Print generates and prints the QR code for content to os.Stdout.
func Print(content string, opts ...Option) error {
	return Fprint(os.Stdout, content, opts...)
}
