package render

import (
	"encoding/xml"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/0mega24/golor/v2"

	"github.com/0mega24/wallforge/internal/palette"
	"github.com/0mega24/wallforge/internal/style"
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
	o := style.DefaultOptions()
	o.Feather, o.Blur, o.Vignette, o.Grain = 1, 1, 0.5, 0.15
	for _, pal := range []palette.Palette{mustPalette(t, "1e1e2e"), mustPalette(t, "1e1e2e", "f5c2e7"),
		mustPalette(t, "141b3c", "3a2a6b", "7b3f8c", "c9507f", "f2865e", "f8c773")} {
		for _, name := range append(style.Names(), "random") {
			_, a, pad := Build(name, 320, 180, pal, "7", &o, &Crop{X: 10, Y: 10, W: 100, H: 100}, false)
			_, b, _ := Build(name, 320, 180, pal, "7", &o, &Crop{X: 10, Y: 10, W: 100, H: 100}, false)
			if a != b {
				t.Errorf("%s: same seed gave different SVG", name)
			}
			if pad == 0 || strings.Contains(a, style.FeatherMark) {
				t.Errorf("%s: pad = %d or feather mark left in SVG", name, pad)
			}
			checkXML(t, fmt.Sprintf("%s (%d colours)", name, len(pal)), a)
		}
	}
}

// Any seed text gives well-formed SVG.
func TestSeedText(t *testing.T) {
	o := style.DefaultOptions()
	pal := mustPalette(t, "000", "fff")
	for _, seed := range []string{"a--b", "<&>", ""} {
		_, svg, _ := Build("waves", 320, 180, pal, seed, &o, nil, false)
		checkXML(t, "seed "+seed, svg)
	}
}

// A crop with an output size makes the renderer scale its part of the picture.
func TestCropOutputSize(t *testing.T) {
	o := style.DefaultOptions()
	_, svg, _ := Build("waves", 400, 200, mustPalette(t, "000", "fff"), "1", &o,
		&Crop{X: 200, W: 200, H: 200, OutW: 100, OutH: 100}, false)
	if want := `width="100" height="100" viewBox="200 0 200 200"`; !strings.Contains(svg, want) {
		t.Errorf("svg root lacks %s:\n%.200s", want, svg)
	}
}
