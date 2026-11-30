#!/usr/bin/env python3
"""wallgen - vector wallpaper generator.

Input:  a set of colours and a resolution.
Output: an SVG file (true vector) or a PNG file (rasterised from the SVG).

Only the Python standard library is necessary for SVG output.
PNG output uses the first tool found: rsvg-convert, resvg, inkscape,
magick, or the cairosvg Python module.

Examples:
  wallgen.py 1e1e2e 89b4fa f5c2e7 a6e3a1 -s 3840x2160 -t waves -o wall.svg
  wallgen.py '#282828,#cc241d,#d79921' -s 2560x1440 -t lowpoly -o wall.png
  wallgen.py 1e1e2e f5c2e7 fab387 -t shape --shape moon --feather 1 --vignette
  cat palette.txt | wallgen.py - -s 1920x1080 -t all -o out/wall.png
  wallgen.py 0d1b2a 415a77 e0e1dd -m 2560x1440 1920x1080 -t scene -o wall.png
  feh --bg-fill wall-1.png wall-2.png
"""
import argparse
import math
import os
import random
import re
import shutil
import subprocess
import sys
import tempfile

HEX_RE = re.compile(r"#?\b([0-9a-fA-F]{6}|[0-9a-fA-F]{3})\b")
F = "@F@"  # marker: the feather filter attribute goes here


# ---------------------------------------------------------------- colour ---

def parse_hex(text):
    m = HEX_RE.fullmatch(text.strip())
    if not m:
        raise ValueError(f"not a hex colour: {text!r}")
    h = m.group(1)
    if len(h) == 3:
        h = "".join(c * 2 for c in h)
    return tuple(int(h[i:i + 2], 16) / 255 for i in (0, 2, 4))


def to_hex(rgb):
    return "#" + "".join(f"{round(min(1, max(0, c)) * 255):02x}" for c in rgb)


def _lin(c):
    return c / 12.92 if c <= 0.04045 else ((c + 0.055) / 1.055) ** 2.4


def _gam(c):
    return 12.92 * c if c <= 0.0031308 else 1.055 * c ** (1 / 2.4) - 0.055


def rgb_to_oklab(rgb):
    r, g, b = (_lin(c) for c in rgb)
    l = (0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b) ** (1 / 3)
    m = (0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b) ** (1 / 3)
    s = (0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b) ** (1 / 3)
    return (0.2104542553 * l + 0.7936177850 * m - 0.0040720468 * s,
            1.9779984951 * l - 2.4285922050 * m + 0.4505937099 * s,
            0.0259040371 * l + 0.7827717662 * m - 0.8086757660 * s)


def oklab_to_rgb(lab):
    L, a, b = lab
    l = (L + 0.3963377774 * a + 0.2158037573 * b) ** 3
    m = (L - 0.1055613458 * a - 0.0638541728 * b) ** 3
    s = (L - 0.0894841775 * a - 1.2914855480 * b) ** 3
    r = 4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s
    g = -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s
    bl = -0.0041960863 * l - 0.7034186147 * m + 1.7076147010 * s
    return tuple(_gam(min(1, max(0, c))) for c in (r, g, bl))


class Palette:
    """Colours in OKLab. Interpolation in OKLab gives smooth mixes."""

    def __init__(self, rgbs):
        self.labs = [rgb_to_oklab(c) for c in rgbs]
        if len(self.labs) == 1:  # one colour: make darker and lighter shades
            L, a, b = self.labs[0]
            self.labs = [(min(1, max(0, L + d)), a, b)
                         for d in (-0.16, -0.08, 0.0, 0.08, 0.16)]

    def __len__(self):
        return len(self.labs)

    def hex(self, i):
        return to_hex(oklab_to_rgb(self.labs[i % len(self.labs)]))

    def fg(self, i):
        """Colour i of the colours that are not the background (colour 0)."""
        return self.hex(1 + i % (len(self.labs) - 1))

    def sample(self, t, shift=0.0, lo=0):
        """Colour at position t (0..1) along the palette, from colour lo."""
        labs = self.labs[lo:]
        if len(labs) == 1:
            labs = labs * 2
        t = min(1.0, max(0.0, t)) * (len(labs) - 1)
        i = min(int(t), len(labs) - 2)
        f = t - i
        p, q = labs[i], labs[i + 1]
        lab = [p[k] + (q[k] - p[k]) * f for k in range(3)]
        lab[0] = min(1, max(0, lab[0] + shift))
        return to_hex(oklab_to_rgb(lab))

    def spread(self, n):
        """n colours, equally spaced along the palette."""
        if n == len(self.labs):
            return [self.hex(i) for i in range(n)]
        return [self.sample(i / max(1, n - 1)) for i in range(n)]


# -------------------------------------------------------------- geometry ---

