package termqr

import (
	"bytes"
	"strings"
	"testing"

	qrcode "github.com/skip2/go-qrcode"
)

func TestHalfBlockChar(t *testing.T) {
	tests := []struct {
		name     string
		top      bool
		bottom   bool
		wantRune rune
	}{
		{"both light", false, false, ' '},
		{"top dark, bottom light", true, false, '▀'},
		{"top light, bottom dark", false, true, '▄'},
		{"both dark", true, true, '█'},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := HalfBlockChar(tc.top, tc.bottom)
			if got != tc.wantRune {
				t.Errorf("HalfBlockChar(%v, %v) = %c (%U), want %c (%U)", tc.top, tc.bottom, got, got, tc.wantRune, tc.wantRune)
			}
		})
	}
}

func TestBitmaskAndQuadrantChar(t *testing.T) {
	tests := []struct {
		name     string
		tl       bool
		tr       bool
		bl       bool
		br       bool
		wantMask int
		wantRune rune
	}{
		{"0000 space", false, false, false, false, 0, ' '},
		{"0001 lower right", false, false, false, true, 1, '▗'},
		{"0010 lower left", false, false, true, false, 2, '▖'},
		{"0011 lower half", false, false, true, true, 3, '▄'},
		{"0100 upper right", false, true, false, false, 4, '▝'},
		{"0101 right half", false, true, false, true, 5, '▐'},
		{"0110 ur and ll", false, true, true, false, 6, '▞'},
		{"0111 ur, ll, lr", false, true, true, true, 7, '▟'},
		{"1000 upper left", true, false, false, false, 8, '▘'},
		{"1001 ul and lr", true, false, false, true, 9, '▚'},
		{"1010 left half", true, false, true, false, 10, '▌'},
		{"1011 ul, ll, lr", true, false, true, true, 11, '▙'},
		{"1100 upper half", true, true, false, false, 12, '▀'},
		{"1101 ul, ur, lr", true, true, false, true, 13, '▜'},
		{"1110 ul, ur, ll", true, true, true, false, 14, '▛'},
		{"1111 full block", true, true, true, true, 15, '█'},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotMask := Bitmask(tc.tl, tc.tr, tc.bl, tc.br)
			if gotMask != tc.wantMask {
				t.Errorf("Bitmask(%v, %v, %v, %v) = %d, want %d", tc.tl, tc.tr, tc.bl, tc.br, gotMask, tc.wantMask)
			}

			gotRuneFromMask := RuneForMask(gotMask)
			if gotRuneFromMask != tc.wantRune {
				t.Errorf("RuneForMask(%d) = %c (%U), want %c (%U)", gotMask, gotRuneFromMask, gotRuneFromMask, tc.wantRune, tc.wantRune)
			}

			gotChar := QuadrantChar(tc.tl, tc.tr, tc.bl, tc.br)
			if gotChar != tc.wantRune {
				t.Errorf("QuadrantChar(%v, %v, %v, %v) = %c (%U), want %c (%U)", tc.tl, tc.tr, tc.bl, tc.br, gotChar, gotChar, tc.wantRune, tc.wantRune)
			}
		})
	}
}

func TestRuneForMaskBounds(t *testing.T) {
	if got := RuneForMask(-1); got != ' ' {
		t.Errorf("RuneForMask(-1) = %q, want ' '", got)
	}
	if got := RuneForMask(16); got != ' ' {
		t.Errorf("RuneForMask(16) = %q, want ' '", got)
	}
}

