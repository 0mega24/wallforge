package style

import (
	"fmt"
	"math"

	"github.com/0mega24/wallforge/internal/palette"
)

// farCorner is the distance from (cx, cy) to the farthest corner.
func farCorner(w, h, cx, cy float64) float64 {
	return max(math.Hypot(cx, cy), math.Hypot(w-cx, cy), math.Hypot(cx, h-cy), math.Hypot(w-cx, h-cy))
}

func styleRings(w, h float64, pal palette.Palette, r Rand, o *Options) []string {
	cx, cy := w*r.uniform(0.1, 0.9), h*r.uniform(0.1, 0.9)
	far := farCorner(w, h, cx, cy)
	count := orDefault(o.Layers, r.between(max(5, len(pal)), max(10, 3*len(pal))))
	out := []string{rect(w, h, pal.Hex(count-1))}
	for i := count - 1; i > 0; i-- {
		out = append(out, fmt.Sprintf(`<circle%s cx="%s" cy="%s" r="%s" fill="%s"/>`,
			FeatherMark, Num(cx), Num(cy), Num(far*float64(i)/float64(count)), pal.Hex(i-1)))
	}
	return out
}

// styleContours draws one irregular shape, repeated at smaller sizes (map contour look).
func styleContours(w, h float64, pal palette.Palette, r Rand, o *Options) []string {
	cx, cy := w*r.uniform(0.2, 0.8), h*r.uniform(0.2, 0.8)
	far := farCorner(w, h, cx, cy)
	d := smoothPath(blobPoints(r, 0, 0, 1000, 0.8, 1.2), true)
	count := orDefault(o.Layers, r.between(max(6, len(pal)), max(12, 3*len(pal))))
	out := []string{rect(w, h, pal.Hex(count))}
	for i := count; i > 0; i-- {
		out = append(out, placed(d, cx, cy, far*1.3*float64(i)/float64(count), pal.Hex(i-1), 0, ""))
	}
	return out
}

func styleRays(w, h float64, pal palette.Palette, r Rand, o *Options) []string {
	cx := w * r.uniform(0, 1)
	cy := h * pick(r, r.uniform(0.3, 0.7), 1.05)
	far := 2 * math.Hypot(w, h)
	count := orDefault(o.Layers, 2*r.between(max(4, len(pal)), max(14, len(pal))))
	off := r.uniform(0, 2*math.Pi)
	out := []string{rect(w, h, pal.Hex(0))}
	for i := range count {
		a0 := off + 2*math.Pi*float64(i)/float64(count)
		a1 := off + 2*math.Pi*float64(i+1)/float64(count) + 0.004 // overlap prevents seams
		out = append(out, fmt.Sprintf(`<path%s d="M%s,%s L%s,%s L%s,%s Z" fill="%s"/>`, FeatherMark,
			Num(cx), Num(cy), Num(cx+far*math.Cos(a0)), Num(cy+far*math.Sin(a0)),
			Num(cx+far*math.Cos(a1)), Num(cy+far*math.Sin(a1)), pal.Hex(i)))
	}
	return out
}
