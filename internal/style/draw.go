package style

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/0mega24/wallforge/internal/palette"
)

// Num is the short number format for SVG: one decimal, no ".0".
func Num(v float64) string {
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
	fmt.Fprintf(&b, "M%s,%s", Num(pts[0].x), Num(pts[0].y))
	segs := cnt - 1
	if closed {
		segs = cnt
	}
	for i := range segs {
		p0, p1, p2, p3 := at(i-1), at(i), at(i+1), at(i+2)
		fmt.Fprintf(&b, "C%s,%s %s,%s %s,%s",
			Num(p1.x+(p2.x-p0.x)/6), Num(p1.y+(p2.y-p0.y)/6),
			Num(p2.x-(p3.x-p1.x)/6), Num(p2.y-(p3.y-p1.y)/6),
			Num(p2.x), Num(p2.y))
	}
	if closed {
		b.WriteString("Z")
	}
	return b.String()
}

func linePath(pts []point) string {
	parts := make([]string, len(pts))
	for i, p := range pts {
		parts[i] = Num(p.x) + "," + Num(p.y)
	}
	return "M" + strings.Join(parts, " L")
}

func rect(w, h float64, fill string) string {
	return fmt.Sprintf(`<rect width="%s" height="%s" fill="%s"/>`, Num(w), Num(h), fill)
}

func blobPoints(r Rand, cx, cy, rad, lo, hi float64) []point {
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
		pts[j] = Num(r*math.Cos(a)) + "," + Num(r*math.Sin(a))
	}
	return "M" + strings.Join(pts, " L") + "Z"
}

const circleD = "M-1000,0A1000,1000 0 1 0 1000,0A1000,1000 0 1 0 -1000,0Z"

// placed puts a radius-1000 path at (cx, cy). The <g> holds the feather filter
// because a filter on a scaled element would also scale the blur.
func placed(d string, cx, cy, radius float64, fill string, rot float64, extra string) string {
	return fmt.Sprintf(`<g%s><path transform="translate(%s %s) rotate(%s) scale(%.4f)" d="%s" fill="%s"%s/></g>`,
		FeatherMark, Num(cx), Num(cy), Num(rot), radius/1000, d, fill, extra)
}

// stops writes steps+1 gradient stops along the palette from colour lo. More stops keep
// the OKLab mix in sRGB renderers.
func stops(pal palette.Palette, steps, lo int) string {
	s := ""
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		s += fmt.Sprintf(`<stop offset="%s%%" stop-color="%s"/>`, Num(100*t), pal.Sample(t, 0, lo))
	}
	return s
}

// cellGroup opens a group for polygon cells.
const cellGroup = `<g stroke-width="1" stroke-linejoin="round">`

// polygon is a filled cell. A stroke in the fill colour hides hairline gaps between cells.
func polygon(pts []point, fill string) string {
	parts := make([]string, len(pts))
	for i, p := range pts {
		parts[i] = Num(p.x) + "," + Num(p.y)
	}
	return fmt.Sprintf(`<polygon points="%s" fill="%s" stroke="%s"/>`, strings.Join(parts, " "), fill, fill)
}

// gradPos gives the position (0..1) of a point along the gradient. Linear: along a direction
// across the canvas, --angle or random. Radial: the distance from the centre to the farthest
// corner. The angle is always drawn, so the layout stays the same for a seed.
func gradPos(w, h float64, r Rand, o *Options) func(x, y float64) float64 {
	ang := r.uniform(0, 2*math.Pi)
	if o.Angle != nil {
		ang = *o.Angle * math.Pi / 180
	}
	if o.Gradient == "radial" {
		cx, cy := w*o.CenterX/100, h*o.CenterY/100
		far := farCorner(w, h, cx, cy)
		return func(x, y float64) float64 { return math.Hypot(x-cx, y-cy) / far }
	}
	ux, uy := math.Cos(ang), math.Sin(ang)
	span := math.Abs(ux)*w + math.Abs(uy)*h
	return func(x, y float64) float64 { return 0.5 + ((x-w/2)*ux+(y-h/2)*uy)/span }
}
