package render

import (
	"encoding/xml"
	"fmt"
	"io"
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

func checkXML(t *testing.T, name, svg string) {
	t.Helper()
	d := xml.NewDecoder(strings.NewReader(svg))
	for {
		if _, err := d.Token(); err == io.EOF {
			return
		} else if err != nil {
			t.Fatalf("%s: bad XML: %v", name, err)
		}
	}
}

// Every style with every effect gives well-formed SVG, and the same seed gives the same SVG.
func TestStylesWellFormedAndRepeatable(t *testing.T) {
	o := DefaultOptions()
	o.Feather, o.Blur, o.Vignette, o.Grain = 1, 1, 0.5, 0.15
	for _, pal := range []palette.Palette{mustPalette(t, "1e1e2e"), mustPalette(t, "1e1e2e", "f5c2e7"),
		mustPalette(t, "141b3c", "3a2a6b", "7b3f8c", "c9507f", "f2865e", "f8c773")} {
		for _, name := range append(StyleNames(), "random") {
			_, a, pad := Build(name, 320, 180, pal, "7", &o, &Crop{X: 10, Y: 10, W: 100, H: 100}, false)
			_, b, _ := Build(name, 320, 180, pal, "7", &o, &Crop{X: 10, Y: 10, W: 100, H: 100}, false)
			if a != b {
				t.Errorf("%s: same seed gave different SVG", name)
			}
			if pad == 0 || strings.Contains(a, featherMark) {
				t.Errorf("%s: pad = %d or feather mark left in SVG", name, pad)
			}
			checkXML(t, fmt.Sprintf("%s (%d colours)", name, len(pal)), a)
		}
	}
}

// --angle turns the lowpoly gradient but keeps the triangles for the same seed.
func TestLowpolyAngle(t *testing.T) {
	pal := mustPalette(t, "000000", "ffffff")
	draw := func(deg float64) string {
		o := DefaultOptions()
		o.Angle = &deg
		_, svg, _ := Build("lowpoly", 320, 180, pal, "1", &o, nil, false)
		return svg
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
		_, svg, _ := Build("shape", 320, 180, pal, "1", &o, nil, false)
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
	for _, name := range StyleNames() {
		if _, svg, _ := Build(name, 320, 180, pal, "1", &o, nil, false); !strings.Contains(svg, "</svg>") {
			t.Errorf("%s: no SVG end tag", name)
		}
	}
}

// Any seed text gives well-formed SVG.
func TestSeedText(t *testing.T) {
	o := DefaultOptions()
	pal := mustPalette(t, "000", "fff")
	for _, seed := range []string{"a--b", "<&>", ""} {
		_, svg, _ := Build("waves", 320, 180, pal, seed, &o, nil, false)
		checkXML(t, "seed "+seed, svg)
	}
}

// A crop with an output size makes the renderer scale its part of the picture.
func TestCropOutputSize(t *testing.T) {
	o := DefaultOptions()
	_, svg, _ := Build("waves", 400, 200, mustPalette(t, "000", "fff"), "1", &o,
		&Crop{X: 200, W: 200, H: 200, OutW: 100, OutH: 100}, false)
	if want := `width="100" height="100" viewBox="200 0 200 200"`; !strings.Contains(svg, want) {
		t.Errorf("svg root lacks %s:\n%.200s", want, svg)
	}
}

// Voronoi cells cover the canvas with no gap and no overlap.
func TestVoronoiCoversCanvas(t *testing.T) {
	o := DefaultOptions()
	_, svg, _ := Build("voronoi", 320, 180, mustPalette(t, "000", "fff"), "1", &o, nil, false)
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
