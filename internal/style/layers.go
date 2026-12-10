package style

import (
	"fmt"
	"math"

	"github.com/0mega24/wallforge/internal/palette"
)

func layers(w, h float64, pal palette.Palette, r Rand, o *Options, smooth bool) []string {
	side := o.Dir
	if side == "random" {
		side = pick(r, "bottom", "bottom", "top", "left", "right")
	}
	lw, lh := w, h
	if side == "left" || side == "right" {
		lw, lh = h, w
	}
	count := orDefault(o.Layers, max(3, len(pal)-1))
	cols := pal.Spread(count + 1)
	segs := r.between(10, 22)
	if smooth {
		segs = r.between(4, 9)
	}
	amp := lh * r.uniform(0.04, 0.11)
	start, tilt := r.uniform(0.10, 0.30), r.uniform(-0.12, 0.12)*lh
	out := []string{rect(w, h, cols[0])}
	switch side {
	case "top":
		out = append(out, fmt.Sprintf(`<g transform="matrix(1 0 0 -1 0 %s)">`, Num(h)))
	case "left":
		out = append(out, fmt.Sprintf(`<g transform="matrix(0 1 -1 0 %s 0)">`, Num(w)))
	case "right":
		out = append(out, `<g transform="matrix(0 1 1 0 0 0)">`)
	default:
		out = append(out, "<g>")
	}
	for i := 1; i <= count; i++ {
		base := lh * (start + (0.92-start)*float64(i)/float64(count+1))
		pts := make([]point, segs+1)
		for k := range pts {
			f := float64(k) / float64(segs)
			pts[k] = point{lw * f, base + tilt*(f-0.5) + r.uniform(-amp, amp)}
		}
		d := linePath(pts)
		if smooth {
			d = smoothPath(pts, false)
		}
		out = append(out, fmt.Sprintf(`<path%s d="%s L%s,%s L0,%s Z" fill="%s"/>`,
			FeatherMark, d, Num(lw), Num(lh*1.5), Num(lh*1.5), cols[i]))
	}
	return append(out, "</g>")
}

func styleWaves(w, h float64, pal palette.Palette, r Rand, o *Options) []string {
	return layers(w, h, pal, r, o, true)
}

func stylePeaks(w, h float64, pal palette.Palette, r Rand, o *Options) []string {
	return layers(w, h, pal, r, o, false)
}

// styleScene draws a sky gradient, a sun or moon, and layers that get darker to the
// front. Best with colours in dark-to-light order (use --sort).
func styleScene(w, h float64, pal palette.Palette, r Rand, o *Options) []string {
	smooth := r.Float64() < 0.5
	horizon := h * r.uniform(0.50, 0.66)
	if o.Horizon != nil {
		horizon = h * *o.Horizon / 100
	}
	out := []string{
		fmt.Sprintf(`<defs><linearGradient id="sky" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="0" y2="%s">%s</linearGradient></defs>`,
			Num(horizon*1.08), stops(pal, 4*(len(pal)-1), 0)),
		rect(w, h, "url(#sky)"),
	}
	m := min(w, h)
	stars := o.Density
	if stars < 0 {
		stars = r.between(0, 60)
	}
	for range stars {
		out = append(out, fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s" fill="%s" opacity="%.2f"/>`,
			Num(r.uniform(0, w)), Num(r.uniform(0, horizon*0.6)), Num(m*r.uniform(0.0008, 0.0022)),
			pal.Sample(1, 0.1, 0), r.uniform(0.3, 0.9)))
	}
	out = append(out, fmt.Sprintf(`<circle%s cx="%s" cy="%s" r="%s" fill="%s"/>`, FeatherMark,
		Num(w*r.uniform(0.2, 0.8)), Num(horizon-m*r.uniform(-0.04, 0.22)),
		Num(m*r.uniform(0.06, 0.13)), pal.Sample(1, 0.06, 0)))
	count := orDefault(o.Layers, r.between(4, 6))
	segs := r.between(14, 26)
	if smooth {
		segs = r.between(5, 9)
	}
	for i := range count {
		f := float64(i) / float64(max(1, count-1)) // 0 = far, 1 = near
		base := horizon + (h-horizon)*0.85*f
		amp := h * (0.03 + 0.05*f)
		if !smooth {
			amp *= 1.5
		}
		pts := make([]point, segs+1)
		for k := range pts {
			pts[k] = point{w * float64(k) / float64(segs), base + r.uniform(-amp, amp)}
		}
		d := linePath(pts)
		if smooth {
			d = smoothPath(pts, false)
		}
		col := pal.Sample(0.62*math.Pow(1-f, 1.3), -0.03*f, 0)
		out = append(out, fmt.Sprintf(`<path%s d="%s L%s,%s L0,%s Z" fill="%s"/>`,
			FeatherMark, d, Num(w), Num(h*1.5), Num(h*1.5), col))
	}
	return out
}