def n(v):
    """Short number format for SVG."""
    s = f"{v:.1f}"
    return s[:-2] if s.endswith(".0") else s


def smooth_path(pts, closed=False):
    """Catmull-Rom spline through pts, written as cubic Bezier segments."""
    cnt = len(pts)

    def P(i):
        return pts[i % cnt] if closed else pts[min(cnt - 1, max(0, i))]

    d = [f"M{n(pts[0][0])},{n(pts[0][1])}"]
    for i in range(cnt if closed else cnt - 1):
        p0, p1, p2, p3 = P(i - 1), P(i), P(i + 1), P(i + 2)
        c1 = (p1[0] + (p2[0] - p0[0]) / 6, p1[1] + (p2[1] - p0[1]) / 6)
        c2 = (p2[0] - (p3[0] - p1[0]) / 6, p2[1] - (p3[1] - p1[1]) / 6)
        d.append(f"C{n(c1[0])},{n(c1[1])} {n(c2[0])},{n(c2[1])} "
                 f"{n(p2[0])},{n(p2[1])}")
    if closed:
        d.append("Z")
    return "".join(d)


def rect(w, h, fill):
    return f'<rect width="{w}" height="{h}" fill="{fill}"/>'


def blob_points(rng, cx, cy, rad, lo=0.72, hi=1.18):
    k = rng.randint(6, 9)
    off = rng.uniform(0, math.tau)
    return [(cx + rad * r * math.cos(off + math.tau * j / k),
             cy + rad * r * math.sin(off + math.tau * j / k))
            for j, r in enumerate(rng.uniform(lo, hi) for _ in range(k))]


def poly_d(k, rot=-90.0, inner=None, rad=1000):
    """Regular polygon (or star if inner is set) as a path, radius 1000."""
    pts = []
    steps = k * 2 if inner else k
    for j in range(steps):
        a = math.radians(rot) + math.tau * j / steps
        r = rad * inner if inner and j % 2 else rad
        pts.append(f"{n(r * math.cos(a))},{n(r * math.sin(a))}")
    return "M" + " L".join(pts) + "Z"


CIRCLE_D = "M-1000,0A1000,1000 0 1 0 1000,0A1000,1000 0 1 0 -1000,0Z"


def placed(d, cx, cy, radius, fill, rot=0, extra=""):
    """A radius-1000 path, put at (cx, cy). The <g> holds the feather filter
    because a filter on a scaled element would also scale the blur."""
    return (f'<g{F}><path transform="translate({n(cx)} {n(cy)}) rotate({n(rot)}) '
            f'scale({radius / 1000:.4f})" d="{d}" fill="{fill}"{extra}/></g>')


# ---------------------------------------------------------------- styles ---
# Each style gets (w, h, palette, rng, opts) and returns a list of SVG strings.

def _layers(w, h, pal, rng, opts, smooth):
    side = opts.dir if opts.dir != "random" else rng.choice(
        ("bottom", "bottom", "top", "left", "right"))
    lw, lh = (h, w) if side in ("left", "right") else (w, h)
    count = opts.layers or max(3, len(pal) - 1)
    cols = pal.spread(count + 1)
    segs = rng.randint(4, 9) if smooth else rng.randint(10, 22)
    amp = lh * rng.uniform(0.04, 0.11)
    start, tilt = rng.uniform(0.10, 0.30), rng.uniform(-0.12, 0.12) * lh
    shapes = []
    for i in range(1, count + 1):
        base = lh * (start + (0.92 - start) * i / (count + 1))
        pts = [(lw * k / segs,
                base + tilt * (k / segs - 0.5) + rng.uniform(-amp, amp))
               for k in range(segs + 1)]
        if smooth:
            d = smooth_path(pts)
        else:
            d = "M" + " L".join(f"{n(x)},{n(y)}" for x, y in pts)
        shapes.append(f'<path{F} d="{d} L{lw},{n(lh * 1.5)} L0,{n(lh * 1.5)} Z" '
                      f'fill="{cols[i]}"/>')
    tf = {"bottom": "", "top": f' transform="matrix(1 0 0 -1 0 {h})"',
          "left": f' transform="matrix(0 1 -1 0 {w} 0)"',
          "right": ' transform="matrix(0 1 1 0 0 0)"'}[side]
    return [rect(w, h, cols[0]), f"<g{tf}>"] + shapes + ["</g>"]


def style_waves(w, h, pal, rng, opts):
    return _layers(w, h, pal, rng, opts, smooth=True)


def style_peaks(w, h, pal, rng, opts):
    return _layers(w, h, pal, rng, opts, smooth=False)


