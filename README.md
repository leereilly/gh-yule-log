# GitHub Yule Log

![Yule Log GIF](screencap.gif)

A [GitHub CLI](https://cli.github.com/) extension that turns your terminal into a festive, animated Yule log :fire:

Enjoy your Git logs over toasted marshmallows and your favorite beverage :beers:

Vibe-coded with GitHub Copilot Agent and GPT-5.1 the week before Christmas 2025.

## Requirements

- `gh` (GitHub CLI) installed and configured
- A modern terminal that supports ANSI colors

## Installation

```bash
gh extension install leereilly/gh-yule-log
```

For local development:

```bash
git clone leereilly/gh-yule-log
cd gh-yule-log
gh extension install .
```

## Usage

Run the extension with:

```bash
gh yule-log
```

![](images/gh-yule-log-vanilla.gif)

And thanks to [@shplok](https://github.com/shplok) via [#7](https://github.com/leereilly/gh-yule-log/pull/7) you can now press <kbd>↑</kbd> or <kbd>↓</kbd> to adjust flame intensity.

Try the experimental `--contribs` flag to see a Yule log themed around your GitHub contributions:

```bash
gh yule-log --contribs
```

![](images/gh-yule-log-contribs.gif)

### Themes, motion, and colors

Pick a preset, or mix its motion, colors, and glyphs with overrides:

```bash
gh yule-log --theme aurora
gh yule-log --theme neon
gh yule-log --theme retro --mode embers --wind 2
gh yule-log --mode bonfire --palette ice --heat 80 --fps 40
```

| Theme | Look |
| --- | --- |
| `fireplace` | The original warm ASCII fire (default) |
| `campfire` | Drifting sparks and glowing embers |
| `bonfire` | Dense, center-fed flames |
| `windy` | A windswept fireplace |
| `aurora` | Rippling green and violet light curtains |
| `neon` | Pink and cyan swirling plasma |
| `frost` | Icy blue flames |
| `retro` | Amber monochrome fire |
| `contribs` | GitHub greens and contribution-style blocks |

Motion modes: `classic`, `bonfire`, `embers`, `aurora`, `vortex`.
Palettes: `fire`, `github`, `aurora`, `neon`, `ice`, `amber`.
Glyph sets: `ascii`, `blocks`, `sparks`.

Use `--theme`, `--mode`, `--palette`, and `--glyphs` to select them.
Tune `--heat` (10–85), `--wind` (-3 left to 3 right), and `--fps` (5–60).
Explicit overrides take precedence over the preset regardless of argument order.
`--contribs` selects the `contribs` preset, even when `--theme` is also supplied.
Use `--no-ticker` to start without the Git log, or `--help` for all options.
RGB palettes look best in a true-color terminal.

### Live controls

| Key | Action |
| --- | --- |
| <kbd>↑</kbd> / <kbd>↓</kbd> | Increase / decrease heat |
| <kbd>←</kbd> / <kbd>→</kbd> | Blow left / right (center at zero) |
| <kbd>m</kbd> | Cycle motion modes |
| <kbd>c</kbd> | Cycle color palettes |
| <kbd>t</kbd> | Cycle themed presets |
| <kbd>g</kbd> | Cycle glyph sets |
| <kbd>+</kbd> / <kbd>-</kbd> | Speed up / slow down |
| <kbd>Space</kbd> | Pause / resume flames and ticker |
| <kbd>i</kbd> | Toggle the Git ticker |
| <kbd>u</kbd> | Toggle the status bar |
| <kbd>h</kbd> / <kbd>?</kbd> | Toggle on-screen help |
| <kbd>r</kbd> | Restore the current theme's defaults |
| <kbd>q</kbd> / <kbd>Esc</kbd> / <kbd>Ctrl-C</kbd> | Quit |

The status bar shows your current settings; `*` marks a customized preset.
Changing themes resets motion, palette, glyphs, heat, wind, and speed, but preserves
pause and display toggles. Unassigned keys are ignored rather than exiting.
Settings apply to the current session; use flags to start with the same combination again.

## Inspiration

I was surfing Netflix the other night and was astonished at how many [branded Yule logs there were](https://youtu.be/ytMdeo9Re1k?si=Fowy4F-40MmdwMcp). I figured GitHub should get in on that action! Also inspired by [@msimpson's curses-based ASCII art fire art from back in the day](https://gist.github.com/msimpson/1096950).

## License

This project is licensed under the MIT License - see the [LICENSE.md](LICENSE.md) file for details.
