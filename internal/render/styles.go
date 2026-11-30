package render

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/0mega24/wallforge/internal/palette"
)

// A style draws on a w×h canvas and returns SVG elements. Put featherMark in a shape
// tag where the feather filter can go.
type styleFn func(w, h float64, pal palette.Palette, r rng, o *Options) []string

var styles = []struct {
	name string
	fn   styleFn
}{
	{"waves", styleWaves},
	{"peaks", stylePeaks},
	{"lowpoly", styleLowpoly},
	{"blobs", styleBlobs},
	{"dots", styleDots},
	{"mesh", styleMesh},
	{"rings", styleRings},
	{"contours", styleContours},
	{"rays", styleRays},
	{"stripes", styleStripes},
	{"tiles", styleTiles},
	{"gradient", styleGradient},
	{"scene", styleScene},
	{"shape", styleShape},
}

// StyleNames lists the styles in a fixed order.
func StyleNames() []string {
	names := make([]string, len(styles))
	for i, s := range styles {
		names[i] = s.name
	}
	return names
}

// ShapeNames lists the shapes of the "shape" style.
func ShapeNames() []string { return slices.Clone(shapes) }

func styleFunc(name string) styleFn {
	for _, s := range styles {
		if s.name == name {
			return s.fn
		}
	}
	panic("unknown style " + name) // names are checked when the options are parsed
}

// orDefault gives v, or def when v is not set (zero or less).
func orDefault(v, def int) int {
	if v > 0 {
		return v
	}
	return def
}

func layers(w, h float64, pal palette.Palette, r rng, o *Options, smooth bool) []string {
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
		out = append(out, fmt.Sprintf(`<g transform="matrix(1 0 0 -1 0 %s)">`, num(h)))
	case "left":
		out = append(out, fmt.Sprintf(`<g transform="matrix(0 1 -1 0 %s 0)">`, num(w)))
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
			featherMark, d, num(lw), num(lh*1.5), num(lh*1.5), cols[i]))
	}
	return append(out, "</g>")
}

func styleWaves(w, h float64, pal palette.Palette, r rng, o *Options) []string {
	return layers(w, h, pal, r, o, true)
}

func stylePeaks(w, h float64, pal palette.Palette, r rng, o *Options) []string {
	return layers(w, h, pal, r, o, false)
}

func styleLowpoly(w, h float64, pal palette.Palette, r rng, o *Options) []string {
	cell := max(w, h) / float64(orDefault(o.Density, r.between(9, 20)))
	cols, rows := int(math.Ceil(w/cell))+2, int(math.Ceil(h/cell))+2
	grid := make([][]point, rows+1)
	for y := range grid {
		grid[y] = make([]point, cols+1)
		for x := range grid[y] {
			grid[y][x] = point{
				float64(x-1)*cell + r.uniform(-0.35, 0.35)*cell,
				float64(y-1)*cell + r.uniform(-0.35, 0.35)*cell,
			}
		}
	}
	ang := r.uniform(0, 2*math.Pi) // always drawn, so the layout stays the same for a seed
	if o.Angle != nil {
		ang = *o.Angle * math.Pi / 180
	}
	ux, uy := math.Cos(ang), math.Sin(ang)
	span := math.Abs(ux)*w + math.Abs(uy)*h
	out := []string{`<g stroke-width="1" stroke-linejoin="round">`}
	for y := range rows {
		for x := range cols {
			a, b := grid[y][x], grid[y][x+1]
			d, e := grid[y+1][x], grid[y+1][x+1]
			tris := [2][3]point{{a, b, e}, {a, e, d}}
			if r.Float64() >= 0.5 {
				tris = [2][3]point{{a, b, d}, {b, e, d}}
			}
			for _, tri := range tris {
				cx := (tri[0].x+tri[1].x+tri[2].x)/3 - w/2
				cy := (tri[0].y+tri[1].y+tri[2].y)/3 - h/2
				col := pal.Sample(0.5+(cx*ux+cy*uy)/span, r.uniform(-0.035, 0.035), 0)
				pts := strings.TrimPrefix(strings.ReplaceAll(linePath(tri[:]), " L", " "), "M")
				// A stroke in the fill colour hides hairline gaps between triangles.
				out = append(out, fmt.Sprintf(`<polygon points="%s" fill="%s" stroke="%s"/>`, pts, col, col))
			}
		}
	}
	return append(out, "</g>")
}