def style_lowpoly(w, h, pal, rng, opts):
    cell = max(w, h) / (opts.density or rng.randint(9, 20))
    cols, rows = math.ceil(w / cell) + 2, math.ceil(h / cell) + 2
    grid = [[((c - 1) * cell + rng.uniform(-0.35, 0.35) * cell,
              (r - 1) * cell + rng.uniform(-0.35, 0.35) * cell)
             for c in range(cols + 1)] for r in range(rows + 1)]
    ang = rng.uniform(0, math.tau)
    ux, uy = math.cos(ang), math.sin(ang)
    span = abs(ux) * w + abs(uy) * h
    out = []
    for r in range(rows):
        for c in range(cols):
            a, b = grid[r][c], grid[r][c + 1]
            d, e = grid[r + 1][c], grid[r + 1][c + 1]
            tris = ((a, b, e), (a, e, d)) if rng.random() < 0.5 \
                else ((a, b, d), (b, e, d))
            for tri in tris:
                cx = sum(p[0] for p in tri) / 3 - w / 2
                cy = sum(p[1] for p in tri) / 3 - h / 2
                t = 0.5 + (cx * ux + cy * uy) / span
                col = pal.sample(t, rng.uniform(-0.035, 0.035))
                pts = " ".join(f"{n(x)},{n(y)}" for x, y in tri)
                # A stroke in the fill colour hides hairline gaps between triangles.
                out.append(f'<polygon points="{pts}" fill="{col}" stroke="{col}"/>')
    return ['<g stroke-width="1" stroke-linejoin="round">'] + out + ["</g>"]


def style_blobs(w, h, pal, rng, opts):
    count = opts.density or rng.randint(5, max(7, 3 * (len(pal) - 1)))
    m = min(w, h)
    blobs = []
    for i in range(count):
        rad = m * rng.uniform(0.08, 0.36)
        pts = blob_points(rng, rng.uniform(0, w), rng.uniform(0, h), rad)
        blobs.append((rad, smooth_path(pts, closed=True), pal.fg(i)))
    out = [rect(w, h, pal.hex(0))]
    for rad, d, col in sorted(blobs, key=lambda b: -b[0]):  # large ones first
        out.append(f'<path{F} d="{d}" fill="{col}"/>')
    return out


def style_dots(w, h, pal, rng, opts):
    m = min(w, h)
    out = [rect(w, h, pal.hex(0)), f"<g{F}>"]
    for i in range(opts.density or rng.randint(40, 140)):
        r = m * rng.choice((0.006, 0.01, 0.016, 0.025, 0.04, 0.07))
        out.append(f'<circle cx="{n(rng.uniform(0, w))}" cy="{n(rng.uniform(0, h))}" '
                   f'r="{n(r)}" fill="{pal.fg(rng.randrange(99))}"/>')
    return out + ["</g>"]


def style_mesh(w, h, pal, rng, opts):
    """Large colour areas with a strong blur (mesh-gradient look)."""
    m = min(w, h)
    sd = m * 0.11
    pad = sd * 4
    out = [rect(w, h, pal.hex(0)),
           f'<filter id="mesh" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse" x="{n(-pad)}" y="{n(-pad)}" '
           f'width="{n(w + 2 * pad)}" height="{n(h + 2 * pad)}">'
           f'<feGaussianBlur stdDeviation="{n(sd)}"/></filter>',
           '<g filter="url(#mesh)">']
    for i in range(opts.density or rng.randint(6, 11)):
        out.append(f'<circle cx="{n(rng.uniform(0, w))}" cy="{n(rng.uniform(0, h))}" '
                   f'r="{n(m * rng.uniform(0.18, 0.42))}" fill="{pal.fg(i)}"/>')
    return out + ["</g>"]


def style_rings(w, h, pal, rng, opts):
    cx, cy = w * rng.uniform(0.1, 0.9), h * rng.uniform(0.1, 0.9)
    far = max(math.hypot(cx - x, cy - y) for x in (0, w) for y in (0, h))
    count = opts.layers or rng.randint(max(5, len(pal)), max(10, 3 * len(pal)))
    out = [rect(w, h, pal.hex(count - 1))]
    for i in range(count - 1, 0, -1):
        out.append(f'<circle{F} cx="{n(cx)}" cy="{n(cy)}" '
                   f'r="{n(far * i / count)}" fill="{pal.hex(i - 1)}"/>')
    return out


def style_contours(w, h, pal, rng, opts):
    """One irregular shape, repeated at smaller sizes (map contour look)."""
    cx, cy = w * rng.uniform(0.2, 0.8), h * rng.uniform(0.2, 0.8)
    far = max(math.hypot(cx - x, cy - y) for x in (0, w) for y in (0, h))
    d = smooth_path(blob_points(rng, 0, 0, 1000, 0.8, 1.2), closed=True)
    count = opts.layers or rng.randint(max(6, len(pal)), max(12, 3 * len(pal)))
    out = [rect(w, h, pal.hex(count))]
    for i in range(count, 0, -1):
        out.append(placed(d, cx, cy, far * 1.3 * i / count, pal.hex(i - 1)))
    return out


