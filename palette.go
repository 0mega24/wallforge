package main

import (
	"fmt"
	"regexp"

	"github.com/0mega24/golor/v2"
	"github.com/0mega24/golor/v2/convert"
)

// hexRE finds colours in free text (stdin); hexFullRE checks one argument.
var (
	hexRE     = regexp.MustCompile(`#?\b([0-9a-fA-F]{6}|[0-9a-fA-F]{3})\b`)
	hexFullRE = regexp.MustCompile(`^#?([0-9a-fA-F]{6}|[0-9a-fA-F]{3})$`)
)

// parseHex accepts only 3- or 6-digit hex; golor.Hex would also take alpha forms.
func parseHex(s string) (golor.Color, error) {
	if !hexFullRE.MatchString(s) {
		return golor.Color{}, fmt.Errorf("not a hex colour: %q", s)
	}
	return golor.Hex(s)
}

// palette holds colours in OKLab. Interpolation in OKLab gives smooth mixes.
type palette []convert.OKLab

func newPalette(cols []golor.Color) palette {
	p := make(palette, len(cols))
	for i, c := range cols {
		p[i] = convert.ToOKLab(c)
	}
	if len(p) == 1 { // one colour: make darker and lighter shades
		c := p[0]
		p = palette{}
		for _, d := range []float64{-0.16, -0.08, 0, 0.08, 0.16} {
			p = append(p, convert.OKLab{L: clamp01(c.L + d), A: c.A, B: c.B})
		}
	}
	return p
}

func clamp01(v float64) float64 { return min(1, max(0, v)) }

func labHex(l convert.OKLab) string { return convert.FromOKLab(l).String() }

func (p palette) hex(i int) string { return labHex(p[i%len(p)]) }

// fg is colour i of the colours that are not the background (colour 0).
func (p palette) fg(i int) string { return p.hex(1 + i%(len(p)-1)) }

// sample is the colour at position t (0..1) along the palette from colour lo,
// with lightness moved by shift.
func (p palette) sample(t, shift float64, lo int) string {
	labs := p[lo:]
	if len(labs) == 1 {
		labs = palette{labs[0], labs[0]}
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

// spread gives n colours, equally spaced along the palette.
func (p palette) spread(n int) []string {
	out := make([]string, n)
	for i := range out {
		if n == len(p) {
			out[i] = p.hex(i)
		} else {
			out[i] = p.sample(float64(i)/float64(max(1, n-1)), 0, 0)
		}
	}
	return out
}

// stops writes steps+1 gradient stops along the palette from colour lo. More stops keep
// the OKLab mix in sRGB renderers.
func (p palette) stops(steps, lo int) string {
	s := ""
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		s += fmt.Sprintf(`<stop offset="%s%%" stop-color="%s"/>`, num(100*t), p.sample(t, 0, lo))
	}
	return s
}
