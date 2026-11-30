// Command wallforge is a vector wallpaper generator: colours in, SVG or PNG out.
package main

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
)

const usage = `usage: wallforge [options] COLOUR [COLOUR ...]

Vector wallpaper generator: colours in, SVG or PNG out.

  COLOUR                   hex colours (with or without #, spaces or commas);
                           '-' reads colours from stdin
  -s, --size WxH           output resolution (default: 1920x1080)
  -m, --monitors WxH[+X+Y] ...
                           monitor resolutions from left to right: one picture across
                           all monitors, one file for each monitor and one '-span' file.
                           Add +X+Y (as xrandr shows) to give exact positions
  --align top|center|bottom
                           --monitors without +X+Y: vertical alignment (default: top)
  -t, --style NAME         a style, random or all (default: waves)
  -o, --output FILE        output file, .svg or .png (default: wallpaper.svg)
  --seed TEXT              same seed gives the same image (default: random)
  --sort                   sort colours from dark to light
  -h, --help               show this help

effects (sizes are a percentage of the short side):
  --feather PCT            soft edge on each shape, for example 1.5
  --blur PCT               blur on the full picture, for example 2
  --vignette [0-1]         dark edges; strength 0 to 1 (0.5 if no value)
  --vignette-color HEX     vignette colour (default: black)
  --grain [0-1]            noise texture; strength 0 to 1 (0.15 if no value)

shape options:
  --layers N               number of layers, bands, rings or rays
  --density N              lowpoly/tiles: cells; blobs/dots/mesh: number of shapes;
                           scene: number of stars
  --angle DEG              angle in degrees (stripes, gradient, lowpoly, shape fill)
  --horizon PCT            style 'scene': horizon height, percentage from the top
  --dir SIDE               waves/peaks: bottom, top, left, right or random (default: bottom)
  --shape NAME             style 'shape': which shape, or random (default: random)
  --shape-size PCT         style 'shape': size as a percentage of the short side (default: 50)
  --fill gradient|bands    style 'shape': smooth gradient or equal colour bands
  --nest N                 style 'shape': N copies, one in the other (default: 1)
  --place center|random|X,Y
                           style 'shape': position; X,Y are percentages of the full
                           picture, for example 25,30 (default: center)
`

// options holds the parsed command line. Pointers mark values that have no default.
type options struct {
	colors                         []string
	w, h                           int
	monitors                       []string
	align, style, output, seed     string
	sort, help, seedSet            bool
	feather, blur, vignette, grain float64
	vignetteColor                  string
	layers, density, nest          int
	angle, horizon                 *float64
	dir, shape, fill, place        string
	shapeSize, placeX, placeY      float64
}

var (
	sizeRE    = regexp.MustCompile(`^(\d+)[xX](\d+)$`)
	monitorRE = regexp.MustCompile(`^(\d+)[xX](\d+)(?:\+(\d+)\+(\d+))?$`)
	placeRE   = regexp.MustCompile(`^(\d+(?:\.\d+)?),(\d+(?:\.\d+)?)$`)
	splitRE   = regexp.MustCompile(`[,\s]+`)
)

func styleNames() []string {
	names := make([]string, len(styles))
	for i, s := range styles {
		names[i] = s.name
	}
	return names
}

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
		vignetteColor: "#000000", density: -1, dir: "bottom", shape: "random",
		fill: "gradient", place: "center",
	}
	size := "1920x1080"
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
			o.vignette, err = optional(0.5)
		case "--grain":
			o.grain, err = optional(0.15)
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
			o.dir, err = value()
		case "--shape":
			o.shape, err = value()
		case "--fill":
			o.fill, err = value()
		case "--place":
			o.place, err = value()
		case "--feather", "--blur", "--angle", "--horizon", "--shape-size":
			if s, err = value(); err == nil {
				var v float64
				v, err = finite(s)
				switch name {
				case "--feather":
					o.feather = v
				case "--blur":
					o.blur = v
				case "--angle":
					o.angle = &v
				case "--horizon":
					o.horizon = &v
				case "--shape-size":
					o.shapeSize = v
				}
			}
		case "--layers", "--density", "--nest":
			if s, err = value(); err == nil {
				var v int
				v, err = strconv.Atoi(s)
				switch name {
				case "--layers":
					o.layers = v
				case "--density":
					o.density = v
				case "--nest":
					o.nest = v
				}
			}
		default:
			return nil, fmt.Errorf("unknown option %s", a)
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	if o.help {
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
	if o.place != "center" && o.place != "random" {
		p := placeRE.FindStringSubmatch(o.place)
		if p == nil {
			return nil, errors.New("--place must be center, random or X,Y")
		}
		var errX, errY error
		o.placeX, errX = finite(p[1])
		o.placeY, errY = finite(p[2])
		if errX != nil || errY != nil {
			return nil, errors.New("--place must be center, random or X,Y")
		}
	}
	for _, c := range []error{
		oneOf("--align", o.align, "top", "center", "bottom"),
		oneOf("--style", o.style, append(styleNames(), "random", "all")...),
		oneOf("--dir", o.dir, "bottom", "top", "left", "right", "random"),
		oneOf("--shape", o.shape, append(slices.Clone(shapes), "random")...),
		oneOf("--fill", o.fill, "gradient", "bands"),
	} {
		if c != nil {
			return nil, c
		}
	}
	if min(o.feather, o.blur, o.vignette, o.grain) < 0 || max(o.vignette, o.grain) > 1 {
		return nil, errors.New("effect values must not be negative; vignette and grain are 0 to 1")
	}
	vc, err := palette.ParseHex(vigColor)
	if err != nil {
		return nil, err
	}
	o.vignetteColor = vc.String()
	return o, nil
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
	crop   *crop
}

