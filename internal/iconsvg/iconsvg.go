// Package iconsvg converts the editable SVG icon sources in art/icon into
// Android VectorDrawable XML. It accepts a strict SVG subset and rejects
// anything it cannot reproduce exactly, reporting the file and line.
package iconsvg

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// ViewSize is the adaptive-icon viewport in dp. Sources must declare it as their viewBox.
const ViewSize = 108

const viewBox = "0 0 108 108"

// Item is one path after styles and transforms are resolved. Fill and Stroke
// hold #RRGGBB, or are empty when that paint is none.
type Item struct {
	ID          string
	Path        string
	Fill        string
	FillAlpha   float64
	Stroke      string
	StrokeAlpha float64
	StrokeWidth float64
	LineCap     string
	LineJoin    string
}

// Layers maps the id of each top-level group of a source to its items, in document order.
type Layers map[string][]Item

// ignoredElements never render and are skipped wherever they appear.
var ignoredElements = map[string]bool{
	"defs": true, "metadata": true, "namedview": true, "title": true, "desc": true,
}

// presentationAttrs are the only attributes read as styling; other attributes such as
// id, inkscape:label or sodipodi:* are ignored.
var presentationAttrs = []string{
	"fill", "fill-opacity", "fill-rule",
	"stroke", "stroke-opacity", "stroke-width", "stroke-linecap", "stroke-linejoin",
	"stroke-miterlimit", "stroke-dasharray", "stroke-dashoffset",
	"display", "opacity", "visibility",
}

// rejectedAttrs would change rendering in ways the converter cannot reproduce.
var rejectedAttrs = []string{"clip-path", "mask", "filter"}

// ParseLayers converts an SVG source into layers. Name is used in error messages.
func ParseLayers(src []byte, name string) (Layers, error) {
	root, err := parseTree(src, name)
	if err != nil {
		return nil, err
	}
	w := walker{file: name}
	if root.name != "svg" {
		return nil, w.fail(root, "root element must be <svg>, got <%s>", root.name)
	}
	if vb := root.attrs["viewBox"]; vb != viewBox {
		return nil, w.fail(root, "viewBox must be %q, got %q", viewBox, vb)
	}
	layers := Layers{}
	for _, ch := range root.children {
		if ignoredElements[ch.name] {
			continue
		}
		if ch.name != "g" {
			return nil, w.fail(ch, "top-level <%s> is not a layer group; wrap it in <g id=...>", ch.name)
		}
		id := ch.attrs["id"]
		if id == "" {
			return nil, w.fail(ch, "layer group needs an id")
		}
		if _, dup := layers[id]; dup {
			return nil, w.fail(ch, "duplicate layer id %q", id)
		}
		items := []Item{}
		if err := w.walk(ch, frame{st: initialStyle(), xf: identity()}, &items); err != nil {
			return nil, err
		}
		layers[id] = items
	}
	return layers, nil
}

// node is a minimal XML element tree that keeps the source line of each start tag.
type node struct {
	name     string
	attrs    map[string]string
	line     int
	children []*node
}

func parseTree(src []byte, file string) (*node, error) {
	dec := xml.NewDecoder(bytes.NewReader(src))
	var root *node
	var stack []*node
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			off := min(int(dec.InputOffset()), len(src))
			n := &node{
				name:  t.Name.Local,
				attrs: map[string]string{},
				line:  bytes.Count(src[:off], []byte{'\n'}) + 1,
			}
			for _, a := range t.Attr {
				if a.Name.Space == "" {
					n.attrs[a.Name.Local] = a.Value
				}
			}
			switch {
			case len(stack) > 0:
				parent := stack[len(stack)-1]
				parent.children = append(parent.children, n)
			case root == nil:
				root = n
			default:
				return nil, fmt.Errorf("%s:%d: more than one root element", file, n.line)
			}
			stack = append(stack, n)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		}
	}
	if root == nil {
		return nil, fmt.Errorf("%s: no root element", file)
	}
	return root, nil
}

