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

// Format specifies the terminal rendering character block mode.
type Format int

const (
	// FormatHalfBlocks uses 1x2 half-block characters (▀, ▄, █, ' ').
	// Monospace terminal characters are typically ~1:2 (width:height), so 1 column x 2 rows
	// yields a near-perfect 1:1 aspect ratio square per QR module.
	FormatHalfBlocks Format = iota
	// FormatQuadrants uses 2x2 Unicode quadrant characters (▀, ▄, █, ▌, ▐, ▖, ▗, ▘, ▝, ▚, ▞, ▙, ▛, ▜, ▟, ' ').
	FormatQuadrants
	// FormatSextants uses 2x3 Unicode legacy computing sextant characters (U+1FB00..U+1FB3B).
	// 2 columns x 3 rows per character cell provides ultra-compact 6x density.
	FormatSextants
	// FormatBlocks uses 1x1 module per cell with 2 full blocks or spaces (██ or "  ") for true square 1:1 modules.
	FormatBlocks
)

// String returns the canonical name of the format ("half", "quad", "sextant", "full").
func (f Format) String() string {
	switch f {
	case FormatHalfBlocks:
		return "half"
	case FormatQuadrants:
		return "quad"
	case FormatSextants:
		return "sextant"
	case FormatBlocks:
		return "full"
	default:
		return "unknown"
	}
}

// ParseFormat parses a format string ("half", "sextant", "quad", "full") into a Format.
func ParseFormat(s string) (Format, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "half", "halfblock", "halfblocks", "1x2", "":
		return FormatHalfBlocks, nil
	case "sextant", "sextants", "2x3":
		return FormatSextants, nil
	case "quad", "quadrant", "quadrants", "2x2":
		return FormatQuadrants, nil
	case "full", "block", "blocks", "1x1":
		return FormatBlocks, nil
	default:
		return FormatHalfBlocks, fmt.Errorf("unknown QR format %q (valid: half, sextant, quad, full)", s)
	}
}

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

