<p align="center">
  <b>Wallpapers from your colour palette.</b><br>
  Give it a set of hex colours and a resolution. Get a true vector SVG or a PNG at that size.<br>
  14 styles, 11 shapes, 4 effects, and one seamless picture across all your monitors.
</p>

<p align="center">
  <a href="#known-limits"><img alt="status: experimental" src="https://img.shields.io/badge/status-experimental-ca9561?style=flat-square&labelColor=141126"></a>
  <a href="go.mod"><img alt="Go 1.27" src="https://img.shields.io/badge/Go-1.27-72bbdf?style=flat-square&logo=go&logoColor=white&labelColor=141126"></a>
  <a href="https://github.com/0mega24/golor"><img alt="colour: golor" src="https://img.shields.io/badge/colour-golor-529cbe?style=flat-square&labelColor=141126"></a>
  <a href="#license"><img alt="license: none yet" src="https://img.shields.io/badge/license-none%20yet-68949d?style=flat-square&labelColor=141126"></a>
</p>

<p align="center">
  <a href="#why-wallforge">Why wallforge</a>
  &nbsp;&nbsp;|&nbsp;&nbsp;
  <a href="#gallery">Gallery</a>
  &nbsp;&nbsp;|&nbsp;&nbsp;
  <a href="#install">Install</a>
  &nbsp;&nbsp;|&nbsp;&nbsp;
  <a href="#quick-start">Quick start</a>
  &nbsp;&nbsp;|&nbsp;&nbsp;
  <a href="#styles">Styles</a>
  &nbsp;&nbsp;|&nbsp;&nbsp;
  <a href="#multi-monitor-mode">Multi-monitor</a>
  &nbsp;&nbsp;|&nbsp;&nbsp;
  <a href="#option-reference">Options</a>
  &nbsp;&nbsp;|&nbsp;&nbsp;
  <a href="#contributing">Contributing</a>
</p>

> [!NOTE]
> **wallforge is experimental.** It is a Go port of the Python script `wallgen`. All styles, shapes and
> effects work. Seeds from `wallgen` give different pictures in wallforge, because the random number
> generator is different.

## Why wallforge

Most wallpaper generators are web tools, or they make one kind of picture, or they ignore your theme.
wallforge starts from the palette that you already use and stays on the command line.

