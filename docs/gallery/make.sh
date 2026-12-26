#!/bin/sh
# Renders the gallery of the docs. Run from the repo root: make gallery
set -eu

wf=./bin/wallforge
out=docs/gallery

# style:palette:seed, one picture for each style
for item in waves:sunset:1 peaks:ridge:3 scene:dawn:2 lowpoly:forest:3 contours:nightcat:2 \
	rings:neon:3 rays:sunset:2 stripes:dawn:2 tiles:emerald:1 gradient:sunset:3 \
	mesh:forest:1 blobs:emerald:1 dots:neon:2 shape:mono:2 voronoi:sunset:1 hexagons:forest:1 \
	cubes:dawn:1 chevrons:emerald:1 halftone:neon:1; do
	style=${item%%:*} rest=${item#*:}
	$wf - -t "$style" -s 640x360 --seed "${rest#*:}" -o "$out/style-$style.png" <"palettes/${rest%:*}.txt"
done

# shape:palette, one picture for each shape
for item in circle:sunset ring:neon blob:emerald triangle:ridge square:dawn diamond:forest \
	hexagon:emerald star:sunset moon:mono arch:dawn sunrise:ridge; do
	shape=${item%:*}
	$wf - -t shape --shape "$shape" -s 480x270 --seed 1 -o "$out/shape-$shape.png" <"palettes/${item#*:}.txt"
done

# The same picture with each effect
effects() {
	name=$1
	shift
	$wf - -t blobs -s 640x360 --seed 1 -o "$out/effect-$name.png" "$@" <palettes/emerald.txt
}
effects none
effects feather --feather 1.2
effects blur --blur 1.5
effects vignette --vignette 0.9
effects grain --grain 0.5

# One picture across three monitors
$wf - -m 1280x720 960x540 540x960 --align bottom -t scene --seed 4 -o "$out/monitor.png" <palettes/nightcat.txt


# Halftone with another dot shape
$wf - -t halftone --shape hexagon --rotate 30 -s 640x360 --seed 1 -o "$out/halftone-hexagon.png" <palettes/sunset.txt
