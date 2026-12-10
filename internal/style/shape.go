package style

import (
	"fmt"
	"math"

	"github.com/0mega24/wallforge/internal/palette"
)

var shapes = []string{"circle", "ring", "blob", "triangle", "square", "diamond", "hexagon",
	"star", "moon", "arch", "sunrise"}

// styleShape draws one shape on a plain background.
func styleShape(w, h float64, pal palette.Palette, r Rand, o *Options) []string {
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
	d, rot, extra := shapeD(kind, r)
	switch kind {
	case "triangle":
		cy += radius * 0.2
	case "moon":
		cx += radius * 0.3
	case "sunrise": // a disc that comes up from the bottom edge
		cy = h + radius*0.15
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

// shapeD gives the radius-1000 path of a shape, its own rotation and extra path attributes.
func shapeD(kind string, r Rand) (d string, rot float64, extra string) {
	switch kind {
	case "ring":
		return circleD + polyD(48, -90, 0, 640), 0, ` fill-rule="evenodd"`
	case "blob":
		return smoothPath(blobPoints(r, 0, 0, 1000, 0.72, 1.18), true), 0, ""
	case "triangle":
		return polyD(3, -90, 0, 1000), 0, ""
	case "square":
		return polyD(4, -45, 0, 1000), 0, ""
	case "diamond":
		return "M0,-1000 L620,0 L0,1000 L-620,0Z", 0, ""
	case "hexagon":
		return polyD(6, 0, 0, 1000), 0, ""
	case "star":
		return polyD(5, -90, 0.45, 1000), 0, ""
	case "moon":
		return "M0,-1000A1000,1000 0 0 0 0,1000A1350,1350 0 0 1 0,-1000Z", -30, ""
	case "arch":
		return "M-600,950 L-600,-350 A600,600 0 0 1 600,-350 L600,950Z", 0, ""
	default: // circle and sunrise
		return circleD, 0, ""
	}
}
