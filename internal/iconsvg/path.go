package iconsvg

import (
	"fmt"
	"strconv"
	"strings"
)

// normalizePath rewrites SVG path data as absolute commands in output space.
// Relative commands, H/V, and the S/T shorthands become C/Q/L with explicit
// control points, so the result needs no state from the source.
func normalizePath(d string, xf xform) (string, error) {
	p := &pathScanner{s: d}
	var segs []string
	var cmd byte
	var cx, cy float64 // current point, user space
	var sx, sy float64 // subpath start, user space
	var kx, ky float64 // last control point, for S and T
	var prev byte      // previous command, upper case
	for p.more() {
		if c := p.s[p.i]; isCommandLetter(c) {
			cmd = c
			p.i++
		} else if cmd == 0 || cmd == 'Z' || cmd == 'z' {
			return "", fmt.Errorf("expected command at offset %d", p.i)
		}
		rel := cmd >= 'a'
		up := cmd &^ 0x20
		abs := func(x, y float64) (float64, float64) {
			if rel {
				return x + cx, y + cy
			}
			return x, y
		}
		switch up {
		case 'M':
			x, y, err := p.pair()
			if err != nil {
				return "", err
			}
			x, y = abs(x, y)
			cx, cy, sx, sy = x, y, x, y
			segs = append(segs, seg("M", pt(xf, x, y)))
			cmd = 'L'
			if rel {
				cmd = 'l'
			}
		case 'L':
			x, y, err := p.pair()
			if err != nil {
				return "", err
			}
			cx, cy = abs(x, y)
			segs = append(segs, seg("L", pt(xf, cx, cy)))
		case 'H':
			x, err := p.number()
			if err != nil {
				return "", err
			}
			if rel {
				x += cx
			}
			cx = x
			segs = append(segs, seg("L", pt(xf, cx, cy)))
		case 'V':
			y, err := p.number()
			if err != nil {
				return "", err
			}
			if rel {
				y += cy
			}
			cy = y
			segs = append(segs, seg("L", pt(xf, cx, cy)))
		case 'C':
			v, err := p.values(6)
			if err != nil {
				return "", err
			}
			x1, y1 := abs(v[0], v[1])
			x2, y2 := abs(v[2], v[3])
			x, y := abs(v[4], v[5])
			segs = append(segs, seg("C", pt(xf, x1, y1), pt(xf, x2, y2), pt(xf, x, y)))
			kx, ky, cx, cy = x2, y2, x, y
		case 'S':
			v, err := p.values(4)
			if err != nil {
				return "", err
			}
			x1, y1 := cx, cy
			if prev == 'C' || prev == 'S' {
				x1, y1 = 2*cx-kx, 2*cy-ky
			}
			x2, y2 := abs(v[0], v[1])
			x, y := abs(v[2], v[3])
			segs = append(segs, seg("C", pt(xf, x1, y1), pt(xf, x2, y2), pt(xf, x, y)))
			kx, ky, cx, cy = x2, y2, x, y
		case 'Q':
			v, err := p.values(4)
			if err != nil {
				return "", err
			}
			x1, y1 := abs(v[0], v[1])
			x, y := abs(v[2], v[3])
			segs = append(segs, seg("Q", pt(xf, x1, y1), pt(xf, x, y)))
			kx, ky, cx, cy = x1, y1, x, y
		case 'T':
			x, y, err := p.pair()
			if err != nil {
				return "", err
			}
			x1, y1 := cx, cy
			if prev == 'Q' || prev == 'T' {
				x1, y1 = 2*cx-kx, 2*cy-ky
			}
			x, y = abs(x, y)
			segs = append(segs, seg("Q", pt(xf, x1, y1), pt(xf, x, y)))
			kx, ky, cx, cy = x1, y1, x, y
		case 'A':
			rx, err := p.number()
			if err != nil {
				return "", err
			}
			ry, err := p.number()
			if err != nil {
				return "", err
			}
			rot, err := p.number()
			if err != nil {
				return "", err
			}
			large, err := p.flag()
			if err != nil {
				return "", err
			}
			sweep, err := p.flag()
			if err != nil {
				return "", err
			}
			x, y, err := p.pair()
			if err != nil {
				return "", err
			}
			x, y = abs(x, y)
			segs = append(segs, fmt.Sprintf("A%s,%s %s %s %s %s",
				fmtNum(rx*xf.s), fmtNum(ry*xf.s), fmtNum(rot), flagStr(large), flagStr(sweep), pt(xf, x, y)))
			cx, cy = x, y
		case 'Z':
			segs = append(segs, "Z")
			cx, cy = sx, sy
		default:
			return "", fmt.Errorf("unsupported path command %q", cmd)
		}
		prev = up
	}
	return strings.Join(segs, " "), nil
}

func isCommandLetter(c byte) bool {
	return strings.IndexByte("MmLlHhVvCcSsQqTtAaZz", c) >= 0
}

func flagStr(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

// pt formats a user-space point in output space.
func pt(xf xform, x, y float64) string {
	X, Y := xf.apply(x, y)
	return fmtNum(X) + "," + fmtNum(Y)
}

// seg joins a command letter and its point list.
func seg(letter string, points ...string) string {
	return letter + strings.Join(points, " ")
}

// pathScanner reads SVG path data. Separators are optional, as SVG allows.
type pathScanner struct {
	s string
	i int
}

func (p *pathScanner) skip() {
	for p.i < len(p.s) && strings.IndexByte(" \t\r\n,", p.s[p.i]) >= 0 {
		p.i++
	}
}

func (p *pathScanner) more() bool {
	p.skip()
	return p.i < len(p.s)
}

func (p *pathScanner) number() (float64, error) {
	p.skip()
	start := p.i
	if p.i < len(p.s) && (p.s[p.i] == '+' || p.s[p.i] == '-') {
		p.i++
	}
	digits := p.digits()
	if p.i < len(p.s) && p.s[p.i] == '.' {
		p.i++
		digits += p.digits()
	}
	if digits == 0 {
		return 0, fmt.Errorf("expected number at offset %d", start)
	}
	if p.i < len(p.s) && (p.s[p.i] == 'e' || p.s[p.i] == 'E') {
		j := p.i + 1
		if j < len(p.s) && (p.s[j] == '+' || p.s[j] == '-') {
			j++
		}
		if j < len(p.s) && isDigit(p.s[j]) {
			p.i = j
			p.digits()
		}
	}
	return strconv.ParseFloat(p.s[start:p.i], 64)
}

func (p *pathScanner) digits() int {
	n := 0
	for p.i < len(p.s) && isDigit(p.s[p.i]) {
		p.i++
		n++
	}
	return n
}

func (p *pathScanner) flag() (bool, error) {
	p.skip()
	if p.i < len(p.s) && (p.s[p.i] == '0' || p.s[p.i] == '1') {
		v := p.s[p.i] == '1'
		p.i++
		return v, nil
	}
	return false, fmt.Errorf("expected arc flag at offset %d", p.i)
}

func (p *pathScanner) pair() (float64, float64, error) {
	x, err := p.number()
	if err != nil {
		return 0, 0, err
	}
	y, err := p.number()
	if err != nil {
		return 0, 0, err
	}
	return x, y, nil
}

func (p *pathScanner) values(n int) ([]float64, error) {
	out := make([]float64, n)
	for i := range out {
		v, err := p.number()
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}
