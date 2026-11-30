package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/0mega24/golor/v2"
)

func mustPalette(t *testing.T, hexes ...string) palette {
	t.Helper()
	cols := make([]golor.Color, len(hexes))
	for i, h := range hexes {
		c, err := parseHex(h)
		if err != nil {
			t.Fatal(err)
		}
		cols[i] = c
	}
	return newPalette(cols)
}

// Expected values come from the Python wallgen, so the OKLab mixes are the same.
func TestPaletteMatchesPython(t *testing.T) {
	dusk := mustPalette(t, "141b3c", "3a2a6b", "7b3f8c", "c9507f", "f2865e", "f8c773")
	if got, want := dusk.spread(4), []string{"#141b3c", "#653881", "#d76377", "#f8c773"}; !slices.Equal(got, want) {
		t.Errorf("spread(4) = %v, want %v", got, want)
	}
	if got := dusk.sample(0.37, 0.05, 0); got != "#804b97" {
		t.Errorf("sample(0.37, 0.05) = %s, want #804b97", got)
	}
	if got := dusk.sample(0.5, 0, 1); got != "#c9507f" {
		t.Errorf("sample(0.5, lo=1) = %s, want #c9507f", got)
	}
	one := mustPalette(t, "89b4fa")
	want := []string{"#5a82c4", "#719bdf", "#89b4fa", "#a2ceff", "#bbe8ff"}
	if got := one.spread(5); !slices.Equal(got, want) {
		t.Errorf("one colour spread(5) = %v, want %v", got, want)
	}
}

func TestParseHex(t *testing.T) {
	for _, s := range []string{"abc", "#abc", "1e1e2e", "#1E1E2E"} {
		if _, err := parseHex(s); err != nil {
			t.Errorf("parseHex(%q) = %v, want nil", s, err)
		}
	}
	for _, s := range []string{"", "#ab", "abcd", "1e1e2e80", "xyz"} {
		if _, err := parseHex(s); err == nil {
			t.Errorf("parseHex(%q) = nil, want error", s)
		}
	}
}

func TestParseArgs(t *testing.T) {
	o, err := parseArgs(strings.Fields("1e1e2e --vignette --grain 0.3 abc -m 2560x1440 1920x1080 --angle=45 --density 0"))
	if err != nil {
		t.Fatal(err)
	}
	if o.vignette != 0.5 || o.grain != 0.3 {
		t.Errorf("vignette, grain = %v, %v, want 0.5, 0.3", o.vignette, o.grain)
	}
	if !slices.Equal(o.colors, []string{"1e1e2e", "abc"}) {
		t.Errorf("colors = %v", o.colors)
	}
	if !slices.Equal(o.monitors, []string{"2560x1440", "1920x1080"}) {
		t.Errorf("monitors = %v", o.monitors)
	}
	if o.angle == nil || *o.angle != 45 || o.density != 0 {
		t.Errorf("angle, density = %v, %v", o.angle, o.density)
	}
	for _, bad := range []string{"-s 10", "--grain=2", "-t nope", "--place 1,", "--bogus", "-o",
		"--feather nan", "--blur inf", "--vignette=nan", "--angle -inf", "-s 99999999999999999999x10"} {
		if _, err := parseArgs(append([]string{"abc"}, strings.Fields(bad)...)); err == nil {
			t.Errorf("parseArgs(%q) = nil, want error", bad)
		}
	}
}

func TestLayoutMonitors(t *testing.T) {
	w, h, outs, err := layoutMonitors([]string{"2560x1440", "1920x1080"}, "center")
	if err != nil {
		t.Fatal(err)
	}
	if w != 4480 || h != 1440 || len(outs) != 3 || *outs[1].crop != (crop{2560, 180, 1920, 1080}) || outs[2].suffix != "-span" {
		t.Errorf("layout = %d %d %+v", w, h, outs)
	}
	w, h, outs, err = layoutMonitors([]string{"1920x1080+100+50,1920x1080+2020+50"}, "top")
	if err != nil || w != 3840 || h != 1080 || *outs[1].crop != (crop{1920, 0, 1920, 1080}) {
		t.Errorf("exact layout = %d %d %+v %v", w, h, outs, err)
	}
	if _, _, _, err := layoutMonitors([]string{"1920x1080+0+0", "1920x1080"}, "top"); err == nil {
		t.Error("mixed positions: want error")
	}
	if _, _, _, err := layoutMonitors([]string{"99999999999999999999x10"}, "top"); err == nil {
		t.Error("overflowing monitor size: want error")
	}
}

