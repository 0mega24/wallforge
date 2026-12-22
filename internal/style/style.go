// Package style draws the wallpaper styles as SVG elements.
package style

import (
	"hash/fnv"
	"math/rand/v2"
	"slices"

	"github.com/0mega24/wallforge/internal/palette"
)

// A Func draws on a w×h canvas and returns SVG elements. Put FeatherMark in a shape
// tag where the feather filter can go.
type Func func(w, h float64, pal palette.Palette, r Rand, o *Options) []string

var styles = []struct {
	name string
	fn   Func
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
	{"voronoi", styleVoronoi},
	{"hexagons", styleHexagons},
	{"cubes", styleCubes},
	{"chevrons", styleChevrons},
	{"halftone", styleHalftone},
}

// Names lists the styles in a fixed order.
func Names() []string {
	names := make([]string, len(styles))
	for i, s := range styles {
		names[i] = s.name
	}
	return names
}

// ShapeNames lists the shapes of the "shape" style.
func ShapeNames() []string { return slices.Clone(shapes) }

// Get gives the style with this name. The caller checks the name first.
func Get(name string) Func {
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

// FeatherMark is where the feather filter attribute goes in a shape tag.
const FeatherMark = "@F@"

// Rand is a seeded random source with the helpers that the styles use.
type Rand struct{ *rand.Rand }

// NewRand gives the random source for a seed. The same seed gives the same picture.
func NewRand(seed string) Rand {
	h := fnv.New64a()
	h.Write([]byte(seed))
	s := h.Sum64()
	return Rand{rand.New(rand.NewPCG(s, s^0x9e3779b97f4a7c15))}
}

func (r Rand) uniform(a, b float64) float64 { return a + (b-a)*r.Float64() }

// between returns an int in [a, b], both ends included.
func (r Rand) between(a, b int) int { return a + r.IntN(b-a+1) }

func pick[T any](r Rand, xs ...T) T { return xs[r.IntN(len(xs))] }

// Options are the drawing options. Pointers mark values that have no default.
type Options struct {
	Feather, Blur, Vignette, Grain    float64
	VignetteColor                     string
	Layers, Density, Nest             int
	Angle, Horizon                    *float64
	Dir, Shape, Fill, Place           string
	ShapeSize, PlaceX, PlaceY, Rotate float64
	Gradient                          string
	CenterX, CenterY                  float64
}

// DefaultOptions are the options when the user gives none.
func DefaultOptions() Options {
	return Options{
		VignetteColor: "#000000", Density: -1, Dir: "bottom", Shape: "random",
		Fill: "gradient", Place: "center",
		Gradient: "linear", CenterX: 50, CenterY: 50,
	}
}