- **Your colours, mixed well.** All mixes happen in OKLab through [golor](https://github.com/0mega24/golor).
  Two bright colours blend without a grey or muddy middle.
- **True vector.** The SVG is a small set of paths, circles and rectangles. PNG is a render of that SVG
  at the exact output size.
- **One picture, many monitors.** `-m` builds one picture for the full layout, then cuts one file for
  each monitor. Different sizes and `xrandr` positions are fine.
- **Repeatable.** The same seed and options give the same picture. Change only the palette and keep the
  layout.
- **One binary.** SVG output needs nothing else. PNG output needs one SVG converter.

## Gallery

All 14 styles in the `dusk` palette:

<p align="center">
  <img alt="A grid of 14 wallpapers in dark blue, violet, pink, orange and yellow: waves, peaks, scene, lowpoly, contours, rings, rays, stripes, tiles, gradient, mesh, blobs, dots and shape" src="examples/styles.png" width="100%">
</p>

One `scene` across three monitors of different sizes:

<p align="center">
  <img alt="A landscape with a sky gradient, a sun and layered hills, split across a large, a small and a portrait monitor" src="examples/multi-monitor.png" width="100%">
</p>

The 11 single shapes on a three-monitor layout:

<p align="center">
  <img alt="Circle, ring, blob, triangle, square, diamond, hexagon, star, moon, arch and sunrise, each on a plain background" src="examples/shapes-multi-monitor.png" width="100%">
</p>

The four effects on the same picture:

<p align="center">
  <img alt="The same picture without effects, then with feather, blur, vignette and grain" src="examples/effects.png" width="100%">
</p>

Six palettes on six layouts:

<p align="center">
  <img alt="Six wallpapers, each in a different palette and monitor layout" src="examples/themes-and-layouts.png" width="100%">
</p>

## Install

There are no releases yet. Build it from source.

<details open>
<summary><b>From source</b> (Go 1.27 or newer)</summary>

```sh
git clone https://github.com/0mega24/wallforge && cd wallforge
make build                    # ./bin/wallforge
```

</details>

<details>
<summary><b>go install</b></summary>

```sh
go install github.com/0mega24/wallforge@latest
```

While the repo is private, set `GOPRIVATE=github.com/0mega24/*` first.

</details>

<details>
<summary><b>PNG output</b>: an SVG converter</summary>

SVG output needs only the binary. For PNG output, wallforge uses the first converter that it finds:

1. `rsvg-convert` (package `librsvg`). This is the tested converter.
2. `resvg`
3. `inkscape`
4. `magick` (ImageMagick 7)

The other converters get the same SVG, but their results are not checked.

```sh
sudo pacman -S librsvg        # Arch, Artix
nix-shell -p librsvg          # Nix
```

</details>

## Quick start

```sh
# A 4K SVG with layered waves
wallforge 141b3c 3a2a6b 7b3f8c c9507f f2865e f8c773 -s 3840x2160 -o wall.svg

# A PNG in a different style
wallforge 141b3c 3a2a6b 7b3f8c c9507f f2865e f8c773 -s 2560x1440 -t scene -o wall.png

# Colours from a file, all styles at once
wallforge - -t all -o out/wall.png < palettes/dusk.txt

# One picture across two monitors, then set it with feh
wallforge - -m 2560x1440 1920x1080 -t lowpoly -o wall.png < palettes/nord.txt
feh --bg-fill wall-1.png wall-2.png
```

The tool prints one line for each file: path, size, style and seed. Keep the seed if you want the same
picture again.

## Colours

- Give colours as hex values: `1e1e2e`, `#1e1e2e` or the short form `#abc`.
- Put a space or a comma between colours. `'#282828,#cc241d'` is one argument with two colours.
- A `-` reads colours from standard input. The tool takes each hex value that it finds in the text.
- `--sort` puts the colours in dark-to-light order before use.

How the tool uses the colours:

- **Order is important.** In most styles, the first colour is the background. In `waves`, `peaks`,
  `gradient` and `lowpoly`, the picture goes through the colours in the order that you give.
- **One colour** becomes five shades of that colour (two darker, two lighter).
- **A good palette** is one ramp from dark to light. Colours with no relation give a busy picture.

## Styles

Select a style with `-t`. `-t random` selects one from the seed. `-t all` makes all 14, as
`NAME-waves.png`, `NAME-peaks.png`, and so on.

| Style | What you get | Options that change it | Feather |
|---|---|---|:---:|
| `waves` | Layers with smooth wave edges | `--layers`, `--dir` | yes |
| `peaks` | Layers with jagged edges | `--layers`, `--dir` | yes |
| `scene` | Sky gradient, sun or moon, stars, layered hills | `--horizon`, `--layers`, `--density` (stars) | yes |
| `lowpoly` | Triangles with a colour gradient | `--density` (cells on the long side) | no |
| `contours` | One irregular shape in rings, as on a map | `--layers` | yes |
| `rings` | Concentric circles from a random point | `--layers` | yes |
| `rays` | Wedges from one point | `--layers` | yes |
| `stripes` | Bands at an angle | `--angle`, `--layers` | yes |
| `tiles` | Grid of squares with circles, quarter circles and triangles | `--density` (cells on the short side) | no |
| `gradient` | Smooth linear or radial gradient | `--angle` (linear only) | no |
| `mesh` | Large soft colour areas with a strong blur | `--density` (number of areas) | no |
| `blobs` | Large irregular shapes on a plain background | `--density` (number of blobs) | yes |
| `dots` | Many circles of different sizes | `--density` (number of dots) | yes |
| `shape` | One shape on a plain background | see [Single shapes](#single-shapes) | yes |

- **`waves`, `peaks`.** The default number of layers is the number of colours minus one, at least
  three. With four or more colours, each band gets one of your colours. Otherwise the tool mixes
  colours to get the correct number. `--dir top|left|right|random` sets the side that the layers come from.
- **`scene`.** The sky goes through all the colours from the top to the horizon. The hills use the
  first part of the palette and become darker to the front, so a dark-to-light ramp works best (or use
  `--sort`). `--horizon 46` puts the horizon at 46% from the top. `--density 0` removes the stars.
- **`gradient`.** Without `--angle`, the tool sometimes makes a radial gradient. With `--angle`, it is
  always linear.
- **`mesh`.** The first colour is the background. This style has its own blur, so `--feather` has no
  effect on it.
- **`blobs`, `dots`, `shape`.** The first colour is the background. The other colours are for the shapes.

### Single shapes

`-t shape` puts one shape on a plain background.

```sh
wallforge 1e1e2e 89b4fa cba6f7 f5c2e7 -t shape --shape moon -o moon.png
```

| Option | Function | Default |
|---|---|---|
| `--shape NAME` | `circle`, `ring`, `blob`, `triangle`, `square`, `diamond`, `hexagon`, `star`, `moon`, `arch`, `sunrise` or `random` | `random` |
| `--shape-size PCT` | Size as a percentage of the short side | `50` |
| `--place` | `center`, `random`, or `X,Y` as percentages of the full picture | `center` |
| `--fill gradient` | Smooth gradient through colours 2 to the last | default |
| `--fill bands` | Equal colour bands with hard edges, as on a flag | |
| `--angle DEG` | Direction of the gradient or the bands. `90` is top to bottom | `90` |
| `--nest N` | N copies of the shape, one in the other, each in the next colour | `1` |

- With only two colours, the shape gets the second colour as a plain fill.
- `sunrise` is a disc that comes up from the bottom edge. `--place X,Y` changes only its horizontal position.
- `--nest` uses plain colours, so `--fill` has no effect with `--nest 2` or more.
- On the `moon`, the bands turn with the shape.

## Effects

All effects are optional. You can use them together and with each style.

| Option | Function | Value |
|---|---|---|
| `--feather PCT` | A soft edge on each shape | Percentage of the short side, for example `1.5` |
| `--blur PCT` | A blur on the full picture | Percentage of the short side, for example `2` |
| `--vignette [N]` | Dark edges | Strength 0 to 1. `0.5` if you give no value |
| `--vignette-color HEX` | Colour of the vignette | Default: black |
| `--grain [N]` | Noise texture | Strength 0 to 1. `0.15` if you give no value |

- Feather and blur sizes are a percentage of the short side, so the picture looks the same at 1080p and at 4K.
- Feather has no effect on `lowpoly`, `tiles`, `mesh` and `gradient`.
- The vignette and the grain go on top of the picture. Blur does not change them.
- The grain has a fixed size in pixels. It does not become larger at a higher resolution.

## Multi-monitor mode

`-m` (or `--monitors`) makes one picture across all your monitors and cuts it into one file for each
monitor. The picture continues from one monitor to the next.

```sh
wallforge - -m 2560x1440 1920x1080 1080x1920 -t scene -o wall.png < palettes/dusk.txt
```

This writes `wall-1.png`, `wall-2.png` and `wall-3.png` (one for each monitor, in the order that you
gave), and `wall-span.png` (the full picture).

| Layout | How | Example |
|---|---|---|
| Simple | Resolutions from left to right. `--align top\|center\|bottom` sets the vertical position of the smaller monitors (default `top`, as xrandr) | `-m 2560x1440 1920x1080` |
| Exact | Add the `+X+Y` position that `xrandr` shows, for all monitors or for none | `-m 3840x2160+0+0 3840x2160+3840+0 2560x1440+640+2160` |

- `-s` has no effect with `-m`. The size comes from the monitors.
- Areas of the span file that are not on a monitor also get picture data.
- Effect sizes use the short side of the full picture, not of one monitor.
- For `-t shape`, `center` is the centre of the full picture, which can be on the gap between two
  monitors. Use `--place X,Y` to put the shape on one monitor.

## Seeds

- `--seed TEXT` makes the picture repeatable. The seed can be a number or a word.
- Without `--seed`, the tool uses a random number and prints it.
- Each style uses the seed in a different way, so one seed gives 14 different layouts with `-t all`.
- These change the layout for the same seed: the number of colours, the resolution ratio, and
  `--feather` or `--blur` (the tool draws on a larger canvas for these two).
- These do not change the layout: the colour values, `--vignette` and `--grain`.

## Option reference

```
wallforge [options] COLOUR [COLOUR ...]
```

| Option | Default | Function |
|---|---|---|
| `COLOUR ...` | | Hex colours, or `-` to read from standard input |
| `-s`, `--size WxH` | `1920x1080` | Output resolution |
| `-m`, `--monitors WxH[+X+Y] ...` | | Multi-monitor mode |
| `--align top\|center\|bottom` | `top` | Vertical alignment for `-m` without positions |
| `-t`, `--style NAME` | `waves` | A style name, `random` or `all` |
| `-o`, `--output FILE` | `wallpaper.svg` | Output file, `.svg` or `.png`. The tool makes the folder |
| `--seed TEXT` | random | Seed for a repeatable picture |
| `--sort` | off | Sort colours from dark to light |
| `-h`, `--help` | | Show the help text |
| `--feather PCT` | `0` | Soft edge on each shape |
| `--blur PCT` | `0` | Blur on the full picture |
| `--vignette [0-1]` | `0` | Dark edges |
| `--vignette-color HEX` | `000000` | Vignette colour |
| `--grain [0-1]` | `0` | Noise texture |
| `--layers N` | by style | Number of layers, bands, rings or rays |
| `--density N` | by style | `lowpoly`, `tiles`: cells. `blobs`, `dots`, `mesh`: shapes. `scene`: stars |
| `--angle DEG` | by style | Angle for `stripes`, `gradient` and the `shape` fill |
| `--horizon PCT` | random, 50 to 66 | `scene`: horizon height from the top |
| `--dir SIDE` | `bottom` | `waves`, `peaks`: `bottom`, `top`, `left`, `right` or `random` |
| `--shape NAME` | `random` | `shape`: which shape |
| `--shape-size PCT` | `50` | `shape`: size |
| `--fill gradient\|bands` | `gradient` | `shape`: fill type |
| `--nest N` | `1` | `shape`: number of nested copies |
| `--place center\|random\|X,Y` | `center` | `shape`: position |

<details>
<summary><b>Recipes</b></summary>

```sh
# Dusk landscape, soft edges, light vignette
wallforge - -s 3840x2160 -t scene --feather 0.15 --vignette 0.3 -o dusk.png < palettes/dusk.txt

# Soft abstract background with film grain
wallforge - -s 3840x2160 -t mesh --grain 0.12 -o mesh.png < palettes/rose-pine.txt

# Moon on a dark background
wallforge 1e1e2e 89b4fa cba6f7 f5c2e7 -t shape --shape moon --feather 0.2 --vignette -o moon.png

# Nested hexagons
wallforge - -t shape --shape hexagon --nest 4 --shape-size 62 --feather 0.5 -o hex.png < palettes/glacier.txt

# A flag as colour bands on a shape (first colour is the background)
wallforge 20222c 5bcefa f5a9b8 ffffff f5a9b8 5bcefa -t shape --shape circle --fill bands -o flag.png

# Wave layers that come from the left side
wallforge - -t waves --dir left -o side.png < palettes/nord.txt

# Try many seeds, then keep the one you like
for s in 1 2 3 4 5 6; do wallforge - -t blobs --seed $s -o try/blobs-$s.png < palettes/dracula.txt; done

# Two 4K monitors side by side, and a 2560x1440 monitor below the left one
wallforge - -m 3840x2160+0+0 3840x2160+3840+0 2560x1440+640+2160 \
    -t scene --horizon 46 -o wall.png < palettes/kanagawa-mono.txt
```

</details>

<details>
<summary><b>Palette files</b></summary>

The `palettes/` folder has 12 example palettes, one hex value on each line.

| File | Colours |
|---|---|
| `dusk.txt` | Dark blue to violet, pink, orange and yellow |
| `ember.txt` | Dark brown to red, orange and gold |
| `glacier.txt` | Dark blue to light ice blue |
| `kanagawa-mono.txt` | The Kanagawa ink greys, one violet-grey and cream |
| `catppuccin-mocha.txt` | Three dark colours, then blue, lavender, mauve and pink |
| `nord.txt`, `tokyo-night.txt`, `gruvbox.txt`, `rose-pine.txt`, `everforest.txt`, `dracula.txt`, `solarized-dark.txt` | A selection from each theme |

- `dusk`, `ember` and `glacier` are original palettes.
- The other files are selections from public themes, not the full themes. Most of the hex values are
  from memory. Compare them with the official palette if the exact values are important to you.
- **A palette file must contain only hex values.** Words such as `facade`, `decade`, `bad` or `add` look
  like hex colours, so do not put comments or names in the file.

</details>

## How it works

- **Colour.** golor converts the colours to OKLab. The tool mixes them there and converts back to sRGB.
  Gradients get more colour stops, so a normal sRGB renderer shows the OKLab mix.
- **Smooth curves.** Waves and blobs are Catmull-Rom splines, written as cubic Bezier curves.
- **No seams.** Triangles in `lowpoly` have a thin outline in their fill colour, and bands overlap a
  little. This prevents thin gaps between shapes.
- **Soft edges at the border.** With `--feather` or `--blur`, the tool draws on a larger canvas and shows
  only the middle, so the soft edges do not fade at the picture border.
- **Filters.** Feather and blur are SVG Gaussian blur filters. Grain is an SVG turbulence filter with an
  overlay blend. Filters use sRGB colour interpolation.
- **Multi-monitor.** One picture for the full layout. Each monitor file is a different view box on it.

| File | What it has |
|---|---|
| [main.go](main.go) | Command line, monitor layout, output loop |
| [palette.go](palette.go) | Hex parsing and OKLab mixes with golor |
| [styles.go](styles.go) | The 14 styles and 11 shapes |
| [svg.go](svg.go) | Path helpers, the seeded random source, effects and the SVG document |
| [png.go](png.go) | PNG output through an external converter |

To add a style, write a `styleFn` in `styles.go` that returns a list of SVG strings, and add it to the
`styles` table. Put `featherMark` in a shape tag where the feather filter can go.

## Known limits

- **SVG with feather or blur in librsvg viewers.** `rsvg-convert` cuts filter input at the visible area,
  which makes the borders fade. For PNG output, the tool renders the larger canvas and crops it. An SVG
  that you open directly in a librsvg viewer (for example through feh) can show faded borders. Browsers
  show it correctly. Use PNG output if you see this.
- **Grain in other renderers.** A renderer without the overlay blend shows a grey layer on top.
- **Converters.** Only `rsvg-convert` is tested for PNG output.
- **Multi-monitor.** No bezel or pixel-density correction. A monitor file can differ from the same area
  of the span file in a very small number of pixels, probably from the grain. You cannot see it.
- **`rays` and `stripes`** look harsh with many colours. Use fewer colours.
- **Dark palettes.** With many dark colours, `mesh` is almost black and a `shape` with a gradient fill
  fades into the background. Give the background colour and the bright colours only.

## Related tools

- [themer](https://github.com/themerdev/themer): themes and SVG wallpapers from a colour set.
- [wally-rs](https://lib.rs/crates/wally-rs): a Rust wallpaper generator with named palettes.
- [Haikei](https://haikei.app): a web tool for SVG waves, blobs and low-poly backgrounds.
- [Trianglify](https://github.com/ivesia/trianglify): the well-known low-poly library. wallforge does not
  use its code.
- [Superpaper](https://pypi.org/project/superpaper/1.2.0): a multi-monitor wallpaper manager with bezel
  and pixel-density correction.

## Contributing

```sh
make build       # ./bin/wallforge
make test        # go test with the race detector
make check       # gofmt check, go vet and tests: the merge check
```

The tests compare the OKLab mixes with values from the Python `wallgen`, check that every style gives
well-formed SVG with all effects, and check that a seed repeats. Commit titles use Conventional Commits.

## License

No license yet. Until one is added, all rights are reserved.
