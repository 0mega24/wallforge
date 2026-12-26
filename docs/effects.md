# Effects

Add soft edges, blur, dark edges or grain on top of a style. They work together. Feather and blur are a percentage of
the short side, so they look the same at 1080p and at 4K. Feather has no effect on `lowpoly`, `voronoi`,
`hexagons`, `cubes`, `tiles`, `mesh` and `gradient`.

|   |   |   |
| --- | --- | --- |
| ![Blobs without effects](gallery/effect-none.png)<br>no effect | ![Blobs with soft edges](gallery/effect-feather.png)<br>`--feather 1.2` | ![Blobs with a blur on the full picture](gallery/effect-blur.png)<br>`--blur 1.5` |
| ![Blobs with dark edges](gallery/effect-vignette.png)<br>`--vignette 0.9` | ![Blobs with a noise texture](gallery/effect-grain.png)<br>`--grain 0.5` |  |
