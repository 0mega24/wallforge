# Quick start

This page takes you from nothing to your first wallpapers. The examples that read `palettes/` run in a copy of
the repository. With a release package, the same files are in `/usr/share/wallforge/palettes`.

```sh
# A 4K SVG with layered waves
wallforge 141b3c 3a2a6b 7b3f8c c9507f f2865e f8c773 -s 3840x2160 -o wall.svg

# Colours from a file, all 19 styles at once
wallforge - -t all -o out/wall.png < palettes/sunset.txt

# One picture across two monitors, then set it with feh
wallforge - -m 2560x1440 1920x1080 -t lowpoly -o wall.png < palettes/forest.txt
feh --bg-fill wall-1.png wall-2.png
```

PNG output needs an SVG converter: see [Install](install.md). `feh` is a separate program.

wallforge prints the path, size, style and seed of each file. To get the same picture again, give the same
colours, options and `--seed` to the same version.
