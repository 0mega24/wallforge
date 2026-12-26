# Options

Look up any option of `wallforge` and its default.

| Option | Default | Function |
|---|---|---|
| `-s`, `--size WxH` | `1920x1080` | Output resolution. Ignored with `-m` |
| `-m`, `--monitors WxH[+X+Y][@DPI] ...` | | One picture across monitors. `@DPI` matches the physical size |
| `--align top\|center\|bottom` | `top` | `-m` without positions: vertical alignment |
| `-t`, `--style NAME` | `waves` | A style, `random` or `all` |
| `-o`, `--output FILE` | `wallpaper.svg` | `.svg` or `.png`, `.svg` without an ending. wallforge makes the folder |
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
| `--nest N` | `1` | `shape`: nested copies, in flat colours |
| `--place center\|random\|X,Y` | `center` | `shape`: position, X,Y in percent of the full picture. `sunrise` uses only X |
| `-h`, `--help` | | Show the help |
| `--version` | | Show the version |

A value can also follow `=`, as in `--size=3840x2160`. After an error, wallforge exits with status 2.
