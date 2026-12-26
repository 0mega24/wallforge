# Colours and files

This page says how to give wallforge colours and where the pictures go.

## Colours

Colours are hex values (`1e1e2e`, `'#1e1e2e'`, `abc`), separated by spaces or commas. Put quotes around a value
that starts with `#`, or your shell reads it as a comment.

`-` reads colours from standard input. It takes every word of 3 or 6 hex digits, so a word such as `facade` in
that text is a colour too.

```sh
wallforge - -o wall.svg < palettes/nord.txt
```

The order matters. Many styles use the first colour as the background, and a ramp from dark to light works well.
`--sort` orders the colours from dark to light. One colour gives five shades of it.

> [!WARNING]
> `--vignette` and `--grain` take an optional number. A colour made only of digits, such as `112233`, directly
> after one of them is read as that number, and wallforge stops with an error. Give the colours first.

## Files

`-o` names the output file. It ends in `.svg` or `.png`; without an ending, wallforge adds `.svg`. It makes the
folder if it does not exist, and it replaces a file that is there.

| You run | You get |
| --- | --- |
| `-o wall.png` | `wall.png` |
| `-t all -o wall.png` | `wall-waves.png`, `wall-peaks.png` and so on |
| `-m` with two monitors, `-o wall.png` | `wall-1.png`, `wall-2.png`, `wall-span.png` |
