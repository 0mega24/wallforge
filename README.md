<p align="center">
  <b>Wallpapers from your colour palette.</b><br>
  Give it a set of hex colours and a resolution. Get a true vector SVG or a PNG at that size.<br>
  19 styles, 11 shapes, 4 effects, and one seamless picture across all your monitors.
</p>

<p align="center">
  <a href="#styles"><img alt="status: experimental" src="https://img.shields.io/badge/status-experimental-ca9561?style=flat-square&labelColor=141126"></a>
  <a href="go.mod"><img alt="Go 1.27" src="https://img.shields.io/badge/Go-1.27-72bbdf?style=flat-square&logo=go&logoColor=white&labelColor=141126"></a>
  <a href="https://github.com/0mega24/golor"><img alt="colour: golor" src="https://img.shields.io/badge/colour-golor-529cbe?style=flat-square&labelColor=141126"></a>
  <a href="#license"><img alt="license: MIT" src="https://img.shields.io/badge/license-MIT-68949d?style=flat-square&labelColor=141126"></a>
</p>

<p align="center">
  <a href="#install">Install</a>
  &nbsp;&nbsp;|&nbsp;&nbsp;
  <a href="#quick-start">Quick start</a>
  &nbsp;&nbsp;|&nbsp;&nbsp;
  <a href="#styles">Styles</a>
  &nbsp;&nbsp;|&nbsp;&nbsp;
  <a href="#effects">Effects</a>
  &nbsp;&nbsp;|&nbsp;&nbsp;
  <a href="#multi-monitor">Multi-monitor</a>
  &nbsp;&nbsp;|&nbsp;&nbsp;
  <a href="#options">Options</a>
</p>

> [!NOTE]
> **wallforge is experimental.** Options and output can change between versions, and the same seed can
> give a different picture after an update.

## Install