def style_rays(w, h, pal, rng, opts):
    cx, cy = w * rng.uniform(0.0, 1.0), h * rng.choice((rng.uniform(0.3, 0.7), 1.05))
    far = 2 * math.hypot(w, h)
    count = opts.layers or 2 * rng.randint(max(4, len(pal)), 14)
    off = rng.uniform(0, math.tau)
    out = [rect(w, h, pal.hex(0))]
    for i in range(count):
        a0 = off + math.tau * i / count
        a1 = off + math.tau * (i + 1) / count + 0.004  # overlap prevents seams
        out.append(f'<path{F} d="M{n(cx)},{n(cy)} '
                   f'L{n(cx + far * math.cos(a0))},{n(cy + far * math.sin(a0))} '
                   f'L{n(cx + far * math.cos(a1))},{n(cy + far * math.sin(a1))}Z" '
                   f'fill="{pal.hex(i)}"/>')
    return out


def style_stripes(w, h, pal, rng, opts):
    ang = opts.angle if opts.angle is not None else rng.choice(
        (-60, -45, -30, 0, 30, 45, 60, 90))
    diag = math.hypot(w, h)
    x, x_end, i = (w - diag) / 2, (w + diag) / 2, 1
    y0 = (h - diag) / 2
    tf = f'transform="rotate({ang} {n(w / 2)} {n(h / 2)})"'
    base = diag / (opts.layers or rng.randint(6, max(10, 3 * len(pal))))
    even = rng.random() < 0.3
    out = [rect(w, h, pal.hex(0))]
    while x < x_end:
        bw = base if even else base * rng.uniform(0.4, 1.8)
        # 1 px overlap prevents seams between bands.
        out.append(f'<g{F}><rect {tf} x="{n(x)}" y="{n(y0)}" width="{n(bw + 1)}" '
                   f'height="{n(diag)}" fill="{pal.hex(i)}"/></g>')
        x += bw
        i += 1
    return out


def style_tiles(w, h, pal, rng, opts):
    """Grid of squares, each with a simple geometric shape."""
    cell = min(w, h) / (opts.density or rng.randint(4, 8))
    cols, rows = math.ceil(w / cell), math.ceil(h / cell)
    ox, oy = (w - cols * cell) / 2, (h - rows * cell) / 2
    c = cell
    out = []
    for r in range(rows):
        for q in range(cols):
            a = rng.randrange(len(pal))
            b = (a + rng.randrange(1, len(pal))) % len(pal)
            kind = rng.choice(("quarter", "quarter", "circle", "half", "tri", "none"))
            g = [f'<rect width="{n(c + 0.5)}" height="{n(c + 0.5)}" fill="{pal.hex(a)}"/>']
            fb = f'fill="{pal.hex(b)}"'
            if kind == "quarter":
                g.append(f'<path d="M0,0 L{n(c)},0 A{n(c)},{n(c)} 0 0 1 0,{n(c)}Z" {fb}/>')
            elif kind == "circle":
                g.append(f'<circle cx="{n(c / 2)}" cy="{n(c / 2)}" r="{n(c * 0.36)}" {fb}/>')
            elif kind == "half":
                g.append(f'<path d="M0,0 A{n(c / 2)},{n(c / 2)} 0 0 0 {n(c)},0Z" {fb}/>')
            elif kind == "tri":
                g.append(f'<path d="M0,0 L{n(c)},0 L0,{n(c)}Z" {fb}/>')
            rot = rng.choice((0, 90, 180, 270))
            out.append(f'<g transform="translate({n(ox + q * c)} {n(oy + r * c)}) '
                       f'rotate({rot} {n(c / 2)} {n(c / 2)})">{"".join(g)}</g>')
    return out


def style_gradient(w, h, pal, rng, opts):
    ang = math.radians(opts.angle if opts.angle is not None else rng.uniform(0, 360))
    steps = 4 * (len(pal) - 1)  # more stops keep the OKLab mix in sRGB renderers
    stops = "".join(
        f'<stop offset="{n(100 * i / steps)}%" stop-color="{pal.sample(i / steps)}"/>'
        for i in range(steps + 1))
    if rng.random() < 0.35 and opts.angle is None:
        grad = (f'<radialGradient id="g" cx="{rng.uniform(0.1, 0.9):.3f}" '
                f'cy="{rng.uniform(0.1, 0.9):.3f}" r="1">{stops}</radialGradient>')
    else:
        dx, dy = math.cos(ang) / 2, math.sin(ang) / 2
        grad = (f'<linearGradient id="g" x1="{0.5 - dx:.3f}" y1="{0.5 - dy:.3f}" '
                f'x2="{0.5 + dx:.3f}" y2="{0.5 + dy:.3f}">{stops}</linearGradient>')
    return [f"<defs>{grad}</defs>", f'<rect width="{w}" height="{h}" fill="url(#g)"/>']