// Every style with every effect gives well-formed SVG, and the same seed gives the same SVG.
func TestStylesWellFormedAndRepeatable(t *testing.T) {
	o, err := parseArgs(strings.Fields("x --feather 1 --blur 1 --vignette --grain"))
	if err != nil {
		t.Fatal(err)
	}
	for _, pal := range []palette{mustPalette(t, "1e1e2e"), mustPalette(t, "1e1e2e", "f5c2e7"),
		mustPalette(t, "141b3c", "3a2a6b", "7b3f8c", "c9507f", "f2865e", "f8c773")} {
		for _, name := range append(styleNames(), "random") {
			_, a, pad := buildSVG(name, 320, 180, pal, "7", o, &crop{10, 10, 100, 100}, false)
			_, b, _ := buildSVG(name, 320, 180, pal, "7", o, &crop{10, 10, 100, 100}, false)
			if a != b {
				t.Errorf("%s: same seed gave different SVG", name)
			}
			if pad == 0 || strings.Contains(a, featherMark) {
				t.Errorf("%s: pad = %d or feather mark left in SVG", name, pad)
			}
			d := xml.NewDecoder(strings.NewReader(a))
			for {
				if _, err := d.Token(); err == io.EOF {
					break
				} else if err != nil {
					t.Fatalf("%s (%d colours): bad XML: %v", name, len(pal), err)
				}
			}
		}
	}
	for _, s := range shapes {
		o.shape = s
		if _, svg, _ := buildSVG("shape", 320, 180, mustPalette(t, "000", "fff", "f00"), "1", o, nil, false); !strings.Contains(svg, "<path") {
			t.Errorf("shape %s: no path", s)
		}
	}
}

func TestRunWritesFiles(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer
	args := []string{"-", "-t", "all", "-m", "200x100", "100x100", "--seed", "x", "-o", filepath.Join(dir, "sub", "w.svg")}
	if err := run(args, strings.NewReader("#141b3c\n3a2a6b\nf8c773\n"), &out); err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Count(out.String(), "\n"), 3*len(styles); got != want {
		t.Errorf("printed %d lines, want %d", got, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "sub", "w-scene-2.svg")); err != nil {
		t.Error(err)
	}
}

// --angle turns the lowpoly gradient but keeps the triangles for the same seed.
func TestLowpolyAngle(t *testing.T) {
	pal := mustPalette(t, "000000", "ffffff")
	render := func(deg float64) string {
		o, err := parseArgs([]string{"x", "--angle", strconv.FormatFloat(deg, 'f', -1, 64)})
		if err != nil {
			t.Fatal(err)
		}
		_, svg, _ := buildSVG("lowpoly", 320, 180, pal, "1", o, nil, false)
		return svg
	}
	points := regexp.MustCompile(`points="[^"]*"`)
	a, b := render(0), render(180)
	if a == b {
		t.Error("--angle 0 and 180 gave the same lowpoly")
	}
	if !slices.Equal(points.FindAllString(a, -1), points.FindAllString(b, -1)) {
		t.Error("--angle changed the triangles")
	}
}

// Each shape name draws its own path.
func TestShapesDiffer(t *testing.T) {
	o, err := parseArgs([]string{"x"})
	if err != nil {
		t.Fatal(err)
	}
	pal := mustPalette(t, "000", "fff", "f00")
	path := regexp.MustCompile(`<path [^>]*>`)
	seen := map[string]string{}
	for _, s := range shapes {
		o.shape = s
		_, svg, _ := buildSVG("shape", 320, 180, pal, "1", o, nil, false)
		d := path.FindString(svg)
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
	o, err := parseArgs([]string{"x"})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range styleNames() {
		if _, svg, _ := buildSVG(name, 320, 180, pal, "1", o, nil, false); !strings.Contains(svg, "</svg>") {
			t.Errorf("%s: no SVG end tag", name)
		}
	}
}

// Any seed text gives well-formed SVG, and an empty seed is a seed, not "random".
func TestSeedText(t *testing.T) {
	dir := t.TempDir()
	for _, seed := range []string{"a--b", "<&>", ""} {
		var out bytes.Buffer
		path := filepath.Join(dir, "w.svg")
		if err := run([]string{"000", "fff", "--seed", seed, "-o", path}, nil, &out); err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(strings.TrimSpace(out.String()), "seed="+seed) {
			t.Errorf("seed %q: printed %q", seed, out.String())
		}
		svg, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		d := xml.NewDecoder(bytes.NewReader(svg))
		for {
			if _, err := d.Token(); err == io.EOF {
				break
			} else if err != nil {
				t.Fatalf("seed %q: bad XML: %v", seed, err)
			}
		}
	}
}
