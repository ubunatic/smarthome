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
