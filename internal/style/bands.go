package style

import (
	"fmt"
	"math"

	"github.com/0mega24/wallforge/internal/palette"
)

func styleStripes(w, h float64, pal palette.Palette, r Rand, o *Options) []string {
	ang := pick(r, -60.0, -45, -30, 0, 30, 45, 60, 90)
	if o.Angle != nil {
		ang = *o.Angle
	}
	diag := math.Hypot(w, h)
	x, xEnd, y0 := (w-diag)/2, (w+diag)/2, (h-diag)/2
	tf := fmt.Sprintf(`transform="rotate(%s %s %s)"`, Num(ang), Num(w/2), Num(h/2))
	base := diag / float64(orDefault(o.Layers, r.between(6, max(10, 3*len(pal)))))
	even := r.Float64() < 0.3
	out := []string{rect(w, h, pal.Hex(0))}
	for i := 1; x < xEnd; i++ {
		bw := base
		if !even {
			bw = base * r.uniform(0.4, 1.8)
		}
		// 1 px overlap prevents seams between bands.
		out = append(out, fmt.Sprintf(`<g%s><rect %s x="%s" y="%s" width="%s" height="%s" fill="%s"/></g>`,
			FeatherMark, tf, Num(x), Num(y0), Num(bw+1), Num(diag), pal.Hex(i)))
		x += bw
	}
	return out
}

// styleChevrons draws horizontal zigzag bands.
func styleChevrons(w, h float64, pal palette.Palette, r Rand, o *Options) []string {
	count := orDefault(o.Layers, r.between(6, max(10, 3*len(pal))))
	band := h / float64(count)
	teeth := r.between(4, 10)
	amp := band * r.uniform(0.4, 1.2)
	var out []string
	for i := range count + 1 { // the first band starts above the top edge and covers it
		y := band*float64(i) - amp
		pts := make([]point, 2*teeth+1)
		for k := range pts {
			pts[k] = point{w * float64(k) / float64(2*teeth), y + amp*float64(k%2)}
		}
		out = append(out, fmt.Sprintf(`<path%s d="%s L%s,%s L0,%s Z" fill="%s"/>`,
			FeatherMark, linePath(pts), Num(w), Num(h*1.5), Num(h*1.5), pal.Hex(i)))
	}
	return out
}

func styleGradient(w, h float64, pal palette.Palette, r Rand, o *Options) []string {
	deg := r.uniform(0, 360)
	if o.Angle != nil {
		deg = *o.Angle
	}
	ang := deg * math.Pi / 180
	gs := stops(pal, 4*(len(pal)-1), 0)
	var grad string
	if r.Float64() < 0.35 && o.Angle == nil {
		grad = fmt.Sprintf(`<radialGradient id="g" cx="%.3f" cy="%.3f" r="1">%s</radialGradient>`,
			r.uniform(0.1, 0.9), r.uniform(0.1, 0.9), gs)
	} else {
		dx, dy := math.Cos(ang)/2, math.Sin(ang)/2
		grad = fmt.Sprintf(`<linearGradient id="g" x1="%.3f" y1="%.3f" x2="%.3f" y2="%.3f">%s</linearGradient>`,
			0.5-dx, 0.5-dy, 0.5+dx, 0.5+dy, gs)
	}
	return []string{"<defs>" + grad + "</defs>", rect(w, h, "url(#g)")}
}
