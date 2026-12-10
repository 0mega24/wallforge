package cli

import (
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0mega24/wallforge/internal/render"
	"github.com/0mega24/wallforge/internal/style"
)

func TestParseArgs(t *testing.T) {
	o, err := parseArgs(strings.Fields("1e1e2e --vignette --grain 0.3 abc -m 2560x1440 1920x1080 --angle=45 --density 0"))
	if err != nil {
		t.Fatal(err)
	}
	if o.Vignette != 0.5 || o.Grain != 0.3 {
		t.Errorf("vignette, grain = %v, %v, want 0.5, 0.3", o.Vignette, o.Grain)
	}
	if !slices.Equal(o.colors, []string{"1e1e2e", "abc"}) {
		t.Errorf("colors = %v", o.colors)
	}
	if !slices.Equal(o.monitors, []string{"2560x1440", "1920x1080"}) {
		t.Errorf("monitors = %v", o.monitors)
	}
	if o.Angle == nil || *o.Angle != 45 || o.Density != 0 {
		t.Errorf("angle, density = %v, %v", o.Angle, o.Density)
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
	if w != 4480 || h != 1440 || len(outs) != 3 || *outs[1].crop != (render.Crop{X: 2560, Y: 180, W: 1920, H: 1080}) || outs[2].suffix != "-span" {
		t.Errorf("layout = %d %d %+v", w, h, outs)
	}
	w, h, outs, err = layoutMonitors([]string{"1920x1080+100+50,1920x1080+2020+50"}, "top")
	if err != nil || w != 3840 || h != 1080 || *outs[1].crop != (render.Crop{X: 1920, W: 1920, H: 1080}) {
		t.Errorf("exact layout = %d %d %+v %v", w, h, outs, err)
	}
	if _, _, _, err := layoutMonitors([]string{"1920x1080+0+0", "1920x1080"}, "top"); err == nil {
		t.Error("mixed positions: want error")
	}
	if _, _, _, err := layoutMonitors([]string{"99999999999999999999x10"}, "top"); err == nil {
		t.Error("overflowing monitor size: want error")
	}
}

func TestRunWritesFiles(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer
	args := []string{"-", "-t", "all", "-m", "200x100", "100x100", "--seed", "x", "-o", filepath.Join(dir, "sub", "w.svg")}
	if err := Run(args, strings.NewReader("#141b3c\n3a2a6b\nf8c773\n"), &out); err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Count(out.String(), "\n"), 3*len(style.Names()); got != want {
		t.Errorf("printed %d lines, want %d", got, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "sub", "w-scene-2.svg")); err != nil {
		t.Error(err)
	}
}

// An empty seed is a seed, not "random", and the seed reaches the file.
func TestSeedText(t *testing.T) {
	dir := t.TempDir()
	for _, seed := range []string{"a--b", "<&>", ""} {
		var out bytes.Buffer
		path := filepath.Join(dir, "w.svg")
		if err := Run([]string{"000", "fff", "--seed", seed, "-o", path}, nil, &out); err != nil {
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

func TestVersionFlag(t *testing.T) {
	var out bytes.Buffer
	if err := Run([]string{"--version"}, nil, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.String(), "wallforge ") || !strings.HasSuffix(out.String(), "\n") {
		t.Errorf("--version printed %q, want \"wallforge <version>\\n\"", out.String())
	}
}

// With @DPI, monitors are placed by physical size at the highest DPI, and each monitor
// file keeps its own pixel size.
func TestLayoutMonitorsDPI(t *testing.T) {
	cases := []struct {
		name   string
		specs  []string
		align  string
		w, h   int
		second render.Crop
	}{
		{"side by side, half the density", []string{"3840x2160@163", "1920x1080@81.5"}, "top",
			7680, 2160, render.Crop{X: 3840, W: 3840, H: 2160, OutW: 1920, OutH: 1080}},
		{"side by side, bottom aligned", []string{"3840x2160@160", "1920x1080@96"}, "bottom",
			7040, 2160, render.Crop{X: 3840, Y: 360, W: 3200, H: 1800, OutW: 1920, OutH: 1080}},
		{"stacked and centred, from xrandr positions", []string{"3840x2160+0+0@163", "1920x1080+960+2160@81.5"}, "top",
			3840, 4320, render.Crop{Y: 2160, W: 3840, H: 2160, OutW: 1920, OutH: 1080}},
	}
	for _, c := range cases {
		w, h, outs, err := layoutMonitors(c.specs, c.align)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if w != c.w || h != c.h || *outs[1].crop != c.second {
			t.Errorf("%s: got %dx%d, second %+v; want %dx%d, %+v", c.name, w, h, *outs[1].crop, c.w, c.h, c.second)
		}
		if first := *outs[0].crop; first.W != first.OutW || first.H != first.OutH {
			t.Errorf("%s: the highest-density monitor is scaled: %+v", c.name, first)
		}
	}
	for _, bad := range [][]string{
		{"3840x2160@163", "1920x1080"},                        // DPI on some monitors only
		{"1920x1080+0+0@96", "1920x1080+3000+0@96"},           // a gap has no physical size
		{"1920x1080@0"}, {"1920x1080@x"}, {"1920x1080@1e999"}, // not a density
	} {
		if _, _, _, err := layoutMonitors(bad, "top"); err == nil {
			t.Errorf("layoutMonitors(%q) = nil, want error", bad)
		}
	}
}
