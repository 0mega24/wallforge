package raster

import (
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/0mega24/golor/v2"

	"github.com/0mega24/wallforge/internal/palette"
	"github.com/0mega24/wallforge/internal/render"
	"github.com/0mega24/wallforge/internal/style"
)

// A scaled monitor crop comes out at its own pixel size, also on the rsvg crop path (blur).
func TestScaledCrop(t *testing.T) {
	if _, err := exec.LookPath("rsvg-convert"); err != nil {
		t.Skip("rsvg-convert not installed")
	}
	pal := palette.New([]golor.Color{golor.RGB(0, 0, 0), golor.RGB(255, 255, 255)})
	o := style.DefaultOptions()
	o.Blur = 1
	c := &render.Crop{X: 200, W: 200, H: 200, OutW: 100, OutH: 100}
	draw := func(full bool) (string, string, int) {
		return render.Build("gradient", 400, 200, pal, "1", &o, c, full)
	}
	out := filepath.Join(t.TempDir(), "m.png")
	if _, err := ToPNG(draw, out, 400, 200, c); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cfg, err := png.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != 100 || cfg.Height != 100 {
		t.Errorf("PNG is %dx%d, want 100x100", cfg.Width, cfg.Height)
	}
}
