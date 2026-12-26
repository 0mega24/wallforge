# Install

This page shows how to get wallforge on your machine. It runs on Linux and macOS. It is experimental: options
and output can change between versions.

## Release packages

Download a tarball, `.deb`, `.rpm` or pacman package from the
[releases](https://github.com/0mega24/wallforge/releases) page. There are builds for x86-64 and ARM64; the
macOS builds are tarballs. The packages put the palette files in `/usr/share/wallforge/palettes`.

> [!IMPORTANT]
> Release v0.2.0 has 14 of the 19 styles. It has no `voronoi`, `hexagons`, `cubes`, `chevrons` or `halftone`,
> and no `--gradient`, `--center` or `--rotate`. For these, use Nix or build from source.

## From source

```sh
git clone https://github.com/0mega24/wallforge && cd wallforge
make build                                  # with Nix: ./bin/wallforge
go build -o wallforge ./cmd/wallforge       # with Go 1.27 or newer only
```

## Nix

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

## PNG output

SVG output needs only the binary. PNG output needs one SVG converter: `rsvg-convert` (package
`librsvg`), `resvg`, `inkscape` or `magick`. wallforge uses the first that it finds.