func styleBlobs(w, h float64, pal palette.Palette, r rng, o *Options) []string {
	count := orDefault(o.Density, r.between(5, max(7, 3*(len(pal)-1))))
	m := min(w, h)
	type blob struct {
		rad  float64
		d    string
		fill string
	}
	blobs := make([]blob, count)
	for i := range blobs {
		rad := m * r.uniform(0.08, 0.36)
		pts := blobPoints(r, r.uniform(0, w), r.uniform(0, h), rad, 0.72, 1.18)
		blobs[i] = blob{rad, smoothPath(pts, true), pal.FG(i)}
	}
	slices.SortStableFunc(blobs, func(a, b blob) int { return cmp.Compare(b.rad, a.rad) }) // large first
	out := []string{rect(w, h, pal.Hex(0))}
	for _, b := range blobs {
		out = append(out, fmt.Sprintf(`<path%s d="%s" fill="%s"/>`, featherMark, b.d, b.fill))
	}
	return out
}

func styleDots(w, h float64, pal palette.Palette, r rng, o *Options) []string {
	m := min(w, h)
	out := []string{rect(w, h, pal.Hex(0)), "<g" + featherMark + ">"}
	for range orDefault(o.Density, r.between(40, 140)) {
		rad := m * pick(r, 0.006, 0.01, 0.016, 0.025, 0.04, 0.07)
		out = append(out, fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s" fill="%s"/>`,
			num(r.uniform(0, w)), num(r.uniform(0, h)), num(rad), pal.FG(r.IntN(99))))
	}
	return append(out, "</g>")
}

// styleMesh draws large colour areas with a strong blur (mesh-gradient look).
func styleMesh(w, h float64, pal palette.Palette, r rng, o *Options) []string {
	m := min(w, h)
	sd := m * 0.11
	pad := sd * 4
	out := []string{
		rect(w, h, pal.Hex(0)),
		fmt.Sprintf(`<filter id="mesh" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse" x="%s" y="%s" width="%s" height="%s"><feGaussianBlur stdDeviation="%s"/></filter>`,
			num(-pad), num(-pad), num(w+2*pad), num(h+2*pad), num(sd)),
		`<g filter="url(#mesh)">`,
	}
	for i := range orDefault(o.Density, r.between(6, 11)) {
		out = append(out, fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s" fill="%s"/>`,
			num(r.uniform(0, w)), num(r.uniform(0, h)), num(m*r.uniform(0.18, 0.42)), pal.FG(i)))
	}
	return append(out, "</g>")
}

// farCorner is the distance from (cx, cy) to the farthest corner.
func farCorner(w, h, cx, cy float64) float64 {
	return max(math.Hypot(cx, cy), math.Hypot(w-cx, cy), math.Hypot(cx, h-cy), math.Hypot(w-cx, h-cy))
}

func styleRings(w, h float64, pal palette.Palette, r rng, o *Options) []string {
	cx, cy := w*r.uniform(0.1, 0.9), h*r.uniform(0.1, 0.9)
	far := farCorner(w, h, cx, cy)
	count := orDefault(o.Layers, r.between(max(5, len(pal)), max(10, 3*len(pal))))
	out := []string{rect(w, h, pal.Hex(count-1))}
	for i := count - 1; i > 0; i-- {
		out = append(out, fmt.Sprintf(`<circle%s cx="%s" cy="%s" r="%s" fill="%s"/>`,
			featherMark, num(cx), num(cy), num(far*float64(i)/float64(count)), pal.Hex(i-1)))
	}
	return out
}

