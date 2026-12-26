# wallforge

**Wallpapers from your colour palette.** Give it hex colours and a resolution, and get a true vector SVG or a PNG at that size. For
people who want a desktop background in their own colours.

![A dusk landscape that spans three monitors, one of them in portrait](docs/gallery/monitor-span.png)

**Docs: [docs.omega24.dev/wallforge](https://docs.omega24.dev/wallforge/)**

## What it does

- **19 styles and 11 shapes**, from waves and mountains to tiles and meshes: [see them all](https://docs.omega24.dev/wallforge/styles/).
- **4 effects** on top: soft edges, blur, dark edges, grain.
- **One picture across all your monitors**, also with different sizes and pixel densities.
- **The same seed, the same picture**, as long as the version is the same.

wallforge only writes files: set the wallpaper with your own tool.

## Install

With Nix:

```sh
nix run github:0mega24/wallforge -- --version   # try it
nix profile install github:0mega24/wallforge    # install it
```

Or take a tarball, `.deb`, `.rpm` or pacman package from the
[releases](https://github.com/0mega24/wallforge/releases) page. Release v0.2.0 has 14 of the 19 styles.
PNG output needs `rsvg-convert`, `resvg`, `inkscape` or `magick`; the Nix package includes `rsvg-convert`.
More in [Install](https://docs.omega24.dev/wallforge/install/).

## First use

```sh
wallforge 141b3c 3a2a6b 7b3f8c c9507f f2865e f8c773 -s 3840x2160 -o wall.svg
```

`-t NAME` picks another style, `-m` makes one picture across several monitors.

## Status

wallforge is experimental. Options and output can change between versions, and the same seed can give a different picture after an
update.

## Docs

- [Quick start](https://docs.omega24.dev/wallforge/quick-start/): your first wallpaper
- [Colours and files](https://docs.omega24.dev/wallforge/colours/): palettes, order, sizes and formats
- [Styles](https://docs.omega24.dev/wallforge/styles/) and [effects](https://docs.omega24.dev/wallforge/effects/), with a picture of each one
- [One picture across monitors](https://docs.omega24.dev/wallforge/monitors/)
- [Options](https://docs.omega24.dev/wallforge/options/): every one

## Build and contribute

```sh
git clone https://github.com/0mega24/wallforge && cd wallforge
make build                                  # with Nix: ./bin/wallforge
go build -o wallforge ./cmd/wallforge       # with Go 1.27 or newer only
```

```sh
nix develop      # Go, goreleaser, rsvg-convert and the linters
make help        # every target
make check       # format, lint, tests and build: the merge check
make gallery     # render the pictures of the docs again
make snapshot    # build the release files in dist/ without a publish
```

Commit titles use Conventional Commits. A `v*` tag runs the release workflow, which makes a draft
GitHub release; publish it after you read it.

## License

MIT, see [LICENSE](LICENSE).

**AI use.** wallforge is written with the help of Claude, an AI coding assistant made by Anthropic.
The author directs the work and decides what goes in. Treat the code as you would any other code with
no outside review.