func TestSextantBitmaskAndRunes(t *testing.T) {
	if got := RuneForSextantMask(-1); got != ' ' {
		t.Errorf("RuneForSextantMask(-1) = %q, want ' '", got)
	}
	if got := RuneForSextantMask(64); got != ' ' {
		t.Errorf("RuneForSextantMask(64) = %q, want ' '", got)
	}
	if got := RuneForSextantMask(0); got != ' ' {
		t.Errorf("RuneForSextantMask(0) = %q, want ' '", got)
	}
	if got := RuneForSextantMask(63); got != '█' {
		t.Errorf("RuneForSextantMask(63) = %q, want '█'", got)
	}

	// Verify all 64 sextant mappings match valid Unicode characters without out-of-range diagonals
	for m := 0; m < 64; m++ {
		got := RuneForSextantMask(m)
		if got == ' ' && m != 0 {
			t.Errorf("RuneForSextantMask(%d) unexpectedly returned space", m)
		}
		if got > 0x1FB3B && got != 0x2588 && got != 0x258C && got != 0x2590 {
			t.Errorf("RuneForSextantMask(%d) = %U exceeds valid sextant range (diagonal artifact!)", m, got)
		}
	}

	// Test bitmask calculation:
	// p00 (bit 0=1), p10 (bit 1=2), p01 (bit 2=4), p11 (bit 3=8), p02 (bit 4=16), p12 (bit 5=32)
	mask := SextantBitmask(true, false, true, false, true, false) // left column set (135): 1 | 4 | 16 = 21
	if mask != 21 {
		t.Errorf("SextantBitmask left column = %d, want 21", mask)
	}
	if char := SextantChar(true, false, true, false, true, false); char != 0x258C {
		t.Errorf("SextantChar left col (135) = %U, want 0x258C (▌)", char)
	}
}

func TestRenderSextants(t *testing.T) {
	// A 2x3 matrix:
	// row 0: true, false
	// row 1: false, true
	// row 2: true, true
	matrix := [][]bool{
		{true, false},
		{false, true},
		{true, true},
	}
	// With QuietZone = 0, FormatSextants should produce 1 character with mask:
	// p00(T=1) + p10(F=0) + p01(F=0) + p11(T=8) + p02(T=16) + p12(T=32) = 57 (positions 1456)
	// Unicode 13.0 chart: 1FB36 = Block Sextant-1456
	got := Render(matrix, WithQuietZone(0), WithFormat(FormatSextants))
	want := string(rune(0x1FB36)) + "\n"
	if got != want {
		t.Errorf("Render sextants 2x3 = %q (%U), want %q (%U)", got, []rune(got)[0], want, []rune(want)[0])
	}
}

func TestRenderBlocks(t *testing.T) {
	matrix := [][]bool{
		{true, false},
		{false, true},
	}
	got := Render(matrix, WithQuietZone(0), WithFormat(FormatBlocks))
	want := "██  \n  ██\n"
	if got != want {
		t.Errorf("Render blocks 2x2 = %q, want %q", got, want)
	}
}

func TestRenderEmpty(t *testing.T) {
	if got := Render(nil); got != "" {
		t.Errorf("Render(nil) = %q, want empty string", got)
	}
	if got := Render([][]bool{}); got != "" {
		t.Errorf("Render([][]) = %q, want empty string", got)
	}
	if got := Render([][]bool{{}}); got != "" {
		t.Errorf("Render([[]]) = %q, want empty string", got)
	}
	if got := RenderSideBySide(nil); got != "" {
		t.Errorf("RenderSideBySide(nil) = %q, want empty string", got)
	}
}

func TestRender1x2HalfBlocks(t *testing.T) {
	// A 2x2 matrix:
	// row 0: true, false
	// row 1: false, true
	matrix := [][]bool{
		{true, false},
		{false, true},
	}
	// With QuietZone = 0, default 1x2 half-blocks:
	// x=0: top=true, bottom=false => '▀'
	// x=1: top=false, bottom=true => '▄'
	// Result: "▀▄\n"
	got := Render(matrix, WithQuietZone(0))
	want := "▀▄\n"
	if got != want {
		t.Errorf("Render half-blocks 2x2 = %q, want %q", got, want)
	}
}

func TestRender2x2Quadrants(t *testing.T) {
	// A 2x2 matrix with TL, TR, BL, BR set
	matrix := [][]bool{
		{true, false},
		{false, true},
	}
	// With QuietZone = 0 and FormatQuadrants, should render 1 character: '▚' (mask 9 = 1001) + '\n'
	got := Render(matrix, WithQuietZone(0), WithFormat(FormatQuadrants))
	want := "▚\n"
	if got != want {
		t.Errorf("Render 2x2 quadrants with QZ 0 = %q, want %q", got, want)
	}
}

