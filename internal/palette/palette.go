// Package palette holds a set of colours in OKLab and mixes them there.
package palette

import (
	"fmt"
	"regexp"

	"github.com/0mega24/golor/v2"
	"github.com/0mega24/golor/v2/convert"
)

// hexRE finds colours in free text; hexFullRE checks one value.
var (
	hexRE     = regexp.MustCompile(`#?\b([0-9a-fA-F]{6}|[0-9a-fA-F]{3})\b`)
	hexFullRE = regexp.MustCompile(`^#?([0-9a-fA-F]{6}|[0-9a-fA-F]{3})$`)
)

// Find returns every hex colour in text, without the "#".
func Find(text string) []string {
	var out []string
	for _, m := range hexRE.FindAllStringSubmatch(text, -1) {
		out = append(out, m[1])
	}
	return out
}

// ParseHex accepts only 3- or 6-digit hex; golor.Hex would also take alpha forms.
func ParseHex(s string) (golor.Color, error) {
	if !hexFullRE.MatchString(s) {
		return golor.Color{}, fmt.Errorf("not a hex colour: %q", s)
	}
	return golor.Hex(s)
}

// Palette holds colours in OKLab. Interpolation in OKLab gives smooth mixes.
type Palette []convert.OKLab

// New makes a palette. One colour becomes five shades of it.
func New(cols []golor.Color) Palette {
	p := make(Palette, len(cols))
	for i, c := range cols {
		p[i] = convert.ToOKLab(c)
	}
	if len(p) == 1 { // one colour: make darker and lighter shades
		c := p[0]
		p = Palette{}
		for _, d := range []float64{-0.16, -0.08, 0, 0.08, 0.16} {
			p = append(p, convert.OKLab{L: clamp01(c.L + d), A: c.A, B: c.B})
		}
	}
	return p
}

func clamp01(v float64) float64 { return min(1, max(0, v)) }

func labHex(l convert.OKLab) string { return convert.FromOKLab(l).String() }

// Hex is colour i as #rrggbb; i wraps around.
func (p Palette) Hex(i int) string { return labHex(p[i%len(p)]) }

// FG is colour i of the colours that are not the background (colour 0).
func (p Palette) FG(i int) string { return p.Hex(1 + i%(len(p)-1)) }

// Sample is the colour at position t (0..1) along the palette from colour lo,
// with lightness moved by shift.
func (p Palette) Sample(t, shift float64, lo int) string {
	labs := p[lo:]
	if len(labs) == 1 {
		labs = Palette{labs[0], labs[0]}
	}
	t = clamp01(t) * float64(len(labs)-1)
	i := min(int(t), len(labs)-2)
	f := t - float64(i)
	a, b := labs[i], labs[i+1]
	return labHex(convert.OKLab{
		L: clamp01(a.L + (b.L-a.L)*f + shift),
		A: a.A + (b.A-a.A)*f,
		B: a.B + (b.B-a.B)*f,
	})
}

// Spread gives n colours, equally spaced along the palette.
func (p Palette) Spread(n int) []string {
	out := make([]string, n)
	for i := range out {
		if n == len(p) {
			out[i] = p.Hex(i)
		} else {
			out[i] = p.Sample(float64(i)/float64(max(1, n-1)), 0, 0)
		}
	}
	return out
}
