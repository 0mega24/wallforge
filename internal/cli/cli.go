// Package cli reads the wallforge command line and writes the wallpaper files.
package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/0mega24/golor/v2"
	"github.com/0mega24/golor/v2/convert"

	"github.com/0mega24/wallforge/internal/palette"
	"github.com/0mega24/wallforge/internal/raster"
	"github.com/0mega24/wallforge/internal/render"
	"github.com/0mega24/wallforge/internal/style"
	"github.com/0mega24/wallforge/internal/version"
)

const usage = `usage: wallforge [options] COLOUR [COLOUR ...]

Vector wallpaper generator: colours in, SVG or PNG out.

  COLOUR                   hex colours (with or without #, spaces or commas);
                           '-' reads colours from stdin
  -s, --size WxH           output resolution (default: 1920x1080)
  -m, --monitors WxH[+X+Y][@DPI] ...
                           monitor resolutions from left to right: one picture across
                           all monitors, one file for each monitor and one '-span' file.
                           Add +X+Y (as xrandr shows) to give exact positions, and @DPI
                           so that shapes have the same physical size on each monitor
  --align top|center|bottom
                           --monitors without +X+Y: vertical alignment (default: top)
  -t, --style NAME         a style, random or all (default: waves)
  -o, --output FILE        output file, .svg or .png (default: wallpaper.svg)
  --seed TEXT              same seed gives the same image (default: random)
  --sort                   sort colours from dark to light
  -h, --help               show this help
  --version                show the version

effects (sizes are a percentage of the short side):
  --feather PCT            soft edge on each shape, for example 1.5
  --blur PCT               blur on the full picture, for example 2
  --vignette [0-1]         dark edges; strength 0 to 1 (0.5 if no value)
  --vignette-color HEX     vignette colour (default: black)
  --grain [0-1]            noise texture; strength 0 to 1 (0.15 if no value)

shape options:
  --layers N               number of layers, bands, rings or rays
  --density N              lowpoly/hexagons/cubes/halftone/tiles: cells; voronoi: points;
                           blobs/dots/mesh: number of shapes; scene: number of stars
  --angle DEG              angle in degrees (stripes, gradient, lowpoly, voronoi, hexagons,
                           cubes, halftone, shape fill)
  --gradient linear|radial
                           lowpoly, voronoi, hexagons, cubes, halftone: colours run along
                           --angle or out from --center (default: linear)
  --center X,Y             --gradient radial: centre as percentages of the full picture
                           (default: 50,50)
  --horizon PCT            style 'scene': horizon height, percentage from the top
  --dir SIDE               waves/peaks: bottom, top, left, right or random (default: bottom)
  --shape NAME             style 'shape': which shape, or random (default: random);
                           style 'halftone': the dot shape (default: circle)
  --rotate DEG             style 'halftone': turn each dot by DEG degrees
  --shape-size PCT         style 'shape': size as a percentage of the short side (default: 50)
  --fill gradient|bands    style 'shape': smooth gradient or equal colour bands
  --nest N                 style 'shape': N copies, one in the other (default: 1)
  --place center|random|X,Y
                           style 'shape': position; X,Y are percentages of the full
                           picture, for example 25,30 (default: center)
`

// options holds the parsed command line.
type options struct {
	colors                       []string
	w, h                         int
	monitors                     []string
	align, style, output, seed   string
	sort, help, seedSet, version bool
	style.Options
}

var (
	sizeRE    = regexp.MustCompile(`^(\d+)[xX](\d+)$`)
	monitorRE = regexp.MustCompile(`^(\d+)[xX](\d+)(?:\+(\d+)\+(\d+))?(?:@(\d+(?:\.\d+)?))?$`)
	placeRE   = regexp.MustCompile(`^(\d+(?:\.\d+)?),(\d+(?:\.\d+)?)$`)
	splitRE   = regexp.MustCompile(`[,\s]+`)
)