// frame is the inherited state of an element: its style and the transform to
// user space of the top-level viewport.
type frame struct {
	st style
	xf xform
}

type walker struct {
	file string
}

func (w walker) fail(n *node, format string, args ...any) error {
	return fmt.Errorf("%s:%d: %s", w.file, n.line, fmt.Sprintf(format, args...))
}

func (w walker) walk(n *node, parent frame, out *[]Item) error {
	if ignoredElements[n.name] {
		return nil
	}
	st := parent.st
	hidden, err := w.applyStyle(n, &st)
	if err != nil || hidden {
		return err
	}
	t, err := parseTransform(n.attrs["transform"])
	if err != nil {
		return w.fail(n, "%v", err)
	}
	f := frame{st: st, xf: parent.xf.mul(t)}
	switch n.name {
	case "g":
		for _, ch := range n.children {
			if err := w.walk(ch, f, out); err != nil {
				return err
			}
		}
		return nil
	case "path":
		return w.emit(n, f, n.attrs["d"], out)
	case "circle":
		v, err := w.values(n, "cx", "cy", "r")
		if err != nil || v[2] <= 0 {
			return err
		}
		return w.emit(n, f, ellipsePath(v[0], v[1], v[2], v[2]), out)
	case "ellipse":
		v, err := w.values(n, "cx", "cy", "rx", "ry")
		if err != nil || v[2] <= 0 || v[3] <= 0 {
			return err
		}
		return w.emit(n, f, ellipsePath(v[0], v[1], v[2], v[3]), out)
	case "rect":
		v, err := w.values(n, "x", "y", "width", "height", "rx", "ry")
		if err != nil {
			return err
		}
		if v[4] != 0 || v[5] != 0 {
			return w.fail(n, "rounded rect corners are not supported; use a path")
		}
		if v[2] <= 0 || v[3] <= 0 {
			return nil
		}
		return w.emit(n, f, rectPath(v[0], v[1], v[2], v[3]), out)
	default:
		return w.fail(n, "unsupported element <%s>", n.name)
	}
}

// values reads numeric attributes in the order given; missing attributes read as 0.
func (w walker) values(n *node, names ...string) ([]float64, error) {
	out := make([]float64, len(names))
	for i, name := range names {
		s, ok := n.attrs[name]
		if !ok {
			continue
		}
		f, err := parseNumber(s)
		if err != nil {
			return nil, w.fail(n, "attribute %s: %v", name, err)
		}
		out[i] = f
	}
	return out, nil
}

// applyStyle folds presentation attributes and the style attribute into st.
// It reports hidden for display:none, which skips the element and its children.
func (w walker) applyStyle(n *node, st *style) (bool, error) {
	for _, name := range rejectedAttrs {
		if _, ok := n.attrs[name]; ok {
			return false, w.fail(n, "%s is not supported", name)
		}
	}
	hidden := false
	apply := func(name, value string) error {
		if name == "display" && value == "none" {
			hidden = true
			return nil
		}
		return st.set(name, value)
	}
	for _, name := range presentationAttrs {
		if v, ok := n.attrs[name]; ok {
			if err := apply(name, strings.TrimSpace(v)); err != nil {
				return false, w.fail(n, "%v", err)
			}
		}
	}
	for decl := range strings.SplitSeq(n.attrs["style"], ";") {
		if strings.TrimSpace(decl) == "" {
			continue
		}
		name, value, ok := strings.Cut(decl, ":")
		if !ok {
			return false, w.fail(n, "malformed style declaration %q", strings.TrimSpace(decl))
		}
		if err := apply(strings.TrimSpace(name), strings.TrimSpace(value)); err != nil {
			return false, w.fail(n, "%v", err)
		}
	}
	return hidden, nil
}

