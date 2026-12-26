# Styles

This page shows each style and shape, so you can pick one.

`-t NAME` selects a style, `-t random` selects one from the seed, `-t all` makes all 19. Under each
style are the options that change it.

|   |   |   |
| --- | --- | --- |
| ![waves: layers with smooth wave edges](gallery/style-waves.png)<br>`waves`<br>--layers --dir | ![peaks: layers with jagged edges](gallery/style-peaks.png)<br>`peaks`<br>--layers --dir | ![scene: sky, sun or moon, stars and hills](gallery/style-scene.png)<br>`scene`<br>--horizon --layers --density |
| ![lowpoly: triangles with a colour gradient](gallery/style-lowpoly.png)<br>`lowpoly`<br>--density --angle --gradient | ![contours: one shape in rings, as on a map](gallery/style-contours.png)<br>`contours`<br>--layers | ![rings: concentric circles](gallery/style-rings.png)<br>`rings`<br>--layers |
| ![rays: wedges from one point](gallery/style-rays.png)<br>`rays`<br>--layers | ![stripes: bands at an angle](gallery/style-stripes.png)<br>`stripes`<br>--angle --layers | ![tiles: grid of geometric tiles](gallery/style-tiles.png)<br>`tiles`<br>--density |
| ![gradient: linear or radial gradient](gallery/style-gradient.png)<br>`gradient`<br>--angle | ![mesh: soft colour areas with a strong blur](gallery/style-mesh.png)<br>`mesh`<br>--density | ![blobs: irregular shapes](gallery/style-blobs.png)<br>`blobs`<br>--density |
| ![dots: circles of different sizes](gallery/style-dots.png)<br>`dots`<br>--density | ![voronoi: cells around random points with a colour gradient](gallery/style-voronoi.png)<br>`voronoi`<br>--density --angle --gradient | ![hexagons: honeycomb with a colour gradient](gallery/style-hexagons.png)<br>`hexagons`<br>--density --angle --gradient |
| ![cubes: isometric cubes with light and dark faces](gallery/style-cubes.png)<br>`cubes`<br>--density --angle --gradient | ![chevrons: zigzag bands](gallery/style-chevrons.png)<br>`chevrons`<br>--layers | ![halftone: a grid of dots that grow along a gradient](gallery/style-halftone.png)<br>`halftone`<br>--density --angle --gradient --shape --rotate |
| ![shape: one shape, here the moon](gallery/style-shape.png)<br>`shape`<br>see below |  |  |

`-t shape --shape NAME` puts one shape on a plain background. Colours 2 to the last fill it as a
gradient, or as flag bands with `--fill bands`. `--nest N` draws N copies, one in the other, each in one flat colour.

|   |   |   |   |
| --- | --- | --- | --- |
| ![A circle with a gradient fill](gallery/shape-circle.png)<br>`circle` | ![A ring with a gradient fill](gallery/shape-ring.png)<br>`ring` | ![A blob with a gradient fill](gallery/shape-blob.png)<br>`blob` | ![A triangle with a gradient fill](gallery/shape-triangle.png)<br>`triangle` |
| ![A square with a gradient fill](gallery/shape-square.png)<br>`square` | ![A diamond with a gradient fill](gallery/shape-diamond.png)<br>`diamond` | ![A hexagon with a gradient fill](gallery/shape-hexagon.png)<br>`hexagon` | ![A star with a gradient fill](gallery/shape-star.png)<br>`star` |
| ![A moon with a gradient fill](gallery/shape-moon.png)<br>`moon` | ![An arch with a gradient fill](gallery/shape-arch.png)<br>`arch` | ![A sunrise with a gradient fill](gallery/shape-sunrise.png)<br>`sunrise` |  |

`-t halftone --shape NAME` uses one of these shapes as the dot, and `--rotate DEG` turns each dot.

![halftone with hexagon dots turned by 30 degrees](gallery/halftone-hexagon.png)

`--gradient radial` sends the colours out from a point instead of along a line. With `-m`, the rings
run across all your monitors as one picture:

```sh
wallforge - --sort -m 2560x1440 2560x1440 -t lowpoly --density 56 --gradient radial -o wall.png < palettes/dusk.txt
```