def style_scene(w, h, pal, rng, opts):
    """Sky gradient, sun or moon, and layers that get darker to the front.
    Best with colours in dark-to-light order (use --sort)."""
    smooth = rng.random() < 0.5
    horizon = h * rng.uniform(0.50, 0.66)
    if opts.horizon is not None:
        horizon = h * opts.horizon / 100
    steps = 4 * (len(pal) - 1)
    stops = "".join(
        f'<stop offset="{n(100 * i / steps)}%" stop-color="{pal.sample(i / steps)}"/>'
        for i in range(steps + 1))
    out = [f'<defs><linearGradient id="sky" gradientUnits="userSpaceOnUse" x1="0" y1="0" '
           f'x2="0" y2="{n(horizon * 1.08)}">{stops}</linearGradient></defs>',
           f'<rect width="{w}" height="{h}" fill="url(#sky)"/>']
    m = min(w, h)
    for _ in range(opts.density if opts.density is not None else rng.randint(0, 60)):
        out.append(f'<circle cx="{n(rng.uniform(0, w))}" cy="{n(rng.uniform(0, horizon * 0.6))}" '
                   f'r="{n(m * rng.uniform(0.0008, 0.0022))}" fill="{pal.sample(1, 0.1)}" '
                   f'opacity="{rng.uniform(0.3, 0.9):.2f}"/>')
    out.append(f'<circle{F} cx="{n(w * rng.uniform(0.2, 0.8))}" '
               f'cy="{n(horizon - m * rng.uniform(-0.04, 0.22))}" '
               f'r="{n(m * rng.uniform(0.06, 0.13))}" fill="{pal.sample(1, 0.06)}"/>')
    count = opts.layers or rng.randint(4, 6)
    segs = rng.randint(5, 9) if smooth else rng.randint(14, 26)
    for i in range(count):
        f = i / max(1, count - 1)                 # 0 = far, 1 = near
        base = horizon + (h - horizon) * 0.85 * f
        amp = h * (0.03 + 0.05 * f) * (1 if smooth else 1.5)
        pts = [(w * k / segs, base + rng.uniform(-amp, amp)) for k in range(segs + 1)]
        d = smooth_path(pts) if smooth else \
            "M" + " L".join(f"{n(x)},{n(y)}" for x, y in pts)
        col = pal.sample(0.62 * (1 - f) ** 1.3, -0.03 * f)
        out.append(f'<path{F} d="{d} L{w},{n(h * 1.5)} L0,{n(h * 1.5)} Z" fill="{col}"/>')
    return out


SHAPES = ("circle", "ring", "blob", "triangle", "square", "diamond", "hexagon",
          "star", "moon", "arch", "sunrise")


def style_shape(w, h, pal, rng, opts):
    """One shape on a plain background."""
    kind = opts.shape if opts.shape != "random" else rng.choice(SHAPES)
    m = min(w, h)
    radius = m * (opts.shape_size or 50) / 200
    if opts.place == "random":
        cx, cy = w * rng.uniform(0.2, 0.8), h * rng.uniform(0.25, 0.75)
    elif opts.place != "center":
        px, py = (float(v) for v in opts.place.split(","))
        cx, cy = w * px / 100, h * py / 100
    else:
        cx, cy = w / 2, h / 2
    rot, extra = 0, ""
    if kind == "circle":
        d = CIRCLE_D
    elif kind == "ring":
        d = CIRCLE_D + poly_d(48, rad=640)
        extra = ' fill-rule="evenodd"'
    elif kind == "blob":
        d = smooth_path(blob_points(rng, 0, 0, 1000), closed=True)
    elif kind == "triangle":
        d, cy = poly_d(3), cy + radius * 0.2
    elif kind == "square":
        d = poly_d(4, rot=-45)
    elif kind == "diamond":
        d = "M0,-1000 L620,0 L0,1000 L-620,0Z"
    elif kind == "hexagon":
        d = poly_d(6, rot=0)
    elif kind == "star":
        d = poly_d(5, inner=0.45)
    elif kind == "moon":
        d, rot = "M0,-1000A1000,1000 0 0 0 0,1000A1350,1350 0 0 1 0,-1000Z", -30
        cx += radius * 0.3
    elif kind == "arch":
        d = "M-600,950 L-600,-350 A600,600 0 0 1 600,-350 L600,950Z"
    else:  # sunrise: a disc that comes up from the bottom edge
        d, cy = CIRCLE_D, h + radius * 0.15
        if opts.place == "center":
            cx = w / 2
    nest = max(1, opts.nest or 1)
    out = [rect(w, h, pal.hex(0))]
    if nest == 1 and len(pal) > 2:
        # One shape, filled with a gradient through the other colours.
        ang = math.radians(opts.angle if opts.angle is not None else 90)
        dx, dy = math.cos(ang) / 2, math.sin(ang) / 2
        if opts.fill == "bands":  # equal bands with hard edges (flag look)
            k = len(pal) - 1
            stops = "".join(f'<stop offset="{100 * i / k:.2f}%" stop-color="{pal.fg(i)}"/>'
                            f'<stop offset="{100 * (i + 1) / k:.2f}%" stop-color="{pal.fg(i)}"/>'
                            for i in range(k))
        else:
            steps = 4 * (len(pal) - 2)
            stops = "".join(f'<stop offset="{n(100 * i / steps)}%" '
                            f'stop-color="{pal.sample(i / steps, lo=1)}"/>'
                            for i in range(steps + 1))
        x1, y1, x2, y2 = 0.5 - dx, 0.5 - dy, 0.5 + dx, 0.5 + dy
        if kind == "sunrise":  # only the top part of the disc is in view
            x1, y1, x2, y2 = 0.5, 0, 0.5, 0.425
        out.append(f'<defs><linearGradient id="sg" x1="{x1:.3f}" '
                   f'y1="{y1:.3f}" x2="{x2:.3f}" y2="{y2:.3f}">'
                   f'{stops}</linearGradient></defs>')
        out.append(placed(d, cx, cy, radius, "url(#sg)", rot, extra))
    else:
        for i in range(nest):
            out.append(placed(d, cx, cy, radius * (1 - i / nest), pal.fg(i), rot, extra))
    return out