// styleContours draws one irregular shape, repeated at smaller sizes (map contour look).
func styleContours(w, h float64, pal palette.Palette, r rng, o *Options) []string {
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

func styleRays(w, h float64, pal palette.Palette, r rng, o *Options) []string {
	cx := w * r.uniform(0, 1)
	cy := h * pick(r, r.uniform(0.3, 0.7), 1.05)
	far := 2 * math.Hypot(w, h)
	count := orDefault(o.Layers, 2*r.between(max(4, len(pal)), max(14, len(pal))))
	off := r.uniform(0, 2*math.Pi)
	out := []string{rect(w, h, pal.Hex(0))}
	for i := range count {
		a0 := off + 2*math.Pi*float64(i)/float64(count)
		a1 := off + 2*math.Pi*float64(i+1)/float64(count) + 0.004 // overlap prevents seams
		out = append(out, fmt.Sprintf(`<path%s d="M%s,%s L%s,%s L%s,%s Z" fill="%s"/>`, featherMark,
			num(cx), num(cy), num(cx+far*math.Cos(a0)), num(cy+far*math.Sin(a0)),
			num(cx+far*math.Cos(a1)), num(cy+far*math.Sin(a1)), pal.Hex(i)))
	}
	return out
}

func styleStripes(w, h float64, pal palette.Palette, r rng, o *Options) []string {
	ang := pick(r, -60.0, -45, -30, 0, 30, 45, 60, 90)
	if o.Angle != nil {
		ang = *o.Angle
	}
	diag := math.Hypot(w, h)
	x, xEnd, y0 := (w-diag)/2, (w+diag)/2, (h-diag)/2
	tf := fmt.Sprintf(`transform="rotate(%s %s %s)"`, num(ang), num(w/2), num(h/2))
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
			featherMark, tf, num(x), num(y0), num(bw+1), num(diag), pal.Hex(i)))
		x += bw
	}
	return out
}

// styleTiles draws a grid of squares, each with a simple geometric shape.
func styleTiles(w, h float64, pal palette.Palette, r rng, o *Options) []string {
	c := min(w, h) / float64(orDefault(o.Density, r.between(4, 8)))
	cols, rows := int(math.Ceil(w/c)), int(math.Ceil(h/c))
	ox, oy := (w-float64(cols)*c)/2, (h-float64(rows)*c)/2
	nc, half := num(c), num(c/2)
	var out []string
	for y := range rows {
		for x := range cols {
			a := r.IntN(len(pal))
			b := (a + 1 + r.IntN(len(pal)-1)) % len(pal)
			g := fmt.Sprintf(`<rect width="%s" height="%s" fill="%s"/>`, num(c+0.5), num(c+0.5), pal.Hex(a))
			fb := fmt.Sprintf(`fill="%s"`, pal.Hex(b))
			switch pick(r, "quarter", "quarter", "circle", "half", "tri", "none") {
			case "quarter":
				g += fmt.Sprintf(`<path d="M0,0 L%s,0 A%s,%s 0 0 1 0,%s Z" %s/>`, nc, nc, nc, nc, fb)
			case "circle":
				g += fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s" %s/>`, half, half, num(c*0.36), fb)
			case "half":
				g += fmt.Sprintf(`<path d="M0,0 A%s,%s 0 0 0 %s,0 Z" %s/>`, half, half, nc, fb)
			case "tri":
				g += fmt.Sprintf(`<path d="M0,0 L%s,0 L0,%s Z" %s/>`, nc, nc, fb)
			}
			rot := pick(r, 0, 90, 180, 270)
			out = append(out, fmt.Sprintf(`<g transform="translate(%s %s) rotate(%d %s %s)">%s</g>`,
				num(ox+float64(x)*c), num(oy+float64(y)*c), rot, half, half, g))
		}
	}
	return out
}

func styleGradient(w, h float64, pal palette.Palette, r rng, o *Options) []string {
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

// styleScene draws a sky gradient, a sun or moon, and layers that get darker to the
// front. Best with colours in dark-to-light order (use --sort).
func styleScene(w, h float64, pal palette.Palette, r rng, o *Options) []string {
	smooth := r.Float64() < 0.5
	horizon := h * r.uniform(0.50, 0.66)
	if o.Horizon != nil {
		horizon = h * *o.Horizon / 100
	}
	out := []string{
		fmt.Sprintf(`<defs><linearGradient id="sky" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="0" y2="%s">%s</linearGradient></defs>`,
			num(horizon*1.08), stops(pal, 4*(len(pal)-1), 0)),
		rect(w, h, "url(#sky)"),
	}
	m := min(w, h)
	stars := o.Density
	if stars < 0 {
		stars = r.between(0, 60)
	}
	for range stars {
		out = append(out, fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s" fill="%s" opacity="%.2f"/>`,
			num(r.uniform(0, w)), num(r.uniform(0, horizon*0.6)), num(m*r.uniform(0.0008, 0.0022)),
			pal.Sample(1, 0.1, 0), r.uniform(0.3, 0.9)))
	}
	out = append(out, fmt.Sprintf(`<circle%s cx="%s" cy="%s" r="%s" fill="%s"/>`, featherMark,
		num(w*r.uniform(0.2, 0.8)), num(horizon-m*r.uniform(-0.04, 0.22)),
		num(m*r.uniform(0.06, 0.13)), pal.Sample(1, 0.06, 0)))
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
			featherMark, d, num(w), num(h*1.5), num(h*1.5), col))
	}
	return out
}

