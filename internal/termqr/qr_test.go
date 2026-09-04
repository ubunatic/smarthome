package termqr

import (
	"bytes"
	"strings"
	"testing"

	qrcode "github.com/skip2/go-qrcode"
)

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
}

func TestRender2x2Simple(t *testing.T) {
	// A 2x2 matrix with TL, TR, BL, BR set
	matrix := [][]bool{
		{true, false},
		{false, true},
	}
	// With QuietZone = 0, should render 1 character: '▚' (mask 9 = 1001) + '\n'
	got := Render(matrix, WithQuietZone(0))
	want := "▚\n"
	if got != want {
		t.Errorf("Render 2x2 with QZ 0 = %q, want %q", got, want)
	}
}

func TestRenderOddDimensions(t *testing.T) {
	// 3x3 matrix with center dark
	matrix := [][]bool{
		{false, false, false},
		{false, true, false},
		{false, false, false},
	}
	// With QZ = 0:
	// totalW = 3, totalH = 3 -> rendered as 2x2 character cells (each covering 2x2 modules)
	// (0,0)-(1,1): TL=F, TR=F, BL=F, BR=T -> '▗' (1)
	// (2,0)-(3,1): TL=F, TR=F, BL=F, BR=F -> ' ' (0)
	// (0,2)-(1,3): TL=F, TR=F, BL=F, BR=F -> ' ' (0)
	// (2,2)-(3,3): TL=F, TR=F, BL=F, BR=F -> ' ' (0)
	// Row 1: "▗ \n"
	// Row 2: "  \n"
	got := Render(matrix, WithQuietZone(0))
	want := "▗ \n  \n"
	if got != want {
		t.Errorf("Render 3x3 with QZ 0 = %q, want %q", got, want)
	}
}

func TestRenderInvert(t *testing.T) {
	matrix := [][]bool{
		{true, false},
		{false, true},
	}
	// Inverted 2x2:
	// TL=false (0), TR=true (1), BL=true (1), BR=false (0)
	// Mask: 0110 = 6 -> '▞'
	got := Render(matrix, WithQuietZone(0), WithInvert(true))
	want := "▞\n"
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
	// 2x2 cells:
	// Cell (0,0): TL(0,0)=F, TR(1,0)=F, BL(0,1)=F, BR(1,1)=T -> '▗'
	// Cell (2,0): TL(2,0)=F, TR(3,0)=F, BL(2,1)=F, BR(3,1)=F -> ' '
	// Cell (0,2): TL(0,2)=F, TR(1,2)=F, BL(0,3)=F, BR(1,3)=F -> ' '
	// Cell (2,2): TL(2,2)=F, TR(3,2)=F, BL(2,3)=F, BR(3,3)=F -> ' '
	got := Render(matrix, WithQuietZone(1))
	want := "▗ \n  \n"
	if got != want {
		t.Errorf("Render 1x1 with QZ 1 = %q, want %q", got, want)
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
}