// sextantRunes maps 6-bit mask to Unicode 13.0 Symbols for Legacy Computing sextant block characters.
// Positions: 1=TL (bit 0, w=1), 2=TR (bit 1, w=2), 3=ML (bit 2, w=4), 4=MR (bit 3, w=8), 5=BL (bit 4, w=16), 6=BR (bit 5, w=32).
// Unicode 13.0 defines 59 sextants (U+1FB00..U+1FB3B), with 135 (U+258C ▌), 246 (U+2590 ▐), empty (U+0020 ' '),
// and full (U+2588 █) completing the 64 combinations.
var sextantRunes = [64]rune{
	0x0020, // 0  ()          Space
	0x1FB00, // 1  (1)         Block Sextant-1
	0x1FB01, // 2  (2)         Block Sextant-2
	0x1FB02, // 3  (12)        Block Sextant-12
	0x1FB03, // 4  (3)         Block Sextant-3
	0x1FB04, // 5  (13)        Block Sextant-13
	0x1FB05, // 6  (23)        Block Sextant-23
	0x1FB06, // 7  (123)       Block Sextant-123
	0x1FB07, // 8  (4)         Block Sextant-4
	0x1FB08, // 9  (14)        Block Sextant-14
	0x1FB09, // 10 (24)        Block Sextant-24
	0x1FB0A, // 11 (124)       Block Sextant-124
	0x1FB0B, // 12 (34)        Block Sextant-34
	0x1FB0C, // 13 (134)       Block Sextant-134
	0x1FB0D, // 14 (234)       Block Sextant-234
	0x1FB0E, // 15 (1234)      Block Sextant-1234
	0x1FB0F, // 16 (5)         Block Sextant-5
	0x1FB10, // 17 (15)        Block Sextant-15
	0x1FB11, // 18 (25)        Block Sextant-25
	0x1FB12, // 19 (125)       Block Sextant-125
	0x1FB13, // 20 (35)        Block Sextant-35
	0x258C,  // 21 (135)       Left Half Block (▌)
	0x1FB14, // 22 (235)       Block Sextant-235
	0x1FB15, // 23 (1235)      Block Sextant-1235
	0x1FB16, // 24 (45)        Block Sextant-45
	0x1FB17, // 25 (145)       Block Sextant-145
	0x1FB18, // 26 (245)       Block Sextant-245
	0x1FB19, // 27 (1245)      Block Sextant-1245
	0x1FB1A, // 28 (345)       Block Sextant-345
	0x1FB1B, // 29 (1345)      Block Sextant-1345
	0x1FB1C, // 30 (2345)      Block Sextant-2345
	0x1FB1D, // 31 (12345)     Block Sextant-12345
	0x1FB1E, // 32 (6)         Block Sextant-6
	0x1FB1F, // 33 (16)        Block Sextant-16
	0x1FB20, // 34 (26)        Block Sextant-26
	0x1FB21, // 35 (126)       Block Sextant-126
	0x1FB22, // 36 (36)        Block Sextant-36
	0x1FB23, // 37 (136)       Block Sextant-136
	0x1FB24, // 38 (236)       Block Sextant-236
	0x1FB25, // 39 (1236)      Block Sextant-1236
	0x1FB26, // 40 (46)        Block Sextant-46
	0x1FB27, // 41 (146)       Block Sextant-146
	0x2590,  // 42 (246)       Right Half Block (▐)
	0x1FB28, // 43 (1246)      Block Sextant-1246
	0x1FB29, // 44 (346)       Block Sextant-346
	0x1FB2A, // 45 (1346)      Block Sextant-1346
	0x1FB2B, // 46 (2346)      Block Sextant-2346
	0x1FB2C, // 47 (12346)     Block Sextant-12346
	0x1FB2D, // 48 (56)        Block Sextant-56
	0x1FB2E, // 49 (156)       Block Sextant-156
	0x1FB2F, // 50 (256)       Block Sextant-256
	0x1FB30, // 51 (1256)      Block Sextant-1256
	0x1FB31, // 52 (356)       Block Sextant-356
	0x1FB32, // 53 (1356)      Block Sextant-1356
	0x1FB33, // 54 (2356)      Block Sextant-2356
	0x1FB34, // 55 (12356)     Block Sextant-12356
	0x1FB35, // 56 (456)       Block Sextant-456
	0x1FB36, // 57 (1456)      Block Sextant-1456
	0x1FB37, // 58 (2456)      Block Sextant-2456
	0x1FB38, // 59 (12456)     Block Sextant-12456
	0x1FB39, // 60 (3456)      Block Sextant-3456
	0x1FB3A, // 61 (13456)     Block Sextant-13456
	0x1FB3B, // 62 (23456)     Block Sextant-23456
	0x2588,  // 63 (123456)    Full Block (█)
}

// HalfBlockChar returns the half-block rune for a 1x2 vertical module pair.
// In standard polarity (top/bottom true = dark):
// - top=true,  bottom=true  => '█' (Full Block)
// - top=true,  bottom=false => '▀' (Upper Half Block)
// - top=false, bottom=true  => '▄' (Lower Half Block)
// - top=false, bottom=false => ' ' (Space)
func HalfBlockChar(top, bottom bool) rune {
	if top && bottom {
		return '█'
	}
	if top {
		return '▀'
	}
	if bottom {
		return '▄'
	}
	return ' '
}

// SextantBitmask computes the 6-bit mask for 2x3 modules:
// p00 (bit 0), p10 (bit 1), p01 (bit 2), p11 (bit 3), p02 (bit 4), p12 (bit 5).
func SextantBitmask(p00, p10, p01, p11, p02, p12 bool) int {
	var mask int
	if p00 {
		mask |= 1
	}
	if p10 {
		mask |= 2
	}
	if p01 {
		mask |= 4
	}
	if p11 {
		mask |= 8
	}
	if p02 {
		mask |= 16
	}
	if p12 {
		mask |= 32
	}
	return mask
}

