package style

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/0mega24/golor/v2"

	"github.com/0mega24/wallforge/internal/palette"
)

func mustPalette(t *testing.T, hexes ...string) palette.Palette {
	t.Helper()
	cols := make([]golor.Color, len(hexes))
	for i, h := range hexes {
		c, err := palette.ParseHex(h)
		if err != nil {
			t.Fatal(err)
		}
		cols[i] = c
	}
	return palette.New(cols)
}

// draw gives the elements of one style on a 320×180 canvas with seed "1".
func draw(name string, pal palette.Palette, o *Options) string {
	return strings.Join(Get(name)(320, 180, pal, NewRand("1"), o), "\n")
}

// --angle turns the lowpoly gradient but keeps the triangles for the same seed.
func TestLowpolyAngle(t *testing.T) {
	pal := mustPalette(t, "000000", "ffffff")
	draw := func(deg float64) string {
		o := DefaultOptions()
		o.Angle = &deg
		return draw("lowpoly", pal, &o)
	}
	points := regexp.MustCompile(`points="[^"]*"`)
	a, b := draw(0), draw(180)
	if a == b {
		t.Error("--angle 0 and 180 gave the same lowpoly")
	}
	if !slices.Equal(points.FindAllString(a, -1), points.FindAllString(b, -1)) {
		t.Error("--angle changed the triangles")
	}
}

// Each shape name draws its own path.
func TestShapesDiffer(t *testing.T) {
	o := DefaultOptions()
	pal := mustPalette(t, "000", "fff", "f00")
	path := regexp.MustCompile(`<path [^>]*>`)
	seen := map[string]string{}
	for _, s := range ShapeNames() {
		o.Shape = s
		svg := draw("shape", pal, &o)
		d := path.FindString(svg)
		if d == "" {
			t.Errorf("shape %s: no path", s)
		}
		if prev, ok := seen[d]; ok {
			t.Errorf("shape %s draws the same path as %s", s, prev)
		}
		seen[d] = s
	}
}

// Palettes with more colours than the style's usual range must not panic.
func TestManyColours(t *testing.T) {
	hexes := make([]string, 30)
	for i := range hexes {
		hexes[i] = fmt.Sprintf("%02x%02x%02x", i*8, 255-i*8, i*4)
	}
	pal := mustPalette(t, hexes...)
	o := DefaultOptions()
	for _, name := range Names() {
		draw(name, pal, &o)
	}
}

// Voronoi cells cover the canvas with no gap and no overlap.
func TestVoronoiCoversCanvas(t *testing.T) {
	o := DefaultOptions()
	svg := draw("voronoi", mustPalette(t, "000", "fff"), &o)
	sum := 0.0
	for _, m := range regexp.MustCompile(`points="([^"]*)"`).FindAllStringSubmatch(svg, -1) {
		var pts []point
		for _, xy := range strings.Fields(m[1]) {
			var p point
			if _, err := fmt.Sscanf(xy, "%g,%g", &p.x, &p.y); err != nil {
				t.Fatal(err)
			}
			pts = append(pts, p)
		}
		for i, p := range pts { // shoelace formula
			q := pts[(i+1)%len(pts)]
			sum += (p.x*q.y - q.x*p.y) / 2
		}
	}
	if want := 320.0 * 180; math.Abs(math.Abs(sum)-want) > want*0.005 {
		t.Errorf("cell area = %.0f, want %.0f", sum, want)
	}
}

// --shape and --rotate set the halftone dot: every dot is that shape, turned by that angle.
func TestHalftoneShape(t *testing.T) {
	o := DefaultOptions()
	o.Shape, o.Rotate = "square", 45
	svg := draw("halftone", mustPalette(t, "000", "fff"), &o)
	dots, turned := strings.Count(svg, "<use "), strings.Count(svg, "rotate(45)")
	if dots == 0 || dots != turned || strings.Contains(svg, "<circle") {
		t.Errorf("%d dots, %d turned by 45, circles: %v", dots, turned, strings.Contains(svg, "<circle"))
	}
}
