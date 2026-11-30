// Package raster turns an SVG into a PNG with an external converter.
package raster

import (
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"strconv"

	"github.com/0mega24/wallforge/internal/render"
)

// ToPNG renders the SVG from draw(full) to a PNG at outPath with the first
// converter found. It returns the style used.
func ToPNG(draw func(full bool) (string, string, int), outPath string, w, h int, c *render.Crop) (string, error) {
	style, svg, pad := draw(false)
	// The crop is in picture units; the PNG is the monitor's own pixel size.
	x, y, zoomX, zoomY := 0, 0, 1.0, 1.0
	if c != nil {
		outW, outH := c.Out()
		x, y, zoomX, zoomY = c.X, c.Y, float64(outW)/float64(c.W), float64(outH)/float64(c.H)
		w, h = outW, outH
	}
	rsvg, _ := exec.LookPath("rsvg-convert")
	// rsvg-convert cuts filter input at the visible area: render the full canvas, then crop.
	cropInRSVG := rsvg != "" && (pad > 0 || c != nil)
	if cropInRSVG {
		_, svg, _ = draw(true)
	}
	f, err := os.CreateTemp("", "wallforge-*.svg")
	if err != nil {
		return "", err
	}
	src := f.Name()
	defer os.Remove(src)
	_, err = f.WriteString(svg)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", fmt.Errorf("write temp svg: %w", err)
	}

	ws, hs := strconv.Itoa(w), strconv.Itoa(h)
	if cropInRSVG {
		// rsvg-convert applies the page offsets after the zoom, in output pixels.
		return style, runTool(rsvg, "--page-width="+ws, "--page-height="+hs,
			fmt.Sprintf("--x-zoom=%g", zoomX), fmt.Sprintf("--y-zoom=%g", zoomY),
			fmt.Sprintf("--left=-%g", math.Round(float64(pad+x)*zoomX)),
			fmt.Sprintf("--top=-%g", math.Round(float64(pad+y)*zoomY)), src, "-o", outPath)
	}
	tools := []struct {
		name string
		args []string
	}{
		{"rsvg-convert", []string{"-w", ws, "-h", hs, src, "-o", outPath}},
		{"resvg", []string{"-w", ws, "-h", hs, src, outPath}},
		{"inkscape", []string{src, "--export-type=png", "--export-filename=" + outPath, "-w", ws, "-h", hs}},
		{"magick", []string{src, "-resize", ws + "x" + hs + "!", outPath}},
	}
	for _, t := range tools {
		if exe, err := exec.LookPath(t.name); err == nil {
			return style, runTool(exe, t.args...)
		}
	}
	return "", errors.New("PNG output needs rsvg-convert, resvg, inkscape or magick. " +
		"Use an .svg output name as an alternative")
}

func runTool(exe string, args ...string) error {
	cmd := exec.Command(exe, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", exe, err)
	}
	return nil
}
