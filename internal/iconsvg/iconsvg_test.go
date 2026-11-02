package iconsvg

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestVectorDrawableGolden(t *testing.T) {
	src, err := os.ReadFile("testdata/small.svg")
	if err != nil {
		t.Fatal(err)
	}
	layers, err := ParseLayers(src, "testdata/small.svg")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := layers["empty"]; !ok {
		t.Fatal("empty layer group must be present even without items")
	}
	got := VectorDrawable(layers["base"], "testdata/small.svg")
	want, err := os.ReadFile("testdata/small.xml")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("golden mismatch\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}

func TestNormalizePath(t *testing.T) {
	noop := identity()
	tests := []struct {
		name string
		d    string
		xf   xform
		want string
	}{
		{"relative moveto lineto", "m10 10 l5 0 h-5 z", noop, "M10,10 L15,10 L10,10 Z"},
		{"relative cubic", "M0,0 c1,1 2,2 3,3", noop, "M0,0 C1,1 2,2 3,3"},
		{"smooth cubic without previous control", "M1 1 s 0 0 0 0", noop, "M1,1 C1,1 1,1 1,1"},
		{"compact arc flags", "M0 0a5,5 0 0110 0", noop, "M0,0 A5,5 0 0 1 10,0"},
		{"implicit lineto after moveto", "M0 0 1 1 2 2", noop, "M0,0 L1,1 L2,2"},
		{"transform is applied", "M1,1 L2,2", xform{s: 2, tx: 1, ty: 1}, "M3,3 L5,5"},
		{"arc radius scales", "M0,0 A1,1 0 0 1 2,2", xform{s: 2}, "M0,0 A2,2 0 0 1 4,4"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizePath(tt.d, tt.xf)
			if err != nil {
				t.Fatalf("normalizePath(%q): %v", tt.d, err)
			}
			if got != tt.want {
				t.Errorf("normalizePath(%q) = %q, want %q", tt.d, got, tt.want)
			}
		})
	}
}

func TestNormalizePathErrors(t *testing.T) {
	for _, d := range []string{"X1 2", "M1", "M1,2 Z 3", "M1,2 A1 1 0 2 3 4"} {
		if _, err := normalizePath(d, identity()); err == nil {
			t.Errorf("normalizePath(%q) succeeded, want error", d)
		}
	}
}

func TestFmtNum(t *testing.T) {
	tests := map[float64]string{
		0.1 + 0.2: "0.3",
		59.25:     "59.25",
		0.6:       "0.6",
		2.5:       "2.5",
		-0.0004:   "0",
		-3.5:      "-3.5",
	}
	for in, want := range tests {
		if got := fmtNum(in); got != want {
			t.Errorf("fmtNum(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestParseLayersRejects(t *testing.T) {
	head := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 108 108">` + "\n"
	tests := []struct {
		name string
		body string
		line int
		want string
	}{
		{"rotate transform", `<g id="a" transform="rotate(10)">` + "\n" + `<path d="M0 0 L1 1" stroke="#000"/></g>`, 2, "rotate"},
		{"text element", `<g id="a">` + "\n" + `<text>hi</text></g>`, 3, "unsupported element <text>"},
		{"gradient paint", `<g id="a">` + "\n" + `<path d="M0 0 L1 1" fill="url(#g)"/></g>`, 3, "unsupported paint"},
		{"unknown style property", `<g id="a">` + "\n\n" + `<path d="M0 0 L1 1" style="filter:blur(2)" stroke="#000"/></g>`, 4, "unsupported style property"},
		{"ungrouped top-level path", "\n" + `<path d="M0 0 L1 1" stroke="#000"/>`, 3, "not a layer group"},
		{"missing layer id", `<g>` + "\n" + `</g>`, 2, "needs an id"},
		{"rounded rect", `<g id="a">` + "\n" + `<rect width="4" height="4" rx="1" stroke="#000"/></g>`, 3, "rounded rect"},
		{"non-uniform scale", `<g id="a" transform="scale(2,3)">` + "\n" + `<path d="M0 0" stroke="#000"/></g>`, 2, "uniform"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := head + tt.body + "\n</svg>\n"
			_, err := ParseLayers([]byte(src), "bad.svg")
			if err == nil {
				t.Fatalf("ParseLayers succeeded, want error containing %q", tt.want)
			}
			prefix := fmt.Sprintf("bad.svg:%d: ", tt.line)
			if !strings.HasPrefix(err.Error(), prefix) {
				t.Errorf("error %q does not start with %q", err, prefix)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %q does not contain %q", err, tt.want)
			}
		})
	}
}

func TestParseLayersViewBox(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><g id="a"/></svg>`
	if _, err := ParseLayers([]byte(src), "bad.svg"); err == nil || !strings.Contains(err.Error(), "viewBox") {
		t.Fatalf("ParseLayers error = %v, want viewBox error", err)
	}
}

func TestGenerateDeterministic(t *testing.T) {
	first, err := Generate("../..")
	if err != nil {
		t.Fatal(err)
	}
	second, err := Generate("../..")
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 3 {
		t.Fatalf("Generate returned %d files, want 3", len(first))
	}
	for name, content := range first {
		if !bytes.Equal(content, second[name]) {
			t.Errorf("%s differs between runs", name)
		}
	}
}