Download a tarball, `.deb`, `.rpm` or pacman package from the
[releases](https://github.com/0mega24/wallforge/releases) page, or build it from source:

```sh
git clone https://github.com/0mega24/wallforge && cd wallforge
make build                                  # with Nix: ./bin/wallforge
go build -o wallforge ./cmd/wallforge       # with Go 1.27 or newer only
```

### Nix

```sh
nix run github:0mega24/wallforge -- --version   # try it
nix profile install github:0mega24/wallforge  # install it
```

The Nix package includes `rsvg-convert` for PNG output, and its palettes in `share/wallforge/palettes`.

<details>
<summary>NixOS module</summary>

```nix
# flake.nix
inputs.wallforge = {
  url = "github:0mega24/wallforge";
  inputs.nixpkgs.follows = "nixpkgs";
};

# a NixOS module with access to inputs
imports = [ inputs.wallforge.nixosModules.default ];
programs.wallforge.enable = true;
```

The flake also gives `overlays.default`, which adds `pkgs.wallforge`.

</details>

SVG output needs only the binary. PNG output needs one SVG converter: `rsvg-convert` (package
`librsvg`, the tested one), `resvg`, `inkscape` or `magick`. wallforge uses the first that it finds.

## Quick start

```sh
# A 4K SVG with layered waves
wallforge 141b3c 3a2a6b 7b3f8c c9507f f2865e f8c773 -s 3840x2160 -o wall.svg

# Colours from a file, all 19 styles at once
wallforge - -t all -o out/wall.png < palettes/sunset.txt

# One picture across two monitors, then set it with feh
wallforge - -m 2560x1440 1920x1080 -t lowpoly -o wall.png < palettes/forest.txt
feh --bg-fill wall-1.png wall-2.png
```

wallforge prints the path, size, style and seed of each file. Give the same `--seed` to get the same
picture again.

**Colours** are hex values (`1e1e2e`, `#1e1e2e`, `#abc`), separated by spaces or commas. `-` reads every
hex value from standard input, so a file in `palettes/` works. A palette file must hold only hex values:
words such as `facade` look like colours. The first colour is the background in most styles, and a
ramp from dark to light gives the best pictures (`--sort` makes one). One colour gives five shades.

## Styles

`-t NAME` selects a style, `-t random` selects one from the seed, `-t all` makes all 19. Under each
style are the options that change it.

<table>
  <tr>
    <td align="center"><img alt="waves: layers with smooth wave edges" src="docs/gallery/style-waves.png" width="260"><br><code>waves</code><br><sub>--layers --dir</sub></td>
    <td align="center"><img alt="peaks: layers with jagged edges" src="docs/gallery/style-peaks.png" width="260"><br><code>peaks</code><br><sub>--layers --dir</sub></td>
    <td align="center"><img alt="scene: sky, sun or moon, stars and hills" src="docs/gallery/style-scene.png" width="260"><br><code>scene</code><br><sub>--horizon --layers --density</sub></td>
  </tr>
  <tr>
    <td align="center"><img alt="lowpoly: triangles with a colour gradient" src="docs/gallery/style-lowpoly.png" width="260"><br><code>lowpoly</code><br><sub>--density --angle --gradient</sub></td>
    <td align="center"><img alt="contours: one shape in rings, as on a map" src="docs/gallery/style-contours.png" width="260"><br><code>contours</code><br><sub>--layers</sub></td>
    <td align="center"><img alt="rings: concentric circles" src="docs/gallery/style-rings.png" width="260"><br><code>rings</code><br><sub>--layers</sub></td>
  </tr>
  <tr>
    <td align="center"><img alt="rays: wedges from one point" src="docs/gallery/style-rays.png" width="260"><br><code>rays</code><br><sub>--layers</sub></td>
    <td align="center"><img alt="stripes: bands at an angle" src="docs/gallery/style-stripes.png" width="260"><br><code>stripes</code><br><sub>--angle --layers</sub></td>
    <td align="center"><img alt="tiles: grid of geometric tiles" src="docs/gallery/style-tiles.png" width="260"><br><code>tiles</code><br><sub>--density</sub></td>
  </tr>
  <tr>
    <td align="center"><img alt="gradient: linear or radial gradient" src="docs/gallery/style-gradient.png" width="260"><br><code>gradient</code><br><sub>--angle</sub></td>
    <td align="center"><img alt="mesh: soft colour areas with a strong blur" src="docs/gallery/style-mesh.png" width="260"><br><code>mesh</code><br><sub>--density</sub></td>
    <td align="center"><img alt="blobs: irregular shapes" src="docs/gallery/style-blobs.png" width="260"><br><code>blobs</code><br><sub>--density</sub></td>
  </tr>
  <tr>
    <td align="center"><img alt="dots: circles of different sizes" src="docs/gallery/style-dots.png" width="260"><br><code>dots</code><br><sub>--density</sub></td>
    <td align="center"><img alt="voronoi: cells around random points with a colour gradient" src="docs/gallery/style-voronoi.png" width="260"><br><code>voronoi</code><br><sub>--density --angle</sub></td>
    <td align="center"><img alt="hexagons: honeycomb with a colour gradient" src="docs/gallery/style-hexagons.png" width="260"><br><code>hexagons</code><br><sub>--density --angle</sub></td>
  </tr>
  <tr>
    <td align="center"><img alt="cubes: isometric cubes with light and dark faces" src="docs/gallery/style-cubes.png" width="260"><br><code>cubes</code><br><sub>--density --angle</sub></td>
    <td align="center"><img alt="chevrons: zigzag bands" src="docs/gallery/style-chevrons.png" width="260"><br><code>chevrons</code><br><sub>--layers</sub></td>
    <td align="center"><img alt="halftone: a grid of dots that grow along a gradient" src="docs/gallery/style-halftone.png" width="260"><br><code>halftone</code><br><sub>--density --angle --shape --rotate</sub></td>
  </tr>
  <tr>
    <td align="center"><img alt="shape: one shape, here the moon" src="docs/gallery/style-shape.png" width="260"><br><code>shape</code><br><sub>see below</sub></td>
  </tr>
</table>

`-t shape --shape NAME` puts one shape on a plain background. Colours 2 to the last fill it as a
gradient, or as flag bands with `--fill bands`. `--nest N` draws N copies, one in the other.

<table>
  <tr>
    <td align="center"><img alt="A circle with a gradient fill" src="docs/gallery/shape-circle.png" width="190"><br><code>circle</code></td>
    <td align="center"><img alt="A ring with a gradient fill" src="docs/gallery/shape-ring.png" width="190"><br><code>ring</code></td>
    <td align="center"><img alt="A blob with a gradient fill" src="docs/gallery/shape-blob.png" width="190"><br><code>blob</code></td>
    <td align="center"><img alt="A triangle with a gradient fill" src="docs/gallery/shape-triangle.png" width="190"><br><code>triangle</code></td>
  </tr>
  <tr>
    <td align="center"><img alt="A square with a gradient fill" src="docs/gallery/shape-square.png" width="190"><br><code>square</code></td>
    <td align="center"><img alt="A diamond with a gradient fill" src="docs/gallery/shape-diamond.png" width="190"><br><code>diamond</code></td>
    <td align="center"><img alt="A hexagon with a gradient fill" src="docs/gallery/shape-hexagon.png" width="190"><br><code>hexagon</code></td>
    <td align="center"><img alt="A star with a gradient fill" src="docs/gallery/shape-star.png" width="190"><br><code>star</code></td>
  </tr>
  <tr>
    <td align="center"><img alt="A moon with a gradient fill" src="docs/gallery/shape-moon.png" width="190"><br><code>moon</code></td>
    <td align="center"><img alt="A arch with a gradient fill" src="docs/gallery/shape-arch.png" width="190"><br><code>arch</code></td>
    <td align="center"><img alt="A sunrise with a gradient fill" src="docs/gallery/shape-sunrise.png" width="190"><br><code>sunrise</code></td>
  </tr>
</table>

`-t halftone --shape NAME` uses one of these shapes as the dot, and `--rotate DEG` turns each dot.

<img alt="halftone with hexagon dots turned by 30 degrees" src="docs/gallery/halftone-hexagon.png" width="390">

`--gradient radial` sends the colours out from a point instead of along a line. With `-m`, the rings
run across all your monitors as one picture:

```sh
wallforge - --sort -m 2560x1440 2560x1440 -t lowpoly --density 56 --gradient radial -o wall.png < palettes/dusk.txt
```

## Effects

All effects work together and with each style. Feather and blur are a percentage of the short side, so
a picture looks the same at 1080p and at 4K. Feather has no effect on `lowpoly`, `voronoi`,
`hexagons`, `cubes`, `tiles`, `mesh` and `gradient`.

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

## Multi-monitor

`-m` makes one picture across all your monitors and cuts one file for each monitor, plus a `-span`
file with the full picture. Give the resolutions from left to right (`--align` sets the vertical
position of smaller monitors), or add the `+X+Y` positions that `xrandr` shows.

```sh
wallforge - -m 1280x720 960x540 540x960 --align bottom -t scene -o wall.png < palettes/nightcat.txt
wallforge - -m 3840x2160+0+0 3840x2160+3840+0 2560x1440+640+2160 -t scene -o wall.png < palettes/dawn.txt
```

Monitors with different pixel densities: add `@DPI` to each monitor. wallforge then places them by
physical size, so a shape that crosses two monitors has the same size on both. It reads the layout
from the `+X+Y` positions (monitors that touch in xrandr touch here, stacked ones too), or puts the
monitors side by side without them.

```sh
wallforge - -m 3840x2160@163 2560x1440@109 -t blobs -o wall.png < palettes/emerald.txt
wallforge - -m 3840x2160+0+0@163 2560x1440+640+2160@109 -t scene -o wall.png < palettes/dawn.txt
```

<table>
  <tr>
    <td valign="bottom" align="center"><img alt="Monitor 1: the left part of a dusk landscape with an orange sun" src="docs/gallery/monitor-1.png" width="320"><br><code>wall-1.png</code></td>
    <td valign="bottom" align="center"><img alt="Monitor 2: the middle part of the landscape" src="docs/gallery/monitor-2.png" width="240"><br><code>wall-2.png</code></td>
    <td valign="bottom" align="center"><img alt="Monitor 3: the right part, in portrait" src="docs/gallery/monitor-3.png" width="135"><br><code>wall-3.png</code></td>
  </tr>
  <tr>
    <td colspan="3" align="center"><img alt="The span file: the full landscape across all three monitors" src="docs/gallery/monitor-span.png" width="700"><br><code>wall-span.png</code></td>
  </tr>
</table>

## Options

| Option | Default | Function |
|---|---|---|
| `-s`, `--size WxH` | `1920x1080` | Output resolution. Ignored with `-m` |
| `-m`, `--monitors WxH[+X+Y][@DPI] ...` | | One picture across monitors. `@DPI` matches the physical size |
| `--align top\|center\|bottom` | `top` | `-m` without positions: vertical alignment |
| `-t`, `--style NAME` | `waves` | A style, `random` or `all` |
| `-o`, `--output FILE` | `wallpaper.svg` | `.svg` or `.png`. wallforge makes the folder |
| `--seed TEXT` | random | Same seed, same picture |
| `--sort` | off | Sort colours from dark to light |
| `--feather PCT` | `0` | Soft edge on each shape |
| `--blur PCT` | `0` | Blur on the full picture |
| `--vignette [0-1]` | `0` | Dark edges. `0.5` without a value |
| `--vignette-color HEX` | `000000` | Vignette colour |
| `--grain [0-1]` | `0` | Noise texture. `0.15` without a value |
| `--layers N` | by style | Layers, bands, rings or rays |
| `--density N` | by style | `lowpoly`, `hexagons`, `cubes`, `halftone`, `tiles`: cells. `voronoi`: points. `blobs`, `dots`, `mesh`: shapes. `scene`: stars |
| `--angle DEG` | by style | `stripes`, `gradient`, `lowpoly`, `voronoi`, `hexagons`, `cubes`, `halftone` and the `shape` fill. `90` is top to bottom |
| `--gradient linear\|radial` | `linear` | `lowpoly`, `voronoi`, `hexagons`, `cubes`, `halftone`: colours along `--angle`, or in rings around `--center` |
| `--center X,Y` | `50,50` | `--gradient radial`: the centre, in percent of the full picture |
| `--horizon PCT` | 50 to 66 | `scene`: horizon height from the top |
| `--dir SIDE` | `bottom` | `waves`, `peaks`: `bottom`, `top`, `left`, `right` or `random` |
| `--shape NAME` | `random` | `shape`: one of the 11 shapes. `halftone`: the dot shape, `circle` by default |
| `--rotate DEG` | `0` | `halftone`: turn each dot |
| `--shape-size PCT` | `50` | `shape`: size as a percentage of the short side |
| `--fill gradient\|bands` | `gradient` | `shape`: fill type |
| `--nest N` | `1` | `shape`: nested copies |
| `--place center\|random\|X,Y` | `center` | `shape`: position, X,Y in percent of the full picture |

## Contributing

```sh
nix develop      # Go, goreleaser, rsvg-convert and the linters
make help        # every target
make check       # format, lint, tests and build: the merge check
make gallery     # render the README pictures again
make snapshot    # build the release files in dist/ without a publish
```

Commit titles use Conventional Commits. A `v*` tag runs the release workflow, which makes a draft
GitHub release; publish it after you read it.

## License

MIT. See [LICENSE](LICENSE).

**AI use.** wallforge is written with the help of Claude, an AI coding assistant made by Anthropic.
The author directs the work and decides what goes in. Treat the code as you would any other code with
no outside review.
