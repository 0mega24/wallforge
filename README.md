<p align="center">
  <b>Wallpapers from your colour palette.</b><br>
  Give it a set of hex colours and a resolution. Get a true vector SVG or a PNG at that size.<br>
  14 styles, 11 shapes, 4 effects, and one seamless picture across all your monitors.
</p>

<p align="center">
  <a href="#gallery"><img alt="status: experimental" src="https://img.shields.io/badge/status-experimental-ca9561?style=flat-square&labelColor=141126"></a>
  <a href="go.mod"><img alt="Go 1.27" src="https://img.shields.io/badge/Go-1.27-72bbdf?style=flat-square&logo=go&logoColor=white&labelColor=141126"></a>
  <a href="https://github.com/0mega24/golor"><img alt="colour: golor" src="https://img.shields.io/badge/colour-golor-529cbe?style=flat-square&labelColor=141126"></a>
  <a href="#license"><img alt="license: none yet" src="https://img.shields.io/badge/license-none%20yet-68949d?style=flat-square&labelColor=141126"></a>
</p>

<p align="center">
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

## Gallery

Every picture here comes from `make gallery` ([docs/gallery/make.sh](docs/gallery/make.sh)). The colours
come from eight wallpapers.

### Palettes

Each palette is the output of `golor palette WALLPAPER -n 7 --algorithm kmeans`
([golor](https://github.com/0mega24/golor)), sorted from dark to light, without near duplicates.

| Palette | Colours | From a wallpaper of |
|---|---|---|
| [`forest`](palettes/forest.txt) | <img alt="forest colours" src="docs/gallery/palette-forest.svg" height="18"> | A blue forest at night |
| [`nightcat`](palettes/nightcat.txt) | <img alt="nightcat colours" src="docs/gallery/palette-nightcat.svg" height="18"> | A cat on a city balcony at night |
| [`sunset`](palettes/sunset.txt) | <img alt="sunset colours" src="docs/gallery/palette-sunset.svg" height="18"> | A red sunset over a city |
| [`dawn`](palettes/dawn.txt) | <img alt="dawn colours" src="docs/gallery/palette-dawn.svg" height="18"> | Pink dawn over mountains |
| [`emerald`](palettes/emerald.txt) | <img alt="emerald colours" src="docs/gallery/palette-emerald.svg" height="18"> | A green fairy-tale city under a rainbow |
| [`ridge`](palettes/ridge.txt) | <img alt="ridge colours" src="docs/gallery/palette-ridge.svg" height="18"> | An orange ridge in silhouette |
| [`mono`](palettes/mono.txt) | <img alt="mono colours" src="docs/gallery/palette-mono.svg" height="18"> | A grey city in black and white |
| [`neon`](palettes/neon.txt) | <img alt="neon colours" src="docs/gallery/palette-neon.svg" height="18"> | Teal and red character art |

### Styles

<table>
  <tr>
    <td align="center"><img alt="waves style: layers with smooth wave edges, in the sunset palette" src="docs/gallery/style-waves.png" width="260"><br><code>waves</code> · sunset</td>
    <td align="center"><img alt="peaks style: layers with jagged edges, in the ridge palette" src="docs/gallery/style-peaks.png" width="260"><br><code>peaks</code> · ridge</td>
    <td align="center"><img alt="scene style: sky, sun, stars and hills, in the dawn palette" src="docs/gallery/style-scene.png" width="260"><br><code>scene</code> · dawn</td>
  </tr>
  <tr>
    <td align="center"><img alt="lowpoly style: triangles with a colour gradient, in the forest palette" src="docs/gallery/style-lowpoly.png" width="260"><br><code>lowpoly</code> · forest</td>
    <td align="center"><img alt="contours style: one shape in rings, as on a map, in the nightcat palette" src="docs/gallery/style-contours.png" width="260"><br><code>contours</code> · nightcat</td>
    <td align="center"><img alt="rings style: concentric circles, in the neon palette" src="docs/gallery/style-rings.png" width="260"><br><code>rings</code> · neon</td>
  </tr>
  <tr>
    <td align="center"><img alt="rays style: wedges from one point, in the sunset palette" src="docs/gallery/style-rays.png" width="260"><br><code>rays</code> · sunset</td>
    <td align="center"><img alt="stripes style: bands at an angle, in the dawn palette" src="docs/gallery/style-stripes.png" width="260"><br><code>stripes</code> · dawn</td>
    <td align="center"><img alt="tiles style: grid of geometric tiles, in the emerald palette" src="docs/gallery/style-tiles.png" width="260"><br><code>tiles</code> · emerald</td>
  </tr>
  <tr>
    <td align="center"><img alt="gradient style: linear or radial gradient, in the sunset palette" src="docs/gallery/style-gradient.png" width="260"><br><code>gradient</code> · sunset</td>
    <td align="center"><img alt="mesh style: soft colour areas with a blur, in the forest palette" src="docs/gallery/style-mesh.png" width="260"><br><code>mesh</code> · forest</td>
    <td align="center"><img alt="blobs style: irregular shapes, in the emerald palette" src="docs/gallery/style-blobs.png" width="260"><br><code>blobs</code> · emerald</td>
  </tr>
  <tr>
    <td align="center"><img alt="dots style: circles of different sizes, in the neon palette" src="docs/gallery/style-dots.png" width="260"><br><code>dots</code> · neon</td>
    <td align="center"><img alt="shape style: one shape: here the moon, in the mono palette" src="docs/gallery/style-shape.png" width="260"><br><code>shape</code> · mono</td>
  </tr>
</table>

### Shapes

`-t shape --shape NAME`, with the default gradient fill:

<table>
  <tr>
    <td align="center"><img alt="A circle with a gradient fill in the sunset palette" src="docs/gallery/shape-circle.png" width="190"><br><code>circle</code></td>
    <td align="center"><img alt="A ring with a gradient fill in the neon palette" src="docs/gallery/shape-ring.png" width="190"><br><code>ring</code></td>
    <td align="center"><img alt="A blob with a gradient fill in the emerald palette" src="docs/gallery/shape-blob.png" width="190"><br><code>blob</code></td>
    <td align="center"><img alt="A triangle with a gradient fill in the ridge palette" src="docs/gallery/shape-triangle.png" width="190"><br><code>triangle</code></td>
  </tr>
  <tr>
    <td align="center"><img alt="A square with a gradient fill in the dawn palette" src="docs/gallery/shape-square.png" width="190"><br><code>square</code></td>
    <td align="center"><img alt="A diamond with a gradient fill in the forest palette" src="docs/gallery/shape-diamond.png" width="190"><br><code>diamond</code></td>
    <td align="center"><img alt="A hexagon with a gradient fill in the emerald palette" src="docs/gallery/shape-hexagon.png" width="190"><br><code>hexagon</code></td>
    <td align="center"><img alt="A star with a gradient fill in the sunset palette" src="docs/gallery/shape-star.png" width="190"><br><code>star</code></td>
  </tr>
  <tr>
    <td align="center"><img alt="A moon with a gradient fill in the mono palette" src="docs/gallery/shape-moon.png" width="190"><br><code>moon</code></td>
    <td align="center"><img alt="A arch with a gradient fill in the dawn palette" src="docs/gallery/shape-arch.png" width="190"><br><code>arch</code></td>
    <td align="center"><img alt="A sunrise with a gradient fill in the ridge palette" src="docs/gallery/shape-sunrise.png" width="190"><br><code>sunrise</code></td>
  </tr>
</table>

### Effects

The same seed with each effect. Feather and blur draw on a larger canvas, so the layout moves a little.

<table>
  <tr>
    <td align="center"><img alt="Blobs without effects" src="docs/gallery/effect-none.png" width="260"><br>no effect</td>
    <td align="center"><img alt="Blobs with soft edges" src="docs/gallery/effect-feather.png" width="260"><br><code>--feather 1.2</code></td>
    <td align="center"><img alt="Blobs with a blur on the full picture" src="docs/gallery/effect-blur.png" width="260"><br><code>--blur 1.5</code></td>
  </tr>
  <tr>
    <td align="center"><img alt="Blobs with dark edges" src="docs/gallery/effect-vignette.png" width="260"><br><code>--vignette 0.9</code></td>
    <td align="center"><img alt="Blobs with a noise texture" src="docs/gallery/effect-grain.png" width="260"><br><code>--grain 0.5</code></td>
  </tr>
</table>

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
| `lowpoly` | Triangles with a colour gradient | `--density` (cells on the long side), `--angle` | no |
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

`-m 1280x720 960x540 540x960 --align bottom -t scene` in the `nightcat` palette:

<table>
  <tr>
    <td valign="bottom"><img alt="Monitor 1: the left part of a dusk landscape with an orange sun" src="docs/gallery/monitor-1.png" width="320"></td>
    <td valign="bottom"><img alt="Monitor 2: the middle part of the landscape" src="docs/gallery/monitor-2.png" width="240"></td>
    <td valign="bottom"><img alt="Monitor 3: the right part, in portrait" src="docs/gallery/monitor-3.png" width="135"></td>
  </tr>
  <tr>
    <td colspan="3" align="center"><img alt="The span file: the full landscape across all three monitors" src="docs/gallery/monitor-span.png" width="700"><br><code>wall-span.png</code></td>
  </tr>
</table>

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
| `--angle DEG` | by style | Angle for `stripes`, `gradient`, `lowpoly` and the `shape` fill |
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

The `palettes/` folder has 20 example palettes, one hex value on each line.

| File | Colours |
|---|---|
| `dusk.txt` | Dark blue to violet, pink, orange and yellow |
| `ember.txt` | Dark brown to red, orange and gold |
| `glacier.txt` | Dark blue to light ice blue |
| `kanagawa-mono.txt` | The Kanagawa ink greys, one violet-grey and cream |
| `catppuccin-mocha.txt` | Three dark colours, then blue, lavender, mauve and pink |
| `nord.txt`, `tokyo-night.txt`, `gruvbox.txt`, `rose-pine.txt`, `everforest.txt`, `dracula.txt`, `solarized-dark.txt` | A selection from each theme |

- `dusk`, `ember` and `glacier` are original palettes. The eight [gallery palettes](#palettes) come
  from wallpapers.
- The other files are selections from public themes, not the full themes. Most of the hex values are
  from memory. Compare them with the official palette if the exact values are important to you.
- **A palette file must contain only hex values.** Words such as `facade`, `decade`, `bad` or `add` look
  like hex colours, so do not put comments or names in the file.

</details>

## Contributing

```sh
make build       # ./bin/wallforge
make test        # go test with the race detector
make check       # gofmt check, go vet and tests: the merge check
make gallery     # render the README pictures again
```

The tests compare the OKLab mixes with values from the Python `wallgen`, check that every style gives
well-formed SVG with all effects, and check that a seed repeats. Commit titles use Conventional Commits.

## License

No license yet. Until one is added, all rights are reserved.