// emit normalizes d and appends one item, unless the element paints nothing.
func (w walker) emit(n *node, f frame, d string, out *[]Item) error {
	st := f.st
	if st.fill == "none" && st.stroke == "none" {
		return nil
	}
	if strings.TrimSpace(d) == "" {
		return w.fail(n, "missing path data")
	}
	path, err := normalizePath(d, f.xf)
	if err != nil {
		return w.fail(n, "path data: %v", err)
	}
	it := Item{ID: n.attrs["id"], Path: path}
	if st.fill != "none" {
		it.Fill = st.fill
		it.FillAlpha = st.fillAlpha
	}
	if st.stroke != "none" {
		it.Stroke = st.stroke
		it.StrokeAlpha = st.strokeAlpha
		it.StrokeWidth = st.strokeWidth * f.xf.s
		it.LineCap = st.linecap
		it.LineJoin = st.linejoin
	}
	*out = append(*out, it)
	return nil
}

func ellipsePath(cx, cy, rx, ry float64) string {
	return fmt.Sprintf("M%s,%s A%s,%s 0 1,0 %s,%s A%s,%s 0 1,0 %s,%s Z",
		raw(cx-rx), raw(cy), raw(rx), raw(ry), raw(cx+rx), raw(cy),
		raw(rx), raw(ry), raw(cx-rx), raw(cy))
}

func rectPath(x, y, w, h float64) string {
	return fmt.Sprintf("M%s,%s H%s V%s H%s Z",
		raw(x), raw(y), raw(x+w), raw(y+h), raw(x))
}

// raw formats a user-space number exactly; output precision is applied later by fmtNum.
func raw(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// style holds the inherited paint and stroke properties.
type style struct {
	fill        string // "none" or #RRGGBB
	fillAlpha   float64
	stroke      string // "none" or #RRGGBB
	strokeAlpha float64
	strokeWidth float64
	linecap     string
	linejoin    string
}

// initialStyle is the SVG initial value: black fill, no stroke.
func initialStyle() style {
	return style{
		fill: "#000000", fillAlpha: 1,
		stroke: "none", strokeAlpha: 1,
		strokeWidth: 1, linecap: "butt", linejoin: "miter",
	}
}

func (s *style) set(name, v string) error {
	var err error
	switch name {
	case "fill":
		s.fill, err = parsePaint(v)
	case "stroke":
		s.stroke, err = parsePaint(v)
	case "fill-opacity":
		s.fillAlpha, err = parseAlpha(v)
	case "stroke-opacity":
		s.strokeAlpha, err = parseAlpha(v)
	case "stroke-width":
		s.strokeWidth, err = parseNumber(v)
		if err == nil && s.strokeWidth < 0 {
			err = fmt.Errorf("negative stroke-width %q", v)
		}
	case "stroke-linecap":
		if !slices.Contains([]string{"butt", "round", "square"}, v) {
			err = fmt.Errorf("unsupported stroke-linecap %q", v)
		}
		s.linecap = v
	case "stroke-linejoin":
		if !slices.Contains([]string{"miter", "round", "bevel"}, v) {
			err = fmt.Errorf("unsupported stroke-linejoin %q", v)
		}
		s.linejoin = v
	case "stroke-miterlimit":
		err = requireDefault(name, v, "4")
	case "stroke-dasharray":
		err = requireDefault(name, v, "none")
	case "stroke-dashoffset":
		err = requireDefault(name, v, "0")
	case "fill-rule":
		err = requireDefault(name, v, "nonzero")
	case "opacity":
		err = requireDefault(name, v, "1")
	case "visibility":
		err = requireDefault(name, v, "visible")
	case "display":
		err = requireDefault(name, v, "inline")
	default:
		err = fmt.Errorf("unsupported style property %q", name)
	}
	return err
}

func requireDefault(name, v, want string) error {
	if v != want {
		return fmt.Errorf("unsupported %s %q (only %q is supported)", name, v, want)
	}
	return nil
}

func parsePaint(v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "none" {
		return "none", nil
	}
	hex, ok := strings.CutPrefix(v, "#")
	if !ok {
		return "", fmt.Errorf("unsupported paint %q (use #RRGGBB or none)", v)
	}
	if len(hex) == 3 {
		hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
	}
	if len(hex) != 6 {
		return "", fmt.Errorf("unsupported paint %q (use #RRGGBB or none)", v)
	}
	if _, err := strconv.ParseUint(hex, 16, 32); err != nil {
		return "", fmt.Errorf("unsupported paint %q (use #RRGGBB or none)", v)
	}
	return "#" + strings.ToUpper(hex), nil
}

func parseAlpha(v string) (float64, error) {
	f, err := parseNumber(v)
	if err != nil {
		return 0, err
	}
	if f < 0 || f > 1 {
		return 0, fmt.Errorf("opacity %q outside [0,1]", v)
	}
	return f, nil
}

// parseNumber reads a plain number, optionally with a px suffix.
func parseNumber(v string) (float64, error) {
	s := strings.TrimSuffix(strings.TrimSpace(v), "px")
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number %q", v)
	}
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, fmt.Errorf("invalid number %q", v)
	}
	return f, nil
}