func TestRenderHalfBlocksOddDimensions(t *testing.T) {
	// 3x3 matrix with center dark
	// row 0: F, F, F
	// row 1: F, T, F
	// row 2: F, F, F
	matrix := [][]bool{
		{false, false, false},
		{false, true, false},
		{false, false, false},
	}
	// With QZ = 0: totalW = 3, totalH = 3 -> y steps by 2:
	// y=0:
	//   x=0: top(0,0)=F, bot(0,1)=F => ' '
	//   x=1: top(1,0)=F, bot(1,1)=T => '▄'
	//   x=2: top(2,0)=F, bot(2,1)=F => ' '
	// y=2:
	//   x=0: top(0,2)=F, bot(0,3)=F => ' '
	//   x=1: top(1,2)=F, bot(1,3)=F => ' '
	//   x=2: top(2,2)=F, bot(2,3)=F => ' '
	// Line 1: " ▄ \n"
	// Line 2: "   \n"
	got := Render(matrix, WithQuietZone(0))
	want := " ▄ \n   \n"
	if got != want {
		t.Errorf("Render half-blocks 3x3 with QZ 0 = %q, want %q", got, want)
	}
}

func TestRenderInvert(t *testing.T) {
	matrix := [][]bool{
		{true, false},
		{false, true},
	}
	// Standard: x=0 => top=T, bot=F ('▀'); x=1 => top=F, bot=T ('▄')
	// Inverted: x=0 => top=F, bot=T ('▄'); x=1 => top=T, bot=F ('▀')
	got := Render(matrix, WithQuietZone(0), WithInvert(true))
	want := "▄▀\n"
	if got != want {
		t.Errorf("Render 2x2 inverted = %q, want %q", got, want)
	}
}

func TestRenderQuietZone(t *testing.T) {
	matrix := [][]bool{
		{true},
	}
	// Matrix is 1x1 (true).
	// With QZ = 1: totalW = 3, totalH = 3.
	// Module at (1, 1) is true.
	// y=0: (0..2, 0) is F, (0,1)=F, (1,1)=T, (2,1)=F -> " ▄ "
	// y=2: (0..2, 2) is F, (0..2, 3) is F -> "   "
	got := Render(matrix, WithQuietZone(1))
	want := " ▄ \n   \n"
	if got != want {
		t.Errorf("Render 1x1 with QZ 1 = %q, want %q", got, want)
	}
}

func TestRenderSideBySide(t *testing.T) {
	matrix := [][]bool{
		{true, false},
		{false, true},
	}
	// QZ=0 => width = 2 chars
	// Normal: "▀▄"
	// Inverted: "▄▀"
	// Header: "Standard (light bg)    Inverted (dark bg)\n"
	// Row:    "▀▄                     ▄▀\n"
	got := RenderSideBySide(matrix, WithQuietZone(0))
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("RenderSideBySide returned %d lines, want 2", len(lines))
	}
	if !strings.Contains(lines[0], "Standard") || !strings.Contains(lines[0], "Inverted") {
		t.Errorf("Header line %q does not contain expected labels", lines[0])
	}
	if !strings.Contains(lines[1], "▀▄") || !strings.Contains(lines[1], "▄▀") {
		t.Errorf("QR row line %q does not contain expected patterns", lines[1])
	}
}

func TestEncodeAndPrint(t *testing.T) {
	content := "https://codeberg.org/ubunatic/smarthome"
	out, err := Encode(content, WithQuietZone(2), WithRecoveryLevel(qrcode.Medium))
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) == 0 {
		t.Fatal("Encode output has no lines")
	}

	// Verify line count is compact (standard QR version 1-3 is 21-29 modules, with QZ=2: ~25-33 modules => ~13-17 terminal lines)
	if len(lines) > 30 {
		t.Errorf("Encoded QR code line count %d is unexpectedly high", len(lines))
	}

	// Verify Fprint
	var buf bytes.Buffer
	if err := Fprint(&buf, content, WithQuietZone(2)); err != nil {
		t.Fatalf("Fprint failed: %v", err)
	}
	if buf.String() != out {
		t.Errorf("Fprint output does not match Encode output")
	}

	// Verify Side-By-Side Encode and Print
	sbsOut, err := EncodeSideBySide(content, WithQuietZone(2))
	if err != nil {
		t.Fatalf("EncodeSideBySide failed: %v", err)
	}
	var sbsBuf bytes.Buffer
	if err := FprintSideBySide(&sbsBuf, content, WithQuietZone(2)); err != nil {
		t.Fatalf("FprintSideBySide failed: %v", err)
	}
	if sbsBuf.String() != sbsOut {
		t.Errorf("FprintSideBySide output does not match EncodeSideBySide output")
	}
}