STYLES = {
    "waves": style_waves,
    "peaks": style_peaks,
    "lowpoly": style_lowpoly,
    "blobs": style_blobs,
    "dots": style_dots,
    "mesh": style_mesh,
    "rings": style_rings,
    "contours": style_contours,
    "rays": style_rays,
    "stripes": style_stripes,
    "tiles": style_tiles,
    "gradient": style_gradient,
    "scene": style_scene,
    "shape": style_shape,
}


# --------------------------------------------------------------- effects ---

def build_svg(style, w, h, pal, seed, opts, crop=None, full=False):
    """Return (style, svg text, pad). With blur or feather, the picture is
    drawn on a canvas that is larger by pad on each side, and the viewBox
    shows only the middle. Thus soft edges do not fade at the borders.
    full=True gives the full larger canvas (used to crop with rsvg-convert,
    which cuts filter input at the visible area).
    crop=(x, y, w, h) shows only that part of the picture (one monitor)."""
    rng = random.Random(f"{seed}/{style}")
    if style == "random":
        style = rng.choice(list(STYLES))
    m = min(w, h)
    blur = m * opts.blur / 100
    feather = m * opts.feather / 100
    pad = math.ceil(3.5 * (blur + feather))
    W, H = w + 2 * pad, h + 2 * pad
    body = "\n".join(STYLES[style](W, H, pal, rng, opts))
    defs, top = [], []

    if feather > 0 and F in body:
        fp, big = feather * 4, max(W, H)
        defs.append(f'<filter id="fe" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse" x="{n(-fp)}" '
                    f'y="{n(-fp)}" width="{n(big + 2 * fp)}" height="{n(big + 2 * fp)}">'
                    f'<feGaussianBlur stdDeviation="{n(feather)}"/></filter>')
        body = body.replace(F, ' filter="url(#fe)"')
    else:
        body = body.replace(F, "")

    if blur > 0:
        defs.append(f'<filter id="bl" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse" x="0" y="0" '
                    f'width="{W}" height="{H}">'
                    f'<feGaussianBlur stdDeviation="{n(blur)}"/></filter>')
        body = f'<g filter="url(#bl)">\n{body}\n</g>'

    if opts.vignette > 0:
        v, c = opts.vignette, to_hex(parse_hex(opts.vignette_color))
        stops = "".join(f'<stop offset="{o}%" stop-color="{c}" stop-opacity="{a * v:.3f}"/>'
                        for o, a in ((0, 0), (45, 0), (65, 0.12), (82, 0.45), (100, 1)))
        defs.append(f'<radialGradient id="vg" cx="0.5" cy="0.5" r="0.75">{stops}'
                    f'</radialGradient>')
        top.append(f'<rect x="{pad}" y="{pad}" width="{w}" height="{h}" fill="url(#vg)"/>')

    if opts.grain > 0:
        defs.append(f'<filter id="gr" color-interpolation-filters="sRGB" x="0" y="0" width="100%" height="100%">'
                    f'<feTurbulence type="fractalNoise" baseFrequency="0.8" '
                    f'numOctaves="2" seed="{rng.randrange(9999)}"/>'
                    f'<feColorMatrix type="matrix" values="1 0 0 0 0  1 0 0 0 0  '
                    f'1 0 0 0 0  0 0 0 0 {opts.grain:.3f}"/></filter>')
        top.append(f'<rect x="{pad}" y="{pad}" width="{w}" height="{h}" filter="url(#gr)" '
                   f'style="mix-blend-mode:overlay"/>')

    cx, cy, cw, ch = crop or (0, 0, w, h)
    box = (W, H, 0, 0, W, H) if full else (cw, ch, pad + cx, pad + cy, cw, ch)
    parts = ['<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" '
             'viewBox="%d %d %d %d">' % box,
             f"<!-- wallgen style={style} seed={seed} -->"]
    if defs:
        parts.append("<defs>" + "".join(defs) + "</defs>")
    parts += [body] + top + ["</svg>\n"]
    return style, "\n".join(parts), pad