// RuneForSextantMask returns the Unicode sextant block rune for a 6-bit mask (0..63).
func RuneForSextantMask(mask int) rune {
	if mask < 0 || mask >= len(sextantRunes) {
		return ' '
	}
	return sextantRunes[mask]
}

// SextantChar returns the sextant rune for a 2x3 module block.
func SextantChar(p00, p10, p01, p11, p02, p12 bool) rune {
	return sextantRunes[SextantBitmask(p00, p10, p01, p11, p02, p12)]
}

// Options configures the terminal QR renderer.
type Options struct {
	// Format specifies whether to use 1x2 half-blocks, 2x2 quadrants, 2x3 sextants, or 1x1 full blocks.
	// Default is FormatHalfBlocks.
	Format Format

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

// WithFormat sets the block character rendering mode (FormatHalfBlocks, FormatQuadrants, FormatSextants, FormatBlocks).
func WithFormat(format Format) Option {
	return func(o *Options) {
		o.Format = format
	}
}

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
		Format:        FormatHalfBlocks,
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

// RenderLines renders a 2D boolean matrix into a slice of lines (without trailing newlines).
func RenderLines(matrix [][]bool, opts ...Option) []string {
	cfg := defaultOptions()
	for _, opt := range opts {
		opt(&cfg)
	}

	h := len(matrix)
	if h == 0 {
		return nil
	}
	w := len(matrix[0])
	if w == 0 {
		return nil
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

	var lines []string

	switch cfg.Format {
	case FormatSextants:
		for y := 0; y < totalH; y += 3 {
			var sb strings.Builder
			for x := 0; x < totalW; x += 2 {
				p00 := getModule(x, y)
				p10 := getModule(x+1, y)
				p01 := getModule(x, y+1)
				p11 := getModule(x+1, y+1)
				p02 := getModule(x, y+2)
				p12 := getModule(x+1, y+2)
				sb.WriteRune(SextantChar(p00, p10, p01, p11, p02, p12))
			}
			lines = append(lines, sb.String())
		}
	case FormatBlocks:
		for y := 0; y < totalH; y++ {
			var sb strings.Builder
			for x := 0; x < totalW; x++ {
				if getModule(x, y) {
					sb.WriteString("██")
				} else {
					sb.WriteString("  ")
				}
			}
			lines = append(lines, sb.String())
		}
	case FormatQuadrants:
		for y := 0; y < totalH; y += 2 {
			var sb strings.Builder
			for x := 0; x < totalW; x += 2 {
				tl := getModule(x, y)
				tr := getModule(x+1, y)
				bl := getModule(x, y+1)
				br := getModule(x+1, y+1)
				sb.WriteRune(QuadrantChar(tl, tr, bl, br))
			}
			lines = append(lines, sb.String())
		}
	case FormatHalfBlocks:
		fallthrough
	default:
		for y := 0; y < totalH; y += 2 {
			var sb strings.Builder
			for x := 0; x < totalW; x++ {
				top := getModule(x, y)
				bottom := getModule(x, y+1)
				sb.WriteRune(HalfBlockChar(top, bottom))
			}
			lines = append(lines, sb.String())
		}
	}

	return lines
}

// Render renders a 2D boolean matrix (where true = dark module, false = light module)
// into a string using half-blocks (default) or quadrant blocks.
func Render(matrix [][]bool, opts ...Option) string {
	lines := RenderLines(matrix, opts...)
	if len(lines) == 0 {
		return ""
	}
	var sb strings.Builder
	for _, line := range lines {
		sb.WriteString(line)
		sb.WriteRune('\n')
	}
	return sb.String()
}

// RenderSideBySide renders standard (b/w) and inverted (w/b) variants side-by-side
// with column headers and separation.
func RenderSideBySide(matrix [][]bool, opts ...Option) string {
	linesNormal := RenderLines(matrix, append(opts, WithInvert(false))...)
	linesInverted := RenderLines(matrix, append(opts, WithInvert(true))...)

	if len(linesNormal) == 0 {
		return ""
	}

	// Width in runes of the rendered block
	qrWidth := len([]rune(linesNormal[0]))
	gap := "    " // 4 spaces separation

	labelNormal := "Standard (light bg)"
	labelInverted := "Inverted (dark bg)"

	padLabel := func(label string, width int) string {
		runes := []rune(label)
		if len(runes) >= width {
			return string(runes)
		}
		return label + strings.Repeat(" ", width-len(runes))
	}

	header1 := padLabel(labelNormal, qrWidth) + gap + padLabel(labelInverted, qrWidth)

	var sb strings.Builder
	sb.WriteString(header1)
	sb.WriteRune('\n')

	for i := 0; i < len(linesNormal); i++ {
		sb.WriteString(linesNormal[i])
		sb.WriteString(gap)
		sb.WriteString(linesInverted[i])
		sb.WriteRune('\n')
	}

	return sb.String()
}

// Encode generates a QR code from the given content string and renders it.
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

// EncodeSideBySide generates a QR code and renders both standard and inverted variants side-by-side.
func EncodeSideBySide(content string, opts ...Option) (string, error) {
	cfg := defaultOptions()
	for _, opt := range opts {
		opt(&cfg)
	}

	qr, err := qrcode.New(content, cfg.RecoveryLevel)
	if err != nil {
		return "", fmt.Errorf("generating qr code: %w", err)
	}

	return RenderSideBySide(qr.Bitmap(), opts...), nil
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

// FprintSideBySide generates and writes side-by-side QR codes for content to the given writer.
func FprintSideBySide(w io.Writer, content string, opts ...Option) error {
	rendered, err := EncodeSideBySide(content, opts...)
	if err != nil {
		return err
	}
	_, err = io.WriteString(w, rendered)
	return err
}

// Dimensions returns the width (in character columns/runes) and height (in lines)
// of the rendered QR code matrix for the given options.
func Dimensions(matrix [][]bool, opts ...Option) (cols, rows int) {
	lines := RenderLines(matrix, opts...)
	if len(lines) == 0 {
		return 0, 0
	}
	maxCols := 0
	for _, l := range lines {
		w := len([]rune(l))
		if w > maxCols {
			maxCols = w
		}
	}
	return maxCols, len(lines)
}

// DimensionsSideBySide returns the width (in columns) and height (in lines)
// of the side-by-side rendered QR output including header and column gap.
func DimensionsSideBySide(matrix [][]bool, opts ...Option) (cols, rows int) {
	out := RenderSideBySide(matrix, opts...)
	if out == "" {
		return 0, 0
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	maxCols := 0
	for _, l := range lines {
		w := len([]rune(l))
		if w > maxCols {
			maxCols = w
		}
	}
	return maxCols, len(lines)
}

// FitsTerminal returns true if the rendered QR matrix fits within the specified
// terminal width (columns) and height (rows) without line-wrapping or clipping.
func FitsTerminal(termCols, termRows int, matrix [][]bool, opts ...Option) bool {
	cols, rows := Dimensions(matrix, opts...)
	if cols == 0 || rows == 0 {
		return true
	}
	return (termCols <= 0 || cols <= termCols) && (termRows <= 0 || rows <= termRows)
}

// FitsTerminalSideBySide returns true if the side-by-side rendered QR matrix fits within
// the specified terminal width and height without line-wrapping.
func FitsTerminalSideBySide(termCols, termRows int, matrix [][]bool, opts ...Option) bool {
	cols, rows := DimensionsSideBySide(matrix, opts...)
	if cols == 0 || rows == 0 {
		return true
	}
	return (termCols <= 0 || cols <= termCols) && (termRows <= 0 || rows <= termRows)
}

// PrintSideBySide generates and prints side-by-side QR codes for content to os.Stdout.
func PrintSideBySide(content string, opts ...Option) error {
	return FprintSideBySide(os.Stdout, content, opts...)
}
