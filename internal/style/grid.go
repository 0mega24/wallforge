package style

import (
	"fmt"
	"math"

	"github.com/0mega24/wallforge/internal/palette"
)

// styleTiles draws a grid of squares, each with a simple geometric shape.
func styleTiles(w, h float64, pal palette.Palette, r Rand, o *Options) []string {
	c := min(w, h) / float64(orDefault(o.Density, r.between(4, 8)))
	cols, rows := int(math.Ceil(w/c)), int(math.Ceil(h/c))
	ox, oy := (w-float64(cols)*c)/2, (h-float64(rows)*c)/2
	nc, half := Num(c), Num(c/2)
	var out []string
	for y := range rows {
		for x := range cols {
			a := r.IntN(len(pal))
			b := (a + 1 + r.IntN(len(pal)-1)) % len(pal)
			g := fmt.Sprintf(`<rect width="%s" height="%s" fill="%s"/>`, Num(c+0.5), Num(c+0.5), pal.Hex(a))
			fb := fmt.Sprintf(`fill="%s"`, pal.Hex(b))
			switch pick(r, "quarter", "quarter", "circle", "half", "tri", "none") {
			case "quarter":
				g += fmt.Sprintf(`<path d="M0,0 L%s,0 A%s,%s 0 0 1 0,%s Z" %s/>`, nc, nc, nc, nc, fb)
			case "circle":
				g += fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s" %s/>`, half, half, Num(c*0.36), fb)
			case "half":
				g += fmt.Sprintf(`<path d="M0,0 A%s,%s 0 0 0 %s,0 Z" %s/>`, half, half, nc, fb)
			case "tri":
				g += fmt.Sprintf(`<path d="M0,0 L%s,0 L0,%s Z" %s/>`, nc, nc, fb)
			}
			rot := pick(r, 0, 90, 180, 270)
			out = append(out, fmt.Sprintf(`<g transform="translate(%s %s) rotate(%d %s %s)">%s</g>`,
				Num(ox+float64(x)*c), Num(oy+float64(y)*c), rot, half, half, g))
		}
	}
	return out
}

// styleHalftone draws a grid of dots that grow along a gradient.
func styleHalftone(w, h float64, pal palette.Palette, r Rand, o *Options) []string {
	cell := max(w, h) / float64(orDefault(o.Density, r.between(30, 70)))
	dy := cell * math.Sqrt(3) / 2
	pos := gradPos(w, h, r, o)
	lo := min(1, len(pal)-1)
	out := []string{rect(w, h, pal.Hex(0))}
	circles := o.Shape == "random" || o.Shape == "circle" // circles unless --shape names another shape
	var rot float64
	if !circles {
		var d, extra string
		d, rot, extra = shapeD(o.Shape, r)
		rot += o.Rotate
		out = append(out, fmt.Sprintf(`<defs><path id="dot" d="%s"%s/></defs>`, d, extra))
	}
	out = append(out, "<g"+FeatherMark+">")
	for row := 0; float64(row)*dy < h+cell; row++ {
		for x := float64(row%2) * cell / 2; x < w+cell; x += cell {
			y := float64(row) * dy
			t := min(1, max(0, pos(x, y))) // points past the edge fall outside 0..1
			rad := cell * 0.6 * t          // above 0.5, the largest dots touch
			if rad < cell*0.04 {
				continue
			}
			if circles {
				out = append(out, fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s" fill="%s"/>`,
					Num(x), Num(y), Num(rad), pal.Sample(t, 0, lo)))
			} else {
				out = append(out, fmt.Sprintf(`<use href="#dot" transform="translate(%s %s) rotate(%s) scale(%.4f)" fill="%s"/>`,
					Num(x), Num(y), Num(rot), rad/1000, pal.Sample(t, 0, lo)))
			}
		}
	}
	return append(out, "</g>")
}