func TestDimensionsAndTerminalFit(t *testing.T) {
	// Generate a standard test QR matrix (25x25)
	qr, err := qrcode.New("https://ubunatic.org/smarthome", qrcode.Medium)
	if err != nil {
		t.Fatalf("Failed to generate QR: %v", err)
	}
	matrix := qr.Bitmap()
	rawW := len(matrix[0])
	rawH := len(matrix)

	t.Run("HalfBlocks dimensions formula", func(t *testing.T) {
		qz := 2
		cols, rows := Dimensions(matrix, WithFormat(FormatHalfBlocks), WithQuietZone(qz))
		wantCols := rawW + 2*qz
		wantRows := (rawH + 2*qz + 1) / 2
		if cols != wantCols || rows != wantRows {
			t.Errorf("Dimensions(HalfBlocks) = (%d, %d), want (%d, %d)", cols, rows, wantCols, wantRows)
		}
	})

	t.Run("Quadrants dimensions formula", func(t *testing.T) {
		qz := 2
		cols, rows := Dimensions(matrix, WithFormat(FormatQuadrants), WithQuietZone(qz))
		wantCols := (rawW + 2*qz + 1) / 2
		wantRows := (rawH + 2*qz + 1) / 2
		if cols != wantCols || rows != wantRows {
			t.Errorf("Dimensions(Quadrants) = (%d, %d), want (%d, %d)", cols, rows, wantCols, wantRows)
		}
	})

	t.Run("Sextants dimensions formula", func(t *testing.T) {
		qz := 2
		cols, rows := Dimensions(matrix, WithFormat(FormatSextants), WithQuietZone(qz))
		wantCols := (rawW + 2*qz + 1) / 2
		wantRows := (rawH + 2*qz + 2) / 3
		if cols != wantCols || rows != wantRows {
			t.Errorf("Dimensions(Sextants) = (%d, %d), want (%d, %d)", cols, rows, wantCols, wantRows)
		}
	})

	t.Run("Blocks dimensions formula", func(t *testing.T) {
		qz := 2
		cols, rows := Dimensions(matrix, WithFormat(FormatBlocks), WithQuietZone(qz))
		wantCols := (rawW + 2*qz) * 2
		wantRows := rawH + 2*qz
		if cols != wantCols || rows != wantRows {
			t.Errorf("Dimensions(Blocks) = (%d, %d), want (%d, %d)", cols, rows, wantCols, wantRows)
		}
	})

	t.Run("FitsTerminal across different reported terminal sizes", func(t *testing.T) {
		terminalSizes := []struct {
			name        string
			termCols    int
			termRows    int
			wantSingle  bool
			wantSideBySide bool
		}{
			{"Tiny phone/watch (30x10)", 30, 10, false, false},
			{"Compact terminal short (50x20)", 50, 20, false, false}, // 21 rows > 20
			{"Compact terminal standard (60x25)", 60, 25, true, false},
			{"Standard classic VT100 (80x24)", 80, 24, true, false},
			{"Standard modern terminal (100x30)", 100, 30, true, true},
			{"Wide terminal (120x40)", 120, 40, true, true},
			{"Full HD terminal (200x60)", 200, 60, true, true},
		}

		for _, ts := range terminalSizes {
			t.Run(ts.name, func(t *testing.T) {
				fitsSingle := FitsTerminal(ts.termCols, ts.termRows, matrix, WithQuietZone(2))
				if fitsSingle != ts.wantSingle {
					cols, rows := Dimensions(matrix, WithQuietZone(2))
					t.Errorf("FitsTerminal(%d, %d) [QR size %dx%d] = %v, want %v",
						ts.termCols, ts.termRows, cols, rows, fitsSingle, ts.wantSingle)
				}

				fitsSideBySide := FitsTerminalSideBySide(ts.termCols, ts.termRows, matrix, WithQuietZone(2))
				if fitsSideBySide != ts.wantSideBySide {
					cols, rows := DimensionsSideBySide(matrix, WithQuietZone(2))
					t.Errorf("FitsTerminalSideBySide(%d, %d) [SBS size %dx%d] = %v, want %v",
						ts.termCols, ts.termRows, cols, rows, fitsSideBySide, ts.wantSideBySide)
				}
			})
		}
	})
}

