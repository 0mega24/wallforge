// Package render draws a wallpaper as an SVG document.
package render

import (
	"encoding/xml"
	"fmt"
	"hash/fnv"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/0mega24/wallforge/internal/palette"
)

// featherMark is where the feather filter attribute goes in a shape tag.
const featherMark = "@F@"

// rng is a seeded random source with the helpers that the styles use.
type rng struct{ *rand.Rand }

func newRNG(seed string) rng {
	h := fnv.New64a()
	h.Write([]byte(seed))
	s := h.Sum64()
	return rng{rand.New(rand.NewPCG(s, s^0x9e3779b97f4a7c15))}
}

func (r rng) uniform(a, b float64) float64 { return a + (b-a)*r.Float64() }

// between returns an int in [a, b], both ends included.
func (r rng) between(a, b int) int { return a + r.IntN(b-a+1) }

func pick[T any](r rng, xs ...T) T { return xs[r.IntN(len(xs))] }

// num is the short number format for SVG: one decimal, no ".0".
func num(v float64) string {
	return strings.TrimSuffix(strconv.FormatFloat(v, 'f', 1, 64), ".0")
}

type point struct{ x, y float64 }

// smoothPath is a Catmull-Rom spline through pts, written as cubic Bezier segments.
func smoothPath(pts []point, closed bool) string {
	cnt := len(pts)
	at := func(i int) point {
		if closed {
			return pts[(i%cnt+cnt)%cnt]
		}
		return pts[min(cnt-1, max(0, i))]
	}
	var b strings.Builder
	fmt.Fprintf(&b, "M%s,%s", num(pts[0].x), num(pts[0].y))
	segs := cnt - 1
	if closed {
		segs = cnt
	}
	for i := range segs {
		p0, p1, p2, p3 := at(i-1), at(i), at(i+1), at(i+2)
		fmt.Fprintf(&b, "C%s,%s %s,%s %s,%s",
			num(p1.x+(p2.x-p0.x)/6), num(p1.y+(p2.y-p0.y)/6),
			num(p2.x-(p3.x-p1.x)/6), num(p2.y-(p3.y-p1.y)/6),
			num(p2.x), num(p2.y))
	}
	if closed {
		b.WriteString("Z")
	}
	return b.String()
}

func linePath(pts []point) string {
	parts := make([]string, len(pts))
	for i, p := range pts {
		parts[i] = num(p.x) + "," + num(p.y)
	}
	return "M" + strings.Join(parts, " L")
}

func rect(w, h float64, fill string) string {
	return fmt.Sprintf(`<rect width="%s" height="%s" fill="%s"/>`, num(w), num(h), fill)
}

func blobPoints(r rng, cx, cy, rad, lo, hi float64) []point {
	k := r.between(6, 9)
	off := r.uniform(0, 2*math.Pi)
	pts := make([]point, k)
	for j := range pts {
		f := r.uniform(lo, hi)
		a := off + 2*math.Pi*float64(j)/float64(k)
		pts[j] = point{cx + rad*f*math.Cos(a), cy + rad*f*math.Sin(a)}
	}
	return pts
}

// polyD is a regular polygon (or a star if inner > 0) as a path.
func polyD(k int, rotDeg, inner, rad float64) string {
	steps := k
	if inner > 0 {
		steps = 2 * k
	}
	pts := make([]string, steps)
	for j := range pts {
		a := rotDeg*math.Pi/180 + 2*math.Pi*float64(j)/float64(steps)
		r := rad
		if inner > 0 && j%2 == 1 {
			r = rad * inner
		}
		pts[j] = num(r*math.Cos(a)) + "," + num(r*math.Sin(a))
	}
	return "M" + strings.Join(pts, " L") + "Z"
}

const circleD = "M-1000,0A1000,1000 0 1 0 1000,0A1000,1000 0 1 0 -1000,0Z"

// placed puts a radius-1000 path at (cx, cy). The <g> holds the feather filter
// because a filter on a scaled element would also scale the blur.
func placed(d string, cx, cy, radius float64, fill string, rot float64, extra string) string {
	return fmt.Sprintf(`<g%s><path transform="translate(%s %s) rotate(%s) scale(%.4f)" d="%s" fill="%s"%s/></g>`,
		featherMark, num(cx), num(cy), num(rot), radius/1000, d, fill, extra)
}

func escapeXML(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s)) // a strings.Builder never fails
	return b.String()
}

// stops writes steps+1 gradient stops along the palette from colour lo. More stops keep
// the OKLab mix in sRGB renderers.
func stops(pal palette.Palette, steps, lo int) string {
	s := ""
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		s += fmt.Sprintf(`<stop offset="%s%%" stop-color="%s"/>`, num(100*t), pal.Sample(t, 0, lo))
	}
	return s
}

// Options are the drawing options. Pointers mark values that have no default.
type Options struct {
	Feather, Blur, Vignette, Grain float64
	VignetteColor                  string
	Layers, Density, Nest          int
	Angle, Horizon                 *float64
	Dir, Shape, Fill, Place        string
	ShapeSize, PlaceX, PlaceY      float64
}

