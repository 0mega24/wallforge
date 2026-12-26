# One picture across monitors

Make one picture that runs across all your monitors.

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
monitors side by side without them. With `@DPI`, the `-span` file uses the pixel size of the densest monitor.

Give `+X+Y` to all monitors or to none, and the same for `@DPI`. With `@DPI` and positions, each monitor must
touch another one.

```sh
wallforge - -m 3840x2160@163 2560x1440@109 -t blobs -o wall.png < palettes/emerald.txt
wallforge - -m 3840x2160+0+0@163 2560x1440+640+2160@109 -t scene -o wall.png < palettes/dawn.txt
```

|   |   |   |
| --- | --- | --- |
| ![Monitor 1: the left part of a dusk landscape with an orange sun](gallery/monitor-1.png)<br>`wall-1.png` | ![Monitor 2: the middle part of the landscape](gallery/monitor-2.png)<br>`wall-2.png` | ![Monitor 3: the right part, in portrait](gallery/monitor-3.png)<br>`wall-3.png` |
| ![The span file: the full landscape across all three monitors](gallery/monitor-span.png)<br>`wall-span.png` |  |  |
