package iconsvg

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
)

// Legacy launcher icons (API below 26) are the composed release icon clipped to a
// rounded square, plus a circle for the round variant. The mask geometry was fitted
// to the shipped 192px PNGs (square inset 5.8px, corner radius 40px, circle inset
// 5.8px) and is expressed in the 108-unit viewBox so it scales to every density.
const (
	legacyInset  = 5.8 * ViewSize / 192
	legacyCorner = 40 * ViewSize / 192
)

// legacyDensities lists the mipmap folders of the main source set and their icon sizes in px.
var legacyDensities = []struct {
	dir string
	px  int
}{
	{"mipmap-mdpi", 48},
	{"mipmap-hdpi", 72},
	{"mipmap-xhdpi", 96},
	{"mipmap-xxhdpi", 144},
	{"mipmap-xxxhdpi", 192},
}

const mainResDir = "app/src/main/res"

// GenerateLegacy renders the legacy square and round PNG icons below root with
// rsvg-convert. The PNGs are re-encoded in Go, which writes no metadata chunks.
func GenerateLegacy(root string) (map[string][]byte, error) {
	if _, err := exec.LookPath("rsvg-convert"); err != nil {
		return nil, fmt.Errorf("legacy PNG icons need rsvg-convert on PATH: %w", err)
	}
	tmp, err := os.MkdirTemp("", "iconsvg-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	composite := filepath.Join(root, filepath.FromSlash(launcherSVG))
	files := map[string][]byte{}
	for _, d := range legacyDensities {
		square, err := renderLegacy(tmp, composite, squareMask(), d.px)
		if err != nil {
			return nil, fmt.Errorf("%s square: %w", d.dir, err)
		}
		round, err := renderLegacy(tmp, composite, circleMask(), d.px)
		if err != nil {
			return nil, fmt.Errorf("%s round: %w", d.dir, err)
		}
		files[path.Join(mainResDir, d.dir, "ic_launcher.png")] = square
		files[path.Join(mainResDir, d.dir, "ic_launcher_round.png")] = round
	}
	return files, nil
}

// renderLegacy clips the composite icon to the mask at px×px and returns PNG bytes.
func renderLegacy(tmp, composite, mask string, px int) ([]byte, error) {
	maskFile := filepath.Join(tmp, "mask.svg")
	if err := os.WriteFile(maskFile, []byte(mask), 0o644); err != nil {
		return nil, err
	}
	iconPNG, err := rsvgPNG(tmp, composite, px)
	if err != nil {
		return nil, err
	}
	maskPNG, err := rsvgPNG(tmp, maskFile, px)
	if err != nil {
		return nil, err
	}
	icon, err := png.Decode(bytes.NewReader(iconPNG))
	if err != nil {
		return nil, err
	}
	shape, err := png.Decode(bytes.NewReader(maskPNG))
	if err != nil {
		return nil, err
	}
	b := icon.Bounds()
	out := image.NewNRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := color.NRGBAModel.Convert(icon.At(x, y)).(color.NRGBA)
			m := color.NRGBAModel.Convert(shape.At(x, y)).(color.NRGBA)
			c.A = uint8(uint32(c.A) * uint32(m.A) / 255)
			out.SetNRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, out); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// rsvgPNG renders an SVG file at px×px with rsvg-convert and returns the PNG bytes.
func rsvgPNG(tmp, svg string, px int) ([]byte, error) {
	out := filepath.Join(tmp, fmt.Sprintf("render-%d.png", px))
	cmd := exec.Command("rsvg-convert", "-w", strconv.Itoa(px), "-h", strconv.Itoa(px), "-o", out, svg)
	if msg, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("rsvg-convert %s: %v: %s", svg, err, bytes.TrimSpace(msg))
	}
	return os.ReadFile(out)
}

func squareMask() string {
	size := ViewSize - 2*legacyInset
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+
		`<rect x="%s" y="%s" width="%s" height="%s" rx="%s" fill="#fff"/></svg>`+"\n",
		ViewSize, ViewSize, ViewSize, ViewSize,
		fixed(legacyInset), fixed(legacyInset), fixed(size), fixed(size), fixed(legacyCorner))
}

func circleMask() string {
	r := ViewSize/2.0 - legacyInset
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+
		`<circle cx="%s" cy="%s" r="%s" fill="#fff"/></svg>`+"\n",
		ViewSize, ViewSize, ViewSize, ViewSize,
		fixed(ViewSize/2.0), fixed(ViewSize/2.0), fixed(r))
}

// fixed formats a mask coordinate with four decimals.
func fixed(v float64) string {
	return strconv.FormatFloat(v, 'f', 4, 64)
}