func oneOf(flag, v string, choices ...string) error {
	if slices.Contains(choices, v) {
		return nil
	}
	return fmt.Errorf("%s: invalid choice %q (choose from %s)", flag, v, strings.Join(choices, ", "))
}

// parseArgs reads the arguments in the same form as the Python wallgen: options and
// colours can mix, and --vignette, --grain take an optional value.
func parseArgs(args []string) (*options, error) {
	o := &options{
		w: 1920, h: 1080, align: "top", style: "waves", output: "wallpaper.svg",
		Options: style.DefaultOptions(),
	}
	size, center := "1920x1080", "50,50"
	vigColor := "000000"
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "-" || !strings.HasPrefix(a, "-") {
			o.colors = append(o.colors, a)
			continue
		}
		name, inline, hasInline := strings.Cut(a, "=")
		value := func() (string, error) {
			if hasInline {
				return inline, nil
			}
			if i+1 >= len(args) {
				return "", fmt.Errorf("%s: expected a value", name)
			}
			i++
			return args[i], nil
		}
		// optional reads a value only if the next argument is a number.
		optional := func(def float64) (float64, error) {
			if hasInline {
				return finite(inline)
			}
			if i+1 < len(args) {
				if v, err := finite(args[i+1]); err == nil {
					i++
					return v, nil
				}
			}
			return def, nil
		}
		var err error
		var s string
		switch name {
		case "-h", "--help":
			o.help = true
		case "--version":
			o.version = true
		case "--sort":
			o.sort = true
		case "-m", "--monitors":
			if hasInline {
				o.monitors = append(o.monitors, inline)
			}
			for i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				i++
				o.monitors = append(o.monitors, args[i])
			}
			if len(o.monitors) == 0 {
				err = errors.New("--monitors: expected at least one value")
			}
		case "--vignette":
			o.Vignette, err = optional(0.5)
		case "--grain":
			o.Grain, err = optional(0.15)
		case "-s", "--size":
			size, err = value()
		case "--align":
			o.align, err = value()
		case "-t", "--style":
			o.style, err = value()
		case "-o", "--output":
			o.output, err = value()
		case "--seed":
			o.seed, err = value()
			o.seedSet = true
		case "--vignette-color":
			vigColor, err = value()
		case "--dir":
			o.Dir, err = value()
		case "--shape":
			o.Shape, err = value()
		case "--fill":
			o.Fill, err = value()
		case "--place":
			o.Place, err = value()
		case "--gradient":
			o.Gradient, err = value()
		case "--center":
			center, err = value()
		case "--feather", "--blur", "--angle", "--horizon", "--shape-size", "--rotate":
			if s, err = value(); err == nil {
				var v float64
				v, err = finite(s)
				switch name {
				case "--feather":
					o.Feather = v
				case "--blur":
					o.Blur = v
				case "--angle":
					o.Angle = &v
				case "--horizon":
					o.Horizon = &v
				case "--shape-size":
					o.ShapeSize = v
				case "--rotate":
					o.Rotate = v
				}
			}
		case "--layers", "--density", "--nest":
			if s, err = value(); err == nil {
				var v int
				v, err = strconv.Atoi(s)
				switch name {
				case "--layers":
					o.Layers = v
				case "--density":
					o.Density = v
				case "--nest":
					o.Nest = v
				}
			}
		default:
			return nil, fmt.Errorf("unknown option %s", a)
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	if o.help || o.version {
		return o, nil
	}

	m := sizeRE.FindStringSubmatch(size)
	if m == nil {
		return nil, errors.New("size must be WIDTHxHEIGHT, for example 3840x2160")
	}
	var errW, errH error
	o.w, errW = strconv.Atoi(m[1])
	o.h, errH = strconv.Atoi(m[2])
	if errW != nil || errH != nil || o.w < 1 || o.h < 1 {
		return nil, errors.New("size must be WIDTHxHEIGHT, for example 3840x2160")
	}
	if o.Place != "center" && o.Place != "random" {
		var ok bool
		if o.PlaceX, o.PlaceY, ok = parsePoint(o.Place); !ok {
			return nil, errors.New("--place must be center, random or X,Y")
		}
	}
	var ok bool
	if o.CenterX, o.CenterY, ok = parsePoint(center); !ok {
		return nil, errors.New("--center must be X,Y")
	}
	for _, c := range []error{
		oneOf("--align", o.align, "top", "center", "bottom"),
		oneOf("--style", o.style, append(style.Names(), "random", "all")...),
		oneOf("--dir", o.Dir, "bottom", "top", "left", "right", "random"),
		oneOf("--shape", o.Shape, append(style.ShapeNames(), "random")...),
		oneOf("--fill", o.Fill, "gradient", "bands"),
		oneOf("--gradient", o.Gradient, "linear", "radial"),
	} {
		if c != nil {
			return nil, c
		}
	}
	if min(o.Feather, o.Blur, o.Vignette, o.Grain) < 0 || max(o.Vignette, o.Grain) > 1 {
		return nil, errors.New("effect values must not be negative; vignette and grain are 0 to 1")
	}
	vc, err := palette.ParseHex(vigColor)
	if err != nil {
		return nil, err
	}
	o.VignetteColor = vc.String()
	return o, nil
}