# ---------------------------------------------------------------- output ---

def svg_to_png(make_svg, out_path, w, h, crop=None):
    """make_svg(full) returns (style, svg text, pad)."""
    style, svg_text, pad = make_svg(False)
    rsvg = shutil.which("rsvg-convert")
    cx, cy, w, h = crop or (0, 0, w, h)
    if rsvg and (pad or crop):
        svg_text = make_svg(True)[1]
    with tempfile.NamedTemporaryFile("w", suffix=".svg", delete=False) as f:
        f.write(svg_text)
        src = f.name
    try:
        if rsvg and (pad or crop):  # render the full canvas, then crop to the page
            subprocess.run([rsvg, f"--page-width={w}", f"--page-height={h}",
                            f"--left=-{pad + cx}", f"--top=-{pad + cy}", src, "-o", out_path],
                           check=True)
            return style
        tools = (
            ("rsvg-convert", ["-w", str(w), "-h", str(h), src, "-o", out_path]),
            ("resvg", ["-w", str(w), "-h", str(h), src, out_path]),
            ("inkscape", [src, "--export-type=png", f"--export-filename={out_path}",
                          "-w", str(w), "-h", str(h)]),
            ("magick", [src, "-resize", f"{w}x{h}!", out_path]),
        )
        for name, args in tools:
            exe = shutil.which(name)
            if exe:
                subprocess.run([exe] + args, check=True)
                return style
        try:
            import cairosvg
        except ImportError:
            sys.exit("error: PNG output needs rsvg-convert, resvg, inkscape, magick "
                     "or the cairosvg module. Use an .svg output name as an alternative.")
        cairosvg.svg2png(bytestring=svg_text.encode(), write_to=out_path,
                         output_width=w, output_height=h)
        return style
    finally:
        os.unlink(src)


