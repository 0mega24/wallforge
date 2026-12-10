package style

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/0mega24/wallforge/internal/palette"
)

func styleBlobs(w, h float64, pal palette.Palette, r Rand, o *Options) []string {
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
		out = append(out, fmt.Sprintf(`<path%s d="%s" fill="%s"/>`, FeatherMark, b.d, b.fill))
	}
	return out
}

func styleDots(w, h float64, pal palette.Palette, r Rand, o *Options) []string {
	m := min(w, h)
	out := []string{rect(w, h, pal.Hex(0)), "<g" + FeatherMark + ">"}
	for range orDefault(o.Density, r.between(40, 140)) {
		rad := m * pick(r, 0.006, 0.01, 0.016, 0.025, 0.04, 0.07)
		out = append(out, fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s" fill="%s"/>`,
			Num(r.uniform(0, w)), Num(r.uniform(0, h)), Num(rad), pal.FG(r.IntN(99))))
	}
	return append(out, "</g>")
}

// styleMesh draws large colour areas with a strong blur (mesh-gradient look).
func styleMesh(w, h float64, pal palette.Palette, r Rand, o *Options) []string {
	m := min(w, h)
	sd := m * 0.11
	pad := sd * 4
	out := []string{
		rect(w, h, pal.Hex(0)),
		fmt.Sprintf(`<filter id="mesh" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse" x="%s" y="%s" width="%s" height="%s"><feGaussianBlur stdDeviation="%s"/></filter>`,
			Num(-pad), Num(-pad), Num(w+2*pad), Num(h+2*pad), Num(sd)),
		`<g filter="url(#mesh)">`,
	}
	for i := range orDefault(o.Density, r.between(6, 11)) {
		out = append(out, fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s" fill="%s"/>`,
			Num(r.uniform(0, w)), Num(r.uniform(0, h)), Num(m*r.uniform(0.18, 0.42)), pal.FG(i)))
	}
	return append(out, "</g>")
}