var shapes = []string{"circle", "ring", "blob", "triangle", "square", "diamond", "hexagon",
	"star", "moon", "arch", "sunrise"}

// styleShape draws one shape on a plain background.
func styleShape(w, h float64, pal palette.Palette, r rng, o *Options) []string {
	kind := o.Shape
	if kind == "random" {
		kind = shapes[r.IntN(len(shapes))]
	}
	m := min(w, h)
	size := o.ShapeSize
	if size <= 0 {
		size = 50
	}
	radius := m * size / 200
	var cx, cy float64
	switch o.Place {
	case "random":
		cx, cy = w*r.uniform(0.2, 0.8), h*r.uniform(0.25, 0.75)
	case "center":
		cx, cy = w/2, h/2
	default:
		cx, cy = w*o.PlaceX/100, h*o.PlaceY/100
	}
	rot, extra := 0.0, ""
	var d string
	switch kind {
	case "circle":
		d = circleD
	case "ring":
		d = circleD + polyD(48, -90, 0, 640)
		extra = ` fill-rule="evenodd"`
	case "blob":
		d = smoothPath(blobPoints(r, 0, 0, 1000, 0.72, 1.18), true)
	case "triangle":
		d, cy = polyD(3, -90, 0, 1000), cy+radius*0.2
	case "square":
		d = polyD(4, -45, 0, 1000)
	case "diamond":
		d = "M0,-1000 L620,0 L0,1000 L-620,0Z"
	case "hexagon":
		d = polyD(6, 0, 0, 1000)
	case "star":
		d = polyD(5, -90, 0.45, 1000)
	case "moon":
		d, rot = "M0,-1000A1000,1000 0 0 0 0,1000A1350,1350 0 0 1 0,-1000Z", -30
		cx += radius * 0.3
	case "arch":
		d = "M-600,950 L-600,-350 A600,600 0 0 1 600,-350 L600,950Z"
	default: // sunrise: a disc that comes up from the bottom edge
		d, cy = circleD, h+radius*0.15
		if o.Place == "center" {
			cx = w / 2
		}
	}
	nest := max(1, o.Nest)
	out := []string{rect(w, h, pal.Hex(0))}
	if nest > 1 || len(pal) <= 2 {
		for i := range nest {
			out = append(out, placed(d, cx, cy, radius*(1-float64(i)/float64(nest)), pal.FG(i), rot, extra))
		}
		return out
	}
	// One shape, filled with a gradient through the other colours.
	ang := 90.0
	if o.Angle != nil {
		ang = *o.Angle
	}
	dx, dy := math.Cos(ang*math.Pi/180)/2, math.Sin(ang*math.Pi/180)/2
	var gs string
	if o.Fill == "bands" { // equal bands with hard edges (flag look)
		k := len(pal) - 1
		for i := range k {
			c := pal.FG(i)
			gs += fmt.Sprintf(`<stop offset="%.2f%%" stop-color="%s"/><stop offset="%.2f%%" stop-color="%s"/>`,
				100*float64(i)/float64(k), c, 100*float64(i+1)/float64(k), c)
		}
	} else {
		gs = stops(pal, 4*(len(pal)-2), 1)
	}
	x1, y1, x2, y2 := 0.5-dx, 0.5-dy, 0.5+dx, 0.5+dy
	if kind == "sunrise" { // only the top part of the disc is in view
		x1, y1, x2, y2 = 0.5, 0, 0.5, 0.425
	}
	out = append(out, fmt.Sprintf(`<defs><linearGradient id="sg" x1="%.3f" y1="%.3f" x2="%.3f" y2="%.3f">%s</linearGradient></defs>`,
		x1, y1, x2, y2, gs))
	return append(out, placed(d, cx, cy, radius, "url(#sg)", rot, extra))
}