def main():
    ap = argparse.ArgumentParser(
        description="Vector wallpaper generator: colours in, SVG or PNG out.")
    ap.add_argument("colors", nargs="+",
                    help="hex colours (with or without #, spaces or commas); "
                         "'-' reads colours from stdin")
    ap.add_argument("-s", "--size", default="1920x1080", metavar="WxH",
                    help="output resolution (default: 1920x1080)")
    ap.add_argument("-m", "--monitors", nargs="+", metavar="WxH[+X+Y]",
                    help="monitor resolutions from left to right: one picture across "
                         "all monitors, one file for each monitor and one '-span' file. "
                         "Add +X+Y (as xrandr shows) to give exact positions")
    ap.add_argument("--align", default="top", choices=("top", "center", "bottom"),
                    help="--monitors without +X+Y: vertical alignment (default: top)")
    ap.add_argument("-t", "--style", default="waves",
                    choices=list(STYLES) + ["random", "all"], help="default: waves")
    ap.add_argument("-o", "--output", default="wallpaper.svg",
                    help="output file, .svg or .png (default: wallpaper.svg)")
    ap.add_argument("--seed", help="same seed gives the same image (default: random)")
    ap.add_argument("--sort", action="store_true",
                    help="sort colours from dark to light")

    fx = ap.add_argument_group("effects (sizes are a percentage of the short side)")
    fx.add_argument("--feather", type=float, default=0, metavar="PCT",
                    help="soft edge on each shape, for example 1.5")
    fx.add_argument("--blur", type=float, default=0, metavar="PCT",
                    help="blur on the full picture, for example 2")
    fx.add_argument("--vignette", type=float, nargs="?", const=0.5, default=0,
                    metavar="0-1", help="dark edges; strength 0 to 1 (0.5 if no value)")
    fx.add_argument("--vignette-color", default="000000", metavar="HEX",
                    help="vignette colour (default: black)")
    fx.add_argument("--grain", type=float, nargs="?", const=0.15, default=0,
                    metavar="0-1", help="noise texture; strength 0 to 1 (0.15 if no value)")

    sh = ap.add_argument_group("shape options")
    sh.add_argument("--layers", type=int,
                    help="number of layers, bands, rings or rays")
    sh.add_argument("--density", type=int,
                    help="lowpoly/tiles: cells; blobs/dots/mesh: number of shapes")
    sh.add_argument("--angle", type=float,
                    help="angle in degrees (stripes, gradient, shape fill)")
    sh.add_argument("--horizon", type=float, metavar="PCT",
                    help="style 'scene': horizon height, percentage from the top")
    sh.add_argument("--dir", default="bottom",
                    choices=("bottom", "top", "left", "right", "random"),
                    help="waves/peaks: side that the layers come from")
    sh.add_argument("--shape", default="random", choices=SHAPES + ("random",),
                    help="style 'shape': which shape (default: random)")
    sh.add_argument("--shape-size", type=float, metavar="PCT",
                    help="style 'shape': size as a percentage of the short side (default: 50)")
    sh.add_argument("--fill", default="gradient", choices=("gradient", "bands"),
                    help="style 'shape': smooth gradient or equal colour bands "
                         "(default: gradient)")
    sh.add_argument("--nest", type=int, metavar="N",
                    help="style 'shape': N copies, one in the other (default: 1)")
    sh.add_argument("--place", default="center", metavar="center|random|X,Y",
                    help="style 'shape': position; X,Y are percentages of the full "
                         "picture, for example 25,30 (default: center)")
    opts = ap.parse_args()

    m = re.fullmatch(r"(\d+)[xX](\d+)", opts.size)
    if not m or int(m.group(1)) < 1 or int(m.group(2)) < 1:
        ap.error("size must be WIDTHxHEIGHT, for example 3840x2160")
    w, h = int(m.group(1)), int(m.group(2))
    if not re.fullmatch(r"center|random|\d+(\.\d+)?,\d+(\.\d+)?", opts.place):
        ap.error("--place must be center, random or X,Y")

    crops = [("", None)]
    if opts.monitors:
        mons = []
        for item in re.split(r"[,\s]+", " ".join(opts.monitors).strip()):
            g = re.fullmatch(r"(\d+)[xX](\d+)(?:\+(\d+)\+(\d+))?", item)
            if not g or int(g.group(1)) < 1 or int(g.group(2)) < 1:
                ap.error(f"bad monitor: {item!r} (use WxH or WxH+X+Y)")
            mons.append([int(v) if v else None for v in g.groups()])
        if len({mo[2] is None for mo in mons}) > 1:
            ap.error("give +X+Y for all monitors or for none")
        if mons[0][2] is None:  # put them side by side, left to right
            tall, x = max(mo[1] for mo in mons), 0
            for mo in mons:
                gap = tall - mo[1]
                mo[2:] = [x, {"top": 0, "center": gap // 2, "bottom": gap}[opts.align]]
                x += mo[0]
        x0, y0 = min(mo[2] for mo in mons), min(mo[3] for mo in mons)
        w = max(mo[2] + mo[0] for mo in mons) - x0
        h = max(mo[3] + mo[1] for mo in mons) - y0
        crops = [(f"-{i}", (mo[2] - x0, mo[3] - y0, mo[0], mo[1]))
                 for i, mo in enumerate(mons, 1)] + [("-span", None)]
    if min(opts.feather, opts.blur, opts.vignette, opts.grain) < 0 \
            or max(opts.vignette, opts.grain) > 1:
        ap.error("effect values must not be negative; vignette and grain are 0 to 1")

    raw = []
    for arg in opts.colors:
        if arg == "-":
            raw += HEX_RE.findall(sys.stdin.read())
        else:
            raw += [p for p in re.split(r"[,\s]+", arg) if p]
    try:
        rgbs = [parse_hex(c) for c in raw]
        parse_hex(opts.vignette_color)
    except ValueError as e:
        ap.error(str(e))
    if not rgbs:
        ap.error("no colours found")
    if opts.sort:
        rgbs.sort(key=lambda c: rgb_to_oklab(c)[0])
    pal = Palette(rgbs)

    seed = opts.seed if opts.seed is not None else str(random.randrange(10 ** 6))
    root, ext = os.path.splitext(opts.output)
    ext = ext.lower() or ".svg"
    if ext not in (".svg", ".png"):
        ap.error("output must end in .svg or .png")
    if os.path.dirname(root):
        os.makedirs(os.path.dirname(root), exist_ok=True)

    styles = list(STYLES) if opts.style == "all" else [opts.style]
    for style in styles:
        for suffix, crop in crops:
            name = f"{root}-{style}" if opts.style == "all" else root
            path = f"{name}{suffix}{ext}"

            def make(full, style=style, crop=crop):
                return build_svg(style, w, h, pal, seed, opts, crop, full)
            if ext == ".svg":
                used, svg, _ = make(False)
                with open(path, "w") as f:
                    f.write(svg)
            else:
                used = svg_to_png(make, path, w, h, crop)
            cw, ch = crop[2:] if crop else (w, h)
            print(f"{path}  {cw}x{ch}  style={used}  seed={seed}")


if __name__ == "__main__":
    main()