// parsePoint reads "X,Y", two percentages.
func parsePoint(s string) (float64, float64, bool) {
	p := placeRE.FindStringSubmatch(s)
	if p == nil {
		return 0, 0, false
	}
	x, errX := finite(p[1])
	y, errY := finite(p[2])
	return x, y, errX == nil && errY == nil
}

// finite parses a number and rejects NaN and infinity, which would give broken SVG.
func finite(s string) (float64, error) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("%q is not a finite number", s)
	}
	return v, nil
}

// output is one file to write: a path suffix and the part of the picture it shows.
type output struct {
	suffix string
	crop   *render.Crop
}

// layoutMonitors gives the full picture size and one output per monitor plus "-span".
// Without @DPI, the picture is in pixels and the +X+Y positions are used as they are.
// With @DPI, see physicalLayout.
func layoutMonitors(specs []string, align string) (int, int, []output, error) {
	var mons []monitor
	placedCount, dpiCount := 0, 0
	for _, item := range splitRE.Split(strings.TrimSpace(strings.Join(specs, " ")), -1) {
		mo, placed, err := parseMonitor(item)
		if err != nil {
			return 0, 0, nil, err
		}
		if placed {
			placedCount++
		}
		if mo.dpi > 0 {
			dpiCount++
		}
		mons = append(mons, mo)
	}
	if placedCount != 0 && placedCount != len(mons) {
		return 0, 0, nil, errors.New("give +X+Y for all monitors or for none")
	}
	if dpiCount != 0 && dpiCount != len(mons) {
		return 0, 0, nil, errors.New("give @DPI for all monitors or for none")
	}
	if placedCount == 0 { // put them side by side, left to right
		tall, x := 0, 0
		for _, mo := range mons {
			tall = max(tall, mo.h)
		}
		for i := range mons {
			gap := tall - mons[i].h
			mons[i].x = x
			switch align {
			case "center":
				mons[i].y = gap / 2
			case "bottom":
				mons[i].y = gap
			}
			x += mons[i].w
		}
	}
	// The picture area of each monitor; the same as its pixels without @DPI.
	areas := make([]render.Crop, len(mons))
	for i, mo := range mons {
		areas[i] = render.Crop{X: mo.x, Y: mo.y, W: mo.w, H: mo.h}
	}
	if dpiCount > 0 {
		var err error
		if areas, err = physicalLayout(mons); err != nil {
			return 0, 0, nil, err
		}
	}
	x0, y0, x1, y1 := areas[0].X, areas[0].Y, areas[0].X, areas[0].Y
	for _, a := range areas {
		x0, y0 = min(x0, a.X), min(y0, a.Y)
		x1, y1 = max(x1, a.X+a.W), max(y1, a.Y+a.H)
	}
	outs := make([]output, 0, len(mons)+1)
	for i, a := range areas {
		a.X, a.Y = a.X-x0, a.Y-y0
		if dpiCount > 0 {
			a.OutW, a.OutH = mons[i].w, mons[i].h
		}
		outs = append(outs, output{fmt.Sprintf("-%d", i+1), &a})
	}
	return x1 - x0, y1 - y0, append(outs, output{"-span", nil}), nil
}