// layoutMonitors gives the full picture size and one output per monitor plus "-span".
func layoutMonitors(specs []string, align string) (int, int, []output, error) {
	type mon struct{ w, h, x, y int }
	var mons []mon
	placedCount := 0
	for _, item := range splitRE.Split(strings.TrimSpace(strings.Join(specs, " ")), -1) {
		g := monitorRE.FindStringSubmatch(item)
		if g == nil {
			return 0, 0, nil, fmt.Errorf("bad monitor: %q (use WxH or WxH+X+Y)", item)
		}
		var mo mon
		var errW, errH error
		mo.w, errW = strconv.Atoi(g[1])
		mo.h, errH = strconv.Atoi(g[2])
		if errW != nil || errH != nil || mo.w < 1 || mo.h < 1 {
			return 0, 0, nil, fmt.Errorf("bad monitor: %q (use WxH or WxH+X+Y)", item)
		}
		if g[3] != "" {
			var errX, errY error
			mo.x, errX = strconv.Atoi(g[3])
			mo.y, errY = strconv.Atoi(g[4])
			if errX != nil || errY != nil {
				return 0, 0, nil, fmt.Errorf("bad monitor: %q (use WxH or WxH+X+Y)", item)
			}
			placedCount++
		}
		mons = append(mons, mo)
	}
	if placedCount != 0 && placedCount != len(mons) {
		return 0, 0, nil, errors.New("give +X+Y for all monitors or for none")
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
	x0, y0, x1, y1 := mons[0].x, mons[0].y, 0, 0
	for _, mo := range mons {
		x0, y0 = min(x0, mo.x), min(y0, mo.y)
		x1, y1 = max(x1, mo.x+mo.w), max(y1, mo.y+mo.h)
	}
	outs := make([]output, 0, len(mons)+1)
	for i, mo := range mons {
		outs = append(outs, output{fmt.Sprintf("-%d", i+1), &crop{mo.x - x0, mo.y - y0, mo.w, mo.h}})
	}
	return x1 - x0, y1 - y0, append(outs, output{"-span", nil}), nil
}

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

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	o, err := parseArgs(args)
	if err != nil {
		return err
	}
	if o.help {
		_, err := io.WriteString(stdout, usage)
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
		names = styleNames()
	}
	for _, style := range names {
		for _, out := range outs {
			name := root
			if o.style == "all" {
				name += "-" + style
			}
			path := name + out.suffix + ext
			render := func(full bool) (string, string, int) {
				return buildSVG(style, w, h, pal, seed, o, out.crop, full)
			}
			var used string
			if ext == ".svg" {
				var svg string
				used, svg, _ = render(false)
				err = os.WriteFile(path, []byte(svg), 0o644)
			} else {
				used, err = svgToPNG(render, path, w, h, out.crop)
			}
			if err != nil {
				return err
			}
			cw, ch := w, h
			if out.crop != nil {
				cw, ch = out.crop.w, out.crop.h
			}
			fmt.Fprintf(stdout, "%s  %dx%d  style=%s  seed=%s\n", path, cw, ch, used, seed)
		}
	}
	return nil
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "wallforge: error:", err)
		os.Exit(2)
	}
}
