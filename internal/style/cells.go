package style

import (
	"math"

	"github.com/0mega24/wallforge/internal/palette"
)

func styleLowpoly(w, h float64, pal palette.Palette, r Rand, o *Options) []string {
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
	pos := gradPos(w, h, r, o)
	out := []string{cellGroup}
	for y := range rows {
		for x := range cols {
			a, b := grid[y][x], grid[y][x+1]
			d, e := grid[y+1][x], grid[y+1][x+1]
			tris := [2][3]point{{a, b, e}, {a, e, d}}
			if r.Float64() >= 0.5 {
				tris = [2][3]point{{a, b, d}, {b, e, d}}
			}
			for _, tri := range tris {
				cx := (tri[0].x + tri[1].x + tri[2].x) / 3
				cy := (tri[0].y + tri[1].y + tri[2].y) / 3
				out = append(out, polygon(tri[:], pal.Sample(pos(cx, cy), r.uniform(-0.035, 0.035), 0)))
			}
		}
	}
	return append(out, "</g>")
}

// clipNearer keeps the part of the convex polygon pts that is nearer to a than to b
// (one Sutherland-Hodgman step on the bisector of a and b).
func clipNearer(pts []point, a, b point) []point {
	nx, ny := b.x-a.x, b.y-a.y
	c := (b.x*b.x + b.y*b.y - a.x*a.x - a.y*a.y) / 2
	side := func(p point) float64 { return p.x*nx + p.y*ny - c } // <= 0: nearer to a
	var out []point
	for i, p := range pts {
		q := pts[(i+1)%len(pts)]
		sp, sq := side(p), side(q)
		if sp <= 0 {
			out = append(out, p)
		}
		if (sp <= 0) != (sq <= 0) {
			t := sp / (sp - sq)
			out = append(out, point{p.x + (q.x-p.x)*t, p.y + (q.y-p.y)*t})
		}
	}
	return out
}

// styleVoronoi splits the canvas into the cells of random points, coloured along a gradient.
func styleVoronoi(w, h float64, pal palette.Palette, r Rand, o *Options) []string {
	sites := make([]point, orDefault(o.Density, r.between(30, 90)))
	for i := range sites {
		sites[i] = point{r.uniform(0, w), r.uniform(0, h)}
	}
	pos := gradPos(w, h, r, o)
	out := []string{cellGroup}
	for i, s := range sites {
		cell := []point{{0, 0}, {w, 0}, {w, h}, {0, h}}
		for j, t := range sites {
			if j != i && len(cell) > 0 {
				cell = clipNearer(cell, s, t)
			}
		}
		if len(cell) >= 3 {
			out = append(out, polygon(cell, pal.Sample(pos(s.x, s.y), r.uniform(-0.035, 0.035), 0)))
		}
	}
	return append(out, "</g>")
}

// hexGrid gives the centres of a pointy-top hexagon grid with circumradius rad that covers w×h.
func hexGrid(w, h, rad float64) []point {
	dx, dy := rad*math.Sqrt(3), rad*1.5
	var pts []point
	for row := 0; float64(row-1)*dy < h+rad; row++ {
		off := float64(row%2) * dx / 2
		for x := -dx + off; x < w+dx; x += dx {
			pts = append(pts, point{x, float64(row-1) * dy})
		}
	}
	return pts
}

// hexCorners lists the corners of a pointy-top hexagon from the top, clockwise.
func hexCorners(c point, rad float64) []point {
	pts := make([]point, 6)
	for k := range pts {
		a := -math.Pi/2 + math.Pi/3*float64(k)
		pts[k] = point{c.x + rad*math.Cos(a), c.y + rad*math.Sin(a)}
	}
	return pts
}

// styleHexagons draws a honeycomb coloured along a gradient, with or without gaps.
func styleHexagons(w, h float64, pal palette.Palette, r Rand, o *Options) []string {
	rad := max(w, h) / float64(orDefault(o.Density, r.between(8, 18))) / math.Sqrt(3)
	scale := pick(r, 1, 1, 0.88)
	pos := gradPos(w, h, r, o)
	lo := min(1, len(pal)-1) // colour 0 shows in the gaps
	out := []string{rect(w, h, pal.Hex(0)), cellGroup}
	for _, c := range hexGrid(w, h, rad) {
		out = append(out, polygon(hexCorners(c, rad*scale), pal.Sample(pos(c.x, c.y), r.uniform(-0.035, 0.035), lo)))
	}
	return append(out, "</g>")
}

// styleCubes draws isometric cubes: each hexagon is three faces with a light top and a dark side.
func styleCubes(w, h float64, pal palette.Palette, r Rand, o *Options) []string {
	rad := max(w, h) / float64(orDefault(o.Density, r.between(8, 18))) / math.Sqrt(3)
	pos := gradPos(w, h, r, o)
	out := []string{cellGroup}
	for _, c := range hexGrid(w, h, rad) {
		v := hexCorners(c, rad)
		t, j := pos(c.x, c.y), r.uniform(-0.035, 0.035)
		out = append(out,
			polygon([]point{c, v[5], v[0], v[1]}, pal.Sample(t, j+0.08, 0)),
			polygon([]point{c, v[1], v[2], v[3]}, pal.Sample(t, j-0.08, 0)),
			polygon([]point{c, v[3], v[4], v[5]}, pal.Sample(t, j, 0)))
	}
	return append(out, "</g>")
}