// monitor is one -m value: pixel size, xrandr position and density (0: not given).
type monitor struct {
	w, h, x, y int
	dpi        float64
}

func parseMonitor(item string) (monitor, bool, error) {
	bad := fmt.Errorf("bad monitor: %q (use WxH, WxH+X+Y, WxH@DPI or WxH+X+Y@DPI)", item)
	g := monitorRE.FindStringSubmatch(item)
	if g == nil {
		return monitor{}, false, bad
	}
	var mo monitor
	var errs [4]error
	mo.w, errs[0] = strconv.Atoi(g[1])
	mo.h, errs[1] = strconv.Atoi(g[2])
	placed := g[3] != ""
	if placed {
		mo.x, errs[2] = strconv.Atoi(g[3])
		mo.y, errs[3] = strconv.Atoi(g[4])
	}
	if errors.Join(errs[:]...) != nil || mo.w < 1 || mo.h < 1 {
		return monitor{}, false, bad
	}
	if g[5] != "" {
		dpi, err := finite(g[5])
		if err != nil || dpi <= 0 {
			return monitor{}, false, bad
		}
		mo.dpi = dpi
	}
	return mo, placed, nil
}

// physicalLayout places the monitors by physical size, in pixels of the highest DPI, so a
// shape has the same size on each monitor. Monitors that touch in the xrandr layout touch
// here too; top, bottom, left, right and centred alignment stay. Other offsets along an edge
// are measured in the pixels of the monitor that is already placed.
func physicalLayout(mons []monitor) ([]render.Crop, error) {
	ref := 0.0
	for _, mo := range mons {
		ref = max(ref, mo.dpi)
	}
	areas := make([]render.Crop, len(mons))
	for i, mo := range mons {
		areas[i].W = int(math.Round(float64(mo.w) * ref / mo.dpi))
		areas[i].H = int(math.Round(float64(mo.h) * ref / mo.dpi))
	}
	placed := make([]bool, len(mons))
	placed[0] = true
	queue := []int{0}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		mp, ap := mons[p], areas[p]
		scale := ref / mp.dpi
		for q, mq := range mons {
			if placed[q] {
				continue
			}
			aq := &areas[q]
			overlapY := mq.y < mp.y+mp.h && mp.y < mq.y+mq.h
			overlapX := mq.x < mp.x+mp.w && mp.x < mq.x+mq.w
			switch {
			case overlapY && mq.x == mp.x+mp.w: // right of p
				aq.X = ap.X + ap.W
				aq.Y = alongEdge(mp.y, mp.h, mq.y, mq.h, ap.Y, ap.H, aq.H, scale)
			case overlapY && mq.x+mq.w == mp.x: // left of p
				aq.X = ap.X - aq.W
				aq.Y = alongEdge(mp.y, mp.h, mq.y, mq.h, ap.Y, ap.H, aq.H, scale)
			case overlapX && mq.y == mp.y+mp.h: // below p
				aq.Y = ap.Y + ap.H
				aq.X = alongEdge(mp.x, mp.w, mq.x, mq.w, ap.X, ap.W, aq.W, scale)
			case overlapX && mq.y+mq.h == mp.y: // above p
				aq.Y = ap.Y - aq.H
				aq.X = alongEdge(mp.x, mp.w, mq.x, mq.w, ap.X, ap.W, aq.W, scale)
			default:
				continue
			}
			placed[q] = true
			queue = append(queue, q)
		}
	}
	for i, ok := range placed {
		if !ok {
			return nil, fmt.Errorf("monitor %d does not touch another monitor; with @DPI the "+
				"monitors must touch, because a gap in pixels has no physical size", i+1)
		}
	}
	return areas, nil
}

