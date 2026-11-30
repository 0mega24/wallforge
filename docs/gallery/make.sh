#!/bin/sh
# Renders the README gallery. Run from the repo root: make gallery
set -eu

wf=./bin/wallforge
out=docs/gallery

# style:palette:seed, one picture for each style
for item in waves:sunset:1 peaks:ridge:3 scene:dawn:2 lowpoly:forest:3 contours:nightcat:2 \
	rings:neon:3 rays:sunset:2 stripes:dawn:2 tiles:emerald:1 gradient:sunset:3 \
	mesh:forest:1 blobs:emerald:1 dots:neon:2 shape:mono:2; do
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

# A colour strip for each palette from the wallpapers
for p in forest nightcat sunset dawn emerald ridge mono neon; do
	x=0
	{
		echo '<svg xmlns="http://www.w3.org/2000/svg" width="280" height="24">'
		while read -r hex; do
			echo "<rect x=\"$x\" width=\"40\" height=\"24\" fill=\"#$hex\"/>"
			x=$((x + 40))
		done <"palettes/$p.txt"
		echo '</svg>'
	} >"$out/palette-$p.svg"
done
