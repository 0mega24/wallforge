# wallforge

A vector wallpaper generator. You give it a set of colours and a resolution.
It gives you an SVG file (true vector) or a PNG file at that resolution.

- One Go binary. Colour maths from [golor](https://github.com/0mega24/golor).
- 14 styles and 11 single shapes.
- 4 effects: feather, blur, vignette and grain.
- Multi-monitor mode: one seamless picture across monitors of different sizes.
- Repeatable: the same seed and options give the same picture.

![All 14 styles in the dusk palette](examples/styles.png)

## Contents

1. [Quick start](#quick-start)
2. [Requirements](#requirements)
3. [Colours](#colours)
4. [Output](#output)
5. [Styles](#styles)
6. [Single shapes](#single-shapes)
7. [Effects](#effects)
8. [Multi-monitor mode](#multi-monitor-mode)
9. [Seeds](#seeds)
10. [Option reference](#option-reference)
11. [Recipes](#recipes)
12. [Palette files](#palette-files)
13. [How it works](#how-it-works)
14. [Known limits](#known-limits)
15. [Related tools](#related-tools)

## Quick start

```sh
# A 4K SVG with layered waves
wallforge 141b3c 3a2a6b 7b3f8c c9507f f2865e f8c773 -s 3840x2160 -o wall.svg

# A PNG in a different style
wallforge 141b3c 3a2a6b 7b3f8c c9507f f2865e f8c773 -s 2560x1440 -t scene -o wall.png

# Colours from a file, all styles at once
wallforge - -t all -o out/wall.png < palettes/dusk.txt

# One picture across two monitors
wallforge - -m 2560x1440 1920x1080 -t lowpoly -o wall.png < palettes/nord.txt
```

## Requirements

| Output | What you need |
|---|---|
| SVG | The `wallforge` binary only. |
| PNG | The binary and one SVG converter (see below). |

For PNG output, the tool uses the first converter that it finds, in this order:

1. `rsvg-convert` (package `librsvg`). This is the tested converter.
2. `resvg`
3. `inkscape`
4. `magick` (ImageMagick 7)

Only `rsvg-convert` is tested. The other converters get the same SVG, but
their results are not checked.

Build: `make build` (writes `bin/wallforge`), or `go install github.com/0mega24/wallforge@latest`.
On NixOS: `nix-shell -p go librsvg`.

## Colours

- Give colours as hex values: `1e1e2e`, `#1e1e2e` or the short form `#abc`.
- Put a space or a comma between colours. `'#282828,#cc241d'` is one argument
  with two colours.
- A `-` reads colours from standard input. The tool takes each hex value that
  it finds in the text.
- `--sort` puts the colours in dark-to-light order before use.

How the tool uses the colours:

- **Order is important.** In most styles, the first colour is the background.
  In `waves`, `peaks`, `gradient` and `lowpoly`, the picture goes through the
  colours in the order that you give.
- **One colour** becomes five shades of that colour (two darker, two lighter).
- **Colour mixes use OKLab.** This gives smooth mixes without grey or muddy
  steps between two bright colours.

A good palette has one colour ramp from dark to light. A set of colours with
no relation gives a busy picture. See [Palette files](#palette-files) for
examples.

## Output

- `-o NAME.svg` writes an SVG file. `-o NAME.png` writes a PNG file. The
  default is `wallpaper.svg`.
- `-s WIDTHxHEIGHT` sets the resolution. The default is `1920x1080`.
- The tool makes the output folder if it does not exist.
- With `-t all`, the tool writes one file for each style:
  `NAME-waves.png`, `NAME-peaks.png`, and so on.
- The tool prints one line for each file: path, size, style and seed. Keep
  the seed if you want the same picture again.

## Styles

Select a style with `-t`. `-t random` selects one from the seed. `-t all`
makes all 14.

| Style | What you get | Options that change it | Feather |
|---|---|---|---|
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

Notes on the styles:

- **`waves` and `peaks`.** The default number of layers is the number of
  colours minus one, with a minimum of three. With four or more colours, each
  band then gets one of your colours. With fewer colours, or with a different
  `--layers` value, the tool mixes colours to get the correct number. `--dir top|left|right|random` sets the side that the
  layers come from.
- **`scene`.** The sky goes through all the colours from the top to the
  horizon. The hills use the first part of the palette and become darker to
  the front. Thus the best input is a dark-to-light ramp (or use `--sort`).
  `--horizon 46` puts the horizon at 46% from the top. `--density 0` removes
  the stars.
- **`gradient`.** Without `--angle`, the tool sometimes makes a radial
  gradient. With `--angle`, the gradient is always linear.
- **`mesh`.** The first colour is the background. This style has its own
  blur, so `--feather` has no effect on it.
- **`blobs`, `dots`, `shape`.** The first colour is the background. The other
  colours are for the shapes.

## Single shapes

`-t shape` puts one shape on a plain background.

```sh
wallforge 1e1e2e 89b4fa cba6f7 f5c2e7 -t shape --shape moon -o moon.png
```

![The 11 shapes, shown on a three-monitor layout](examples/shapes-multi-monitor.png)

| Option | Function | Default |
|---|---|---|
| `--shape NAME` | `circle`, `ring`, `blob`, `triangle`, `square`, `diamond`, `hexagon`, `star`, `moon`, `arch`, `sunrise` or `random` | `random` |
| `--shape-size PCT` | Size as a percentage of the short side | `50` |
| `--place` | `center`, `random`, or `X,Y` as percentages of the full picture | `center` |
| `--fill gradient` | Smooth gradient through colours 2 to the last | default |
| `--fill bands` | Equal colour bands with hard edges, as on a flag | |
| `--angle DEG` | Direction of the gradient or the bands. `90` is top to bottom | `90` |
| `--nest N` | N copies of the shape, one in the other, each in the next colour | `1` |

Notes:

- With only two colours, the shape gets the second colour as a plain fill.
- `sunrise` is a disc that comes up from the bottom edge. Its vertical
  position is fixed. `--place X,Y` changes only its horizontal position.
- `--nest` uses plain colours, so `--fill` has no effect with `--nest 2` or more.
- On the `moon`, the bands turn with the shape.

## Effects

All effects are optional. You can use them together and with each style.

![The effects on the same picture](examples/effects.png)

| Option | Function | Value |
|---|---|---|
| `--feather PCT` | A soft edge on each shape | Percentage of the short side, for example `1.5` |
| `--blur PCT` | A blur on the full picture | Percentage of the short side, for example `2` |
| `--vignette [N]` | Dark edges | Strength 0 to 1. `0.5` if you give no value |
| `--vignette-color HEX` | Colour of the vignette | Default: black |
| `--grain [N]` | Noise texture | Strength 0 to 1. `0.15` if you give no value |

Notes:

- Feather and blur sizes are a percentage of the short side. Thus the picture
  looks the same at 1080p and at 4K.
- Feather has no effect on `lowpoly`, `tiles`, `mesh` and `gradient`.
- The vignette and the grain go on top of the picture. Blur does not change them.
- The grain has a fixed size in pixels. It does not become larger at a higher
  resolution.

## Multi-monitor mode

`-m` (or `--monitors`) makes one picture across all your monitors and cuts it
into one file for each monitor. The picture continues from one monitor to the
next.

![One picture on three monitors of different sizes](examples/multi-monitor.png)

```sh
wallforge - -m 2560x1440 1920x1080 1080x1920 -t scene -o wall.png < palettes/dusk.txt
```

This writes:

- `wall-1.png`, `wall-2.png`, `wall-3.png`: one file for each monitor, in the
  order that you gave.
- `wall-span.png`: the full picture across all monitors.

**Simple layout.** Give the resolutions from left to right. The tool puts the
monitors side by side. `--align top|center|bottom` sets the vertical position
of the smaller monitors. The default is `top`, the same as xrandr.

**Exact layout.** Add the position of each monitor as `+X+Y`. These are the
values that `xrandr` shows. Give the position for all monitors or for none.

```sh
# Two 4K monitors side by side, and a 2560x1440 monitor below the left one
wallforge - -m 3840x2160+0+0 3840x2160+3840+0 2560x1440+640+2160 \
    -t scene --horizon 46 -o wall.png < palettes/kanagawa-mono.txt
```

**Set the wallpaper.** With feh, give one file for each monitor in monitor order:

```sh
feh --bg-fill wall-1.png wall-2.png wall-3.png
```

Notes:

- `-s` has no effect with `-m`. The size comes from the monitors.
- Areas of the span file that are not on a monitor also get picture data.
- Effect sizes use the short side of the full picture, not of one monitor.
- For `-t shape`, `center` is the centre of the full picture. This can be on
  the gap between two monitors. Use `--place X,Y` to put the shape on one monitor.
- The tool does not correct for bezel width or for different pixel densities.

![Six palettes on six layouts](examples/themes-and-layouts.png)

## Seeds

- Seeds from the Python `wallgen` give different pictures in wallforge (the
  random number generator is different).
- `--seed TEXT` makes the picture repeatable. The seed can be a number or a word.
- Without `--seed`, the tool uses a random number and prints it.
- Each style uses the seed in a different way. Thus one seed gives 14
  different layouts with `-t all`.
- These things change the layout for the same seed: the number of colours, the
  resolution ratio, and `--feather` or `--blur` (the tool draws on a larger
  canvas for these two).
- These things do not change the layout: the colour values, `--vignette` and
  `--grain`. Thus you can keep a layout and change only the palette, if the
  number of colours stays the same.

## Option reference

```
wallforge [options] COLOUR [COLOUR ...]
```

**General**

| Option | Default | Function |
|---|---|---|
| `COLOUR ...` | | Hex colours, or `-` to read from standard input |
| `-s`, `--size WxH` | `1920x1080` | Output resolution |
| `-m`, `--monitors WxH[+X+Y] ...` | | Multi-monitor mode |
| `--align top\|center\|bottom` | `top` | Vertical alignment for `-m` without positions |
| `-t`, `--style NAME` | `waves` | A style name, `random` or `all` |
| `-o`, `--output FILE` | `wallpaper.svg` | Output file, `.svg` or `.png` |
| `--seed TEXT` | random | Seed for a repeatable picture |
| `--sort` | off | Sort colours from dark to light |
| `-h`, `--help` | | Show the help text |

**Effects**

| Option | Default | Function |
|---|---|---|
| `--feather PCT` | `0` | Soft edge on each shape |
| `--blur PCT` | `0` | Blur on the full picture |
| `--vignette [0-1]` | `0` | Dark edges |
| `--vignette-color HEX` | `000000` | Vignette colour |
| `--grain [0-1]` | `0` | Noise texture |

**Shape options**

| Option | Default | Function |
|---|---|---|
| `--layers N` | by style | Number of layers, bands, rings or rays |
| `--density N` | by style | `lowpoly`, `tiles`: cells. `blobs`, `dots`, `mesh`: number of shapes. `scene`: number of stars |
| `--angle DEG` | by style | Angle for `stripes`, `gradient` and the `shape` fill |
| `--horizon PCT` | random, 50 to 66 | `scene`: horizon height from the top |
| `--dir SIDE` | `bottom` | `waves`, `peaks`: `bottom`, `top`, `left`, `right` or `random` |
| `--shape NAME` | `random` | `shape`: which shape |
| `--shape-size PCT` | `50` | `shape`: size |
| `--fill gradient\|bands` | `gradient` | `shape`: fill type |
| `--nest N` | `1` | `shape`: number of nested copies |
| `--place center\|random\|X,Y` | `center` | `shape`: position |

## Recipes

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

# All styles for a palette, as SVG
wallforge - -t all -o svg/wall.svg < palettes/tokyo-night.txt
```

## Palette files

The `palettes/` folder has 12 example palettes. Each file has one hex value on
each line.

| File | Colours |
|---|---|
| `dusk.txt` | Dark blue to violet, pink, orange and yellow |
| `ember.txt` | Dark brown to red, orange and gold |
| `glacier.txt` | Dark blue to light ice blue |
| `kanagawa-mono.txt` | The Kanagawa ink greys, one violet-grey and cream |
| `catppuccin-mocha.txt` | Three dark colours, then blue, lavender, mauve and pink |
| `nord.txt`, `tokyo-night.txt`, `gruvbox.txt`, `rose-pine.txt`, `everforest.txt`, `dracula.txt`, `solarized-dark.txt` | A selection from each theme |

Notes:

- `dusk`, `ember` and `glacier` are original palettes.
- The other files are selections from public themes, not the full themes. Most
  of the hex values are from memory. Compare them with the official palette if
  the exact values are important to you.
- **A palette file must contain only hex values.** The tool takes each word
  that looks like a hex colour. Words such as `facade`, `decade`, `bad` or
  `add` look like hex colours, so do not put comments or names in the file.

## How it works

- **Vector output.** Each picture is a small set of SVG paths, circles and
  rectangles. The PNG is a render of that SVG at the output size.
- **Smooth curves.** Waves and blobs are Catmull-Rom splines, written as
  cubic Bezier curves.
- **Colour.** The tool uses golor to convert the colours to OKLab, mixes them there, and
  converts back to sRGB. Gradients get more colour stops so that a normal sRGB
  renderer shows the OKLab mix.
- **No seams.** Triangles in `lowpoly` have a thin outline in their fill
  colour, and bands have a small overlap. This prevents thin gaps between shapes.
- **Soft edges at the border.** With `--feather` or `--blur`, the tool draws
  on a larger canvas and shows only the middle. Thus the soft edges do not
  fade at the picture border.
- **Filters.** Feather and blur are SVG Gaussian blur filters. Grain is an SVG
  turbulence filter with an overlay blend. Filters use sRGB colour interpolation.
- **Multi-monitor.** The tool builds one picture for the full layout. Each
  monitor file is a different view box on the same picture.

To add a style, write a `styleFn` in `styles.go` that returns a list of SVG
strings, and add it to the `styles` table. Put `featherMark` in a shape tag
where the feather filter can go.

## Known limits

- **SVG with feather or blur in librsvg viewers.** `rsvg-convert` cuts filter
  input at the visible area, which makes the borders fade. For PNG output, the
  tool goes around this: it renders the larger canvas and crops it. An SVG
  file that you open directly in a librsvg viewer (for example through feh)
  can show faded borders. Browsers show it correctly. Use PNG output if you
  see this.
- **Grain in other renderers.** The grain uses an overlay blend. A renderer
  without support for this blend shows a grey layer on top of the picture.
- **Converters.** Only `rsvg-convert` is tested for PNG output.
- **Multi-monitor exactness.** In one test, a monitor file was different from
  the same area of the span file in approximately 0.14% of its pixels. The
  cause is not known. The grain is the probable cause. The difference is not
  visible.
- **No bezel or pixel-density correction** in multi-monitor mode.
- **Palette files** must contain only hex values (see above).
- **`rays` and `stripes`** look harsh with many colours. Use fewer colours.
- **Dark palettes.** With many dark colours, `mesh` is almost black and a
  `shape` with a gradient fill fades into the background. Give the background
  colour and the bright colours only.
- **No licence file is included.** Add one before you publish the tool.

## Related tools

- [themer](https://github.com/themerdev/themer): makes themes and SVG
  wallpapers from a colour set.
- [wally-rs](https://lib.rs/crates/wally-rs): a Rust wallpaper generator with
  named palettes.
- [Haikei](https://haikei.app): a web tool for SVG waves, blobs and low-poly
  backgrounds.
- [Trianglify](https://github.com/ivesia/trianglify): the well-known low-poly
  library. wallforge does not use its code.
- [Superpaper](https://pypi.org/project/superpaper/1.2.0): a multi-monitor
  wallpaper manager with bezel and pixel-density correction.