// alongEdge gives q's physical start along the edge it shares with p, from the pixel starts
// and lengths (ps, pl, qs, ql) and p's physical start and both physical lengths.
func alongEdge(ps, pl, qs, ql, pStart, pLen, qLen int, scale float64) int {
	switch {
	case qs == ps:
		return pStart
	case qs+ql == ps+pl:
		return pStart + pLen - qLen
	case abs(2*qs+ql-(2*ps+pl)) <= 1: // centred; the side by side layout rounds the gap down
		return pStart + (pLen-qLen)/2
	default:
		return pStart + int(math.Round(float64(qs-ps)*scale))
	}
}

func abs(v int) int { return max(v, -v) }

// readColors parses the colour arguments; "-" reads every hex value in stdin.
func readColors(args []string, stdin io.Reader) ([]golor.Color, error) {
	var raw []string
	for _, a := range args {
		if a != "-" {
			raw = append(raw, slices.DeleteFunc(splitRE.Split(a, -1), func(s string) bool { return s == "" })...)
			continue
		}
		text, err := io.ReadAll(stdin)
		if err != nil {
			return nil, fmt.Errorf("read stdin: %w", err)
		}
		raw = append(raw, palette.Find(string(text))...)
	}
	cols := make([]golor.Color, 0, len(raw))
	for _, s := range raw {
		c, err := palette.ParseHex(s)
		if err != nil {
			return nil, err
		}
		cols = append(cols, c)
	}
	if len(cols) == 0 {
		return nil, errors.New("no colours found")
	}
	return cols, nil
}

// Run runs wallforge with the arguments after the program name.
func Run(args []string, stdin io.Reader, stdout io.Writer) error {
	o, err := parseArgs(args)
	if err != nil {
		return err
	}
	if o.help {
		_, err := io.WriteString(stdout, usage)
		return err
	}
	if o.version {
		_, err := fmt.Fprintln(stdout, "wallforge", version.String())
		return err
	}
	cols, err := readColors(o.colors, stdin)
	if err != nil {
		return err
	}
	if o.sort {
		slices.SortStableFunc(cols, func(a, b golor.Color) int {
			return cmp.Compare(convert.ToOKLab(a).L, convert.ToOKLab(b).L)
		})
	}
	pal := palette.New(cols)

	w, h := o.w, o.h
	outs := []output{{"", nil}}
	if len(o.monitors) > 0 {
		if w, h, outs, err = layoutMonitors(o.monitors, o.align); err != nil {
			return err
		}
	}
	seed := o.seed
	if !o.seedSet {
		seed = strconv.Itoa(rand.IntN(1_000_000))
	}
	ext := strings.ToLower(filepath.Ext(o.output))
	root := strings.TrimSuffix(o.output, filepath.Ext(o.output))
	if ext == "" {
		ext = ".svg"
	}
	if ext != ".svg" && ext != ".png" {
		return errors.New("output must end in .svg or .png")
	}
	if dir := filepath.Dir(root); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}

	names := []string{o.style}
	if o.style == "all" {
		names = style.Names()
	}
	for _, styleName := range names {
		for _, out := range outs {
			name := root
			if o.style == "all" {
				name += "-" + styleName
			}
			path := name + out.suffix + ext
			draw := func(full bool) (string, string, int) {
				return render.Build(styleName, w, h, pal, seed, &o.Options, out.crop, full)
			}
			var used string
			if ext == ".svg" {
				var svg string
				used, svg, _ = draw(false)
				err = os.WriteFile(path, []byte(svg), 0o644)
			} else {
				used, err = raster.ToPNG(draw, path, w, h, out.crop)
			}
			if err != nil {
				return err
			}
			cw, ch := w, h
			if out.crop != nil {
				cw, ch = out.crop.Out()
			}
			fmt.Fprintf(stdout, "%s  %dx%d  style=%s  seed=%s\n", path, cw, ch, used, seed)
		}
	}
	return nil
}