func TestQRSizeAcrossDifferentPayloads(t *testing.T) {
	// Verify that different typical payloads (short URLs up to large encrypted JSON envelopes)
	// strictly respect line length bounds and do not exceed standard terminal width/height.
	payloads := []struct {
		name       string
		content    string
		maxCols    int
		maxRows    int
	}{
		{
			name:    "Short TV IP URL",
			content: "http://192.0.2.120:3000",
			maxCols: 45, // with QZ=2
			maxRows: 22,
		},
		{
			name:    "TV Config JSON",
			content: `{"type":"smarthome_tv_config","version":1,"host":"192.0.2.120","mac":"02:00:00:00:00:02"}`,
			maxCols: 55,
			maxRows: 28,
		},
		{
			name:    "FRITZ!Box Encrypted Share Envelope",
			content: `{"type":"com.ubunatic.smarthome.fritz-credentials","version":1,"day":"2026-09-04","salt":"abc123salt==","iv":"123456iv==","ciphertext":"encryptedPayload1234567890abcdef=="}`,
			maxCols: 75,
			maxRows: 38,
		},
	}

	for _, tc := range payloads {
		t.Run(tc.name, func(t *testing.T) {
			qr, err := qrcode.New(tc.content, qrcode.Medium)
			if err != nil {
				t.Fatalf("qrcode.New failed for %s: %v", tc.name, err)
			}
			matrix := qr.Bitmap()

			cols, rows := Dimensions(matrix, WithQuietZone(2))
			if cols > tc.maxCols {
				t.Errorf("%s QR width %d exceeds max expected %d cols", tc.name, cols, tc.maxCols)
			}
			if rows > tc.maxRows {
				t.Errorf("%s QR height %d exceeds max expected %d rows", tc.name, rows, tc.maxRows)
			}

			// Single QR code MUST always fit in a standard 80-column terminal (e.g. 80 cols)
			if cols > 80 {
				t.Errorf("%s QR single code width %d exceeds 80 terminal columns (will wrap!)", tc.name, cols)
			}

			// Verify rendered string line lengths match Dimensions exactly
			lines := RenderLines(matrix, WithQuietZone(2))
			if len(lines) != rows {
				t.Errorf("RenderLines returned %d lines, want %d", len(lines), rows)
			}
			for i, line := range lines {
				lineLen := len([]rune(line))
				if lineLen != cols {
					t.Errorf("Line %d rune count %d != calculated width %d", i, lineLen, cols)
				}
			}
		})
	}
}

func TestParseFormat(t *testing.T) {
	tests := []struct {
		input   string
		want    Format
		wantErr bool
	}{
		{"half", FormatHalfBlocks, false},
		{"HALF", FormatHalfBlocks, false},
		{"halfblocks", FormatHalfBlocks, false},
		{"1x2", FormatHalfBlocks, false},
		{"", FormatHalfBlocks, false},
		{"quad", FormatQuadrants, false},
		{"quadrant", FormatQuadrants, false},
		{"quadrants", FormatQuadrants, false},
		{"2x2", FormatQuadrants, false},
		{"sextant", FormatSextants, false},
		{"sextants", FormatSextants, false},
		{"2x3", FormatSextants, false},
		{"full", FormatBlocks, false},
		{"block", FormatBlocks, false},
		{"blocks", FormatBlocks, false},
		{"1x1", FormatBlocks, false},
		{"invalid", FormatHalfBlocks, true},
	}

	for _, tc := range tests {
		got, err := ParseFormat(tc.input)
		if tc.wantErr && err == nil {
			t.Errorf("ParseFormat(%q) expected error, got nil", tc.input)
		} else if !tc.wantErr && err != nil {
			t.Errorf("ParseFormat(%q) unexpected error: %v", tc.input, err)
		} else if !tc.wantErr && got != tc.want {
			t.Errorf("ParseFormat(%q) = %v, want %v", tc.input, got, tc.want)
		}
	}
}

func TestFormatString(t *testing.T) {
	tests := []struct {
		format Format
		want   string
	}{
		{FormatHalfBlocks, "half"},
		{FormatQuadrants, "quad"},
		{FormatSextants, "sextant"},
		{FormatBlocks, "full"},
		{Format(999), "unknown"},
	}

	for _, tc := range tests {
		if got := tc.format.String(); got != tc.want {
			t.Errorf("Format(%d).String() = %q, want %q", tc.format, got, tc.want)
		}
	}
}