// DefaultOptions are the options when the user gives none.
func DefaultOptions() Options {
	return Options{
		VignetteColor: "#000000", Density: -1, Dir: "bottom", Shape: "random",
		Fill: "gradient", Place: "center",
	}
}

// Crop is one monitor's area in the full picture. X, Y, W and H are in picture units;
// OutW and OutH are the pixel size of the monitor file (0: the same as W and H). They differ
// when monitors have different DPI, and then the renderer scales the area.
type Crop struct{ X, Y, W, H, OutW, OutH int }

// Out is the pixel size of the monitor file.
func (c Crop) Out() (int, int) {
	if c.OutW == 0 || c.OutH == 0 {
		return c.W, c.H
	}
	return c.OutW, c.OutH
}

// Build returns the style used, the SVG text and pad. With blur or feather, the
// picture is drawn on a canvas that is larger by pad on each side, and the viewBox
// shows only the middle, so soft edges do not fade at the borders. full=true gives
// the full larger canvas (rsvg-convert cuts filter input at the visible area).
// c != nil shows only that part of the picture (one monitor).
func Build(style string, w, h int, pal palette.Palette, seed string, o *Options, c *Crop, full bool) (string, string, int) {
	r := newRNG(seed + "/" + style)
	if style == "random" {
		style = styles[r.IntN(len(styles))].name
	}
	m := float64(min(w, h))
	blur := m * o.Blur / 100
	feather := m * o.Feather / 100
	pad := int(math.Ceil(3.5 * (blur + feather)))
	W, H := w+2*pad, h+2*pad
	body := strings.Join(styleFunc(style)(float64(W), float64(H), pal, r, o), "\n")
	var defs, top []string

	if feather > 0 && strings.Contains(body, featherMark) {
		fp, big := feather*4, float64(max(W, H))
		defs = append(defs, fmt.Sprintf(`<filter id="fe" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse" x="%s" y="%s" width="%s" height="%s"><feGaussianBlur stdDeviation="%s"/></filter>`,
			num(-fp), num(-fp), num(big+2*fp), num(big+2*fp), num(feather)))
		body = strings.ReplaceAll(body, featherMark, ` filter="url(#fe)"`)
	} else {
		body = strings.ReplaceAll(body, featherMark, "")
	}

	if blur > 0 {
		defs = append(defs, fmt.Sprintf(`<filter id="bl" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse" x="0" y="0" width="%d" height="%d"><feGaussianBlur stdDeviation="%s"/></filter>`,
			W, H, num(blur)))
		body = "<g filter=\"url(#bl)\">\n" + body + "\n</g>"
	}

	if o.Vignette > 0 {
		var stops strings.Builder
		for _, s := range [][2]float64{{0, 0}, {45, 0}, {65, 0.12}, {82, 0.45}, {100, 1}} {
			fmt.Fprintf(&stops, `<stop offset="%g%%" stop-color="%s" stop-opacity="%.3f"/>`, s[0], o.VignetteColor, s[1]*o.Vignette)
		}
		defs = append(defs, `<radialGradient id="vg" cx="0.5" cy="0.5" r="0.75">`+stops.String()+`</radialGradient>`)
		top = append(top, fmt.Sprintf(`<rect x="%d" y="%d" width="%d" height="%d" fill="url(#vg)"/>`, pad, pad, w, h))
	}

	if o.Grain > 0 {
		defs = append(defs, fmt.Sprintf(`<filter id="gr" color-interpolation-filters="sRGB" x="0" y="0" width="100%%" height="100%%"><feTurbulence type="fractalNoise" baseFrequency="0.8" numOctaves="2" seed="%d"/><feColorMatrix type="matrix" values="1 0 0 0 0  1 0 0 0 0  1 0 0 0 0  0 0 0 0 %.3f"/></filter>`,
			r.IntN(9999), o.Grain))
		top = append(top, fmt.Sprintf(`<rect x="%d" y="%d" width="%d" height="%d" filter="url(#gr)" style="mix-blend-mode:overlay"/>`, pad, pad, w, h))
	}

	view := Crop{W: w, H: h}
	if c != nil {
		view = *c
	}
	outW, outH := view.Out()
	box := [6]int{outW, outH, pad + view.X, pad + view.Y, view.W, view.H}
	if full {
		box = [6]int{W, H, 0, 0, W, H}
	}
	parts := []string{
		fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="%d %d %d %d">`,
			box[0], box[1], box[2], box[3], box[4], box[5]),
		"<desc>wallforge style=" + style + " seed=" + escapeXML(seed) + "</desc>",
	}
	if len(defs) > 0 {
		parts = append(parts, "<defs>"+strings.Join(defs, "")+"</defs>")
	}
	parts = append(parts, body)
	parts = append(parts, top...)
	parts = append(parts, "</svg>\n")
	return style, strings.Join(parts, "\n"), pad
}