// xform maps user space to output space as p -> s*p + t. Only uniform positive
// scale and translation are supported, so arcs and stroke widths stay exact.
type xform struct {
	s, tx, ty float64
}

func identity() xform { return xform{s: 1} }

// mul returns a∘b: b is applied to a point first.
func (a xform) mul(b xform) xform {
	return xform{s: a.s * b.s, tx: a.s*b.tx + a.tx, ty: a.s*b.ty + a.ty}
}

func (a xform) apply(x, y float64) (float64, float64) {
	return a.s*x + a.tx, a.s*y + a.ty
}

// parseTransform reads a transform list. translate, uniform scale and matrix with
// b=c=0 and a=d>0 are baked into the path; rotate and skew are rejected.
func parseTransform(v string) (xform, error) {
	t := identity()
	rest := strings.TrimSpace(v)
	for rest != "" {
		open := strings.IndexByte(rest, '(')
		closing := strings.IndexByte(rest, ')')
		if open < 0 || closing < open {
			return t, fmt.Errorf("malformed transform %q", v)
		}
		name := strings.TrimSpace(rest[:open])
		args, err := parseArgs(rest[open+1 : closing])
		if err != nil {
			return t, fmt.Errorf("transform %q: %v", v, err)
		}
		op, err := transformOp(name, args)
		if err != nil {
			return t, err
		}
		t = t.mul(op)
		rest = strings.TrimLeftFunc(rest[closing+1:], isSeparator)
	}
	return t, nil
}

func isSeparator(r rune) bool {
	return r == ',' || unicode.IsSpace(r)
}

func parseArgs(s string) ([]float64, error) {
	var out []float64
	for field := range strings.FieldsFuncSeq(s, isSeparator) {
		f, err := parseNumber(field)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

func transformOp(name string, args []float64) (xform, error) {
	switch name {
	case "translate":
		if len(args) != 1 && len(args) != 2 {
			return xform{}, fmt.Errorf("translate takes 1 or 2 arguments")
		}
		ty := 0.0
		if len(args) == 2 {
			ty = args[1]
		}
		return xform{s: 1, tx: args[0], ty: ty}, nil
	case "scale":
		if len(args) != 1 && len(args) != 2 {
			return xform{}, fmt.Errorf("scale takes 1 or 2 arguments")
		}
		sy := args[0]
		if len(args) == 2 {
			sy = args[1]
		}
		if args[0] != sy || args[0] <= 0 {
			return xform{}, fmt.Errorf("only uniform positive scale is supported")
		}
		return xform{s: args[0]}, nil
	case "matrix":
		if len(args) != 6 {
			return xform{}, fmt.Errorf("matrix takes 6 arguments")
		}
		a, b, c, d, e, f := args[0], args[1], args[2], args[3], args[4], args[5]
		if b != 0 || c != 0 || a != d || a <= 0 {
			return xform{}, fmt.Errorf("only matrix with uniform positive scale and no rotation or skew is supported")
		}
		return xform{s: a, tx: e, ty: f}, nil
	case "rotate", "skewX", "skewY":
		return xform{}, fmt.Errorf("transform %s is not supported; rotate and skew cannot be baked", name)
	default:
		return xform{}, fmt.Errorf("unknown transform %q", name)
	}
}
