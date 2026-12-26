<p align="center">
  <b>Wallpapers from your colour palette.</b><br>
  For people who want a desktop background in their own colours: give it hex colours and a resolution. Get a true vector SVG or a PNG at that size.<br>
  19 styles, 11 shapes, 4 effects, and one seamless picture across all your monitors.
</p>

<p align="center">
  <a href="https://docs.omega24.dev/wallforge/"><img alt="status: experimental" src="https://img.shields.io/badge/status-experimental-ca9561?style=flat-square&labelColor=141126"></a>
  <a href="go.mod"><img alt="Go 1.27" src="https://img.shields.io/badge/Go-1.27-72bbdf?style=flat-square&logo=go&logoColor=white&labelColor=141126"></a>
  <a href="https://github.com/0mega24/golor"><img alt="colour: golor" src="https://img.shields.io/badge/colour-golor-529cbe?style=flat-square&labelColor=141126"></a>
  <a href="LICENSE"><img alt="license: MIT" src="https://img.shields.io/badge/license-MIT-68949d?style=flat-square&labelColor=141126"></a>
</p>

<p align="center">
  <img alt="A dusk landscape that spans three monitors, one of them in portrait" src="docs/gallery/monitor-span.png" width="700">
</p>

> [!NOTE]
> **wallforge is experimental.** Options and output can change between versions, and the same seed can
> give a different picture after an update.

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

`-t NAME` picks another style, `-m` makes one picture across several monitors. wallforge only writes files: set
the wallpaper with your own tool.

## Docs

- [Install](https://docs.omega24.dev/wallforge/install/) and [Quick start](https://docs.omega24.dev/wallforge/quick-start/)
- [Colours and files](https://docs.omega24.dev/wallforge/colours/)
- [Styles](https://docs.omega24.dev/wallforge/styles/), with a picture of each one, and [Effects](https://docs.omega24.dev/wallforge/effects/)
- [One picture across monitors](https://docs.omega24.dev/wallforge/monitors/)
- [Options](https://docs.omega24.dev/wallforge/options/)

## Build from source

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

MIT. See [LICENSE](LICENSE).

**AI use.** wallforge is written with the help of Claude, an AI coding assistant made by Anthropic.
The author directs the work and decides what goes in. Treat the code as you would any other code with
no outside review.
