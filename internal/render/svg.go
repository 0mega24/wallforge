// Package render draws a wallpaper as an SVG document.
package render

import (
	"encoding/xml"
	"fmt"
	"math"
	"strings"

	"github.com/0mega24/wallforge/internal/palette"
	"github.com/0mega24/wallforge/internal/style"
)

func escapeXML(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s)) // a strings.Builder never fails
	return b.String()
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
func Build(name string, w, h int, pal palette.Palette, seed string, o *style.Options, c *Crop, full bool) (string, string, int) {
	r := style.NewRand(seed + "/" + name)
	if name == "random" {
		names := style.Names()
		name = names[r.IntN(len(names))]
	}
	m := float64(min(w, h))
	blur := m * o.Blur / 100
	feather := m * o.Feather / 100
	pad := int(math.Ceil(3.5 * (blur + feather)))
	W, H := w+2*pad, h+2*pad
	body := strings.Join(style.Get(name)(float64(W), float64(H), pal, r, o), "\n")
	var defs, top []string

	if feather > 0 && strings.Contains(body, style.FeatherMark) {
		fp, big := feather*4, float64(max(W, H))
		defs = append(defs, fmt.Sprintf(`<filter id="fe" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse" x="%s" y="%s" width="%s" height="%s"><feGaussianBlur stdDeviation="%s"/></filter>`,
			style.Num(-fp), style.Num(-fp), style.Num(big+2*fp), style.Num(big+2*fp), style.Num(feather)))
		body = strings.ReplaceAll(body, style.FeatherMark, ` filter="url(#fe)"`)
	} else {
		body = strings.ReplaceAll(body, style.FeatherMark, "")
	}

	if blur > 0 {
		defs = append(defs, fmt.Sprintf(`<filter id="bl" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse" x="0" y="0" width="%d" height="%d"><feGaussianBlur stdDeviation="%s"/></filter>`,
			W, H, style.Num(blur)))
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
		"<desc>wallforge style=" + name + " seed=" + escapeXML(seed) + "</desc>",
	}
	if len(defs) > 0 {
		parts = append(parts, "<defs>"+strings.Join(defs, "")+"</defs>")
	}
	parts = append(parts, body)
	parts = append(parts, top...)
	parts = append(parts, "</svg>\n")
	return name, strings.Join(parts, "\n"), pad
}
