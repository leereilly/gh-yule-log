# GitHub Yule Log

[![Built with GitHub Copilot CLI](https://img.shields.io/badge/Built%20with-GitHub%20Copilot%20CLI-24292f?logo=githubcopilot&logoColor=white)](https://github.com/features/copilot/cli)
[![Built with ChatGPT](https://img.shields.io/badge/Built%20with-ChatGPT-087f5b)](https://chatgpt.com/)
[![Built with Go](https://img.shields.io/badge/Built%20with-Go-007d9c?logo=go&logoColor=white)](https://go.dev/)
[![Open Source: MIT](https://img.shields.io/badge/Open%20Source-MIT-216e39)](LICENSE.md)
![No Elves Were Harmed](https://img.shields.io/badge/No%20Elves%20Were%20Harmed-176b3a)
![Merry Christmas](https://img.shields.io/badge/Merry%20Christmas-b22222)

<!-- marketing-hero:start -->

![Terminal flames cycling through fireplace, aurora, neon, retro above a scrolling North Pole commit log](images/marketing/hero.svg)

<!-- marketing-hero:end -->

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

## Marketing kit

Generate every preview below and refresh this gallery with one command:

```bash
./scripts/generate-marketing-kit.sh
```

Requires Go (the same toolchain as the app). No browser, encoder, font download,
or additional packages are needed. You can also use `gh yule-log marketing-kit`
from this checkout. See `./scripts/generate-marketing-kit.sh --help` for options.

The SVGs have a **3840 x 2160** canvas and remain sharp at any size. The opening
`hero.svg` cycles through fireplace, aurora, neon, and retro in a seamless
16-second loop by default, with one-second eased crossfades, including the return to fireplace.
The opening animation scrolls fictional commits from Santa, the workshop elves, Rudolph, and friends.
Each individual preview's default loop lasts four seconds at 24 export frames per second, with each preset's actual
simulation speed preserved. Exports use the real renderer, a fixed random seed,
and an eased overlap of simulated heat fields to join the loop without reversing
the flames. The final-to-first transition is an ordinary forward simulation step.
The paused preview is intentionally a still.

```bash
# Longer loops; overwrite the generated assets and update the gallery.
./scripts/generate-marketing-kit.sh --frames 144 --fps 24

# Export elsewhere without changing the README.
./scripts/generate-marketing-kit.sh --out /tmp/yule-log-kit --readme ""
```

`images/marketing/manifest.json` records commands, export settings, and SHA-256
hashes. The same seed and options reproduce the same files. The generator only
replaces its named outputs, the marked opening animation, and the gallery below, leaving other README
content alone.

### Animated gallery

All themes, modes, palettes, and glyph sets are included, plus representative
heat, wind, speed, pause, ticker, status, help, and clean-display controls.
Previews show only the terminal animation on black, without decorative cards,
titles, or captions inside the image. Labels and commands remain below each preview.
The status bar and ticker are hidden unless demonstrating those controls.
Ticker examples use fictional demo commits, never local repository history.
SVG animation requires an SMIL-capable viewer such as a modern browser.
Reduced-motion viewers see a still poster instead.

<!-- marketing-gallery:start -->


### Themes

| Preview | Preview |
| --- | --- |
| **fireplace**<br><img src="images/marketing/theme-fireplace.svg" alt="Themes: fireplace" width="440" loading="lazy"><br><code>gh yule-log --theme fireplace</code> | **campfire**<br><img src="images/marketing/theme-campfire.svg" alt="Themes: campfire" width="440" loading="lazy"><br><code>gh yule-log --theme campfire</code> |
| **bonfire**<br><img src="images/marketing/theme-bonfire.svg" alt="Themes: bonfire" width="440" loading="lazy"><br><code>gh yule-log --theme bonfire</code> | **windy**<br><img src="images/marketing/theme-windy.svg" alt="Themes: windy" width="440" loading="lazy"><br><code>gh yule-log --theme windy</code> |
| **aurora**<br><img src="images/marketing/theme-aurora.svg" alt="Themes: aurora" width="440" loading="lazy"><br><code>gh yule-log --theme aurora</code> | **neon**<br><img src="images/marketing/theme-neon.svg" alt="Themes: neon" width="440" loading="lazy"><br><code>gh yule-log --theme neon</code> |
| **frost**<br><img src="images/marketing/theme-frost.svg" alt="Themes: frost" width="440" loading="lazy"><br><code>gh yule-log --theme frost</code> | **retro**<br><img src="images/marketing/theme-retro.svg" alt="Themes: retro" width="440" loading="lazy"><br><code>gh yule-log --theme retro</code> |
| **contribs**<br><img src="images/marketing/theme-contribs.svg" alt="Themes: contribs" width="440" loading="lazy"><br><code>gh yule-log --theme contribs</code> | |

### Motion modes

| Preview | Preview |
| --- | --- |
| **classic**<br><img src="images/marketing/mode-classic.svg" alt="Motion modes: classic" width="440" loading="lazy"><br><code>gh yule-log --mode classic</code> | **bonfire**<br><img src="images/marketing/mode-bonfire.svg" alt="Motion modes: bonfire" width="440" loading="lazy"><br><code>gh yule-log --mode bonfire</code> |
| **embers**<br><img src="images/marketing/mode-embers.svg" alt="Motion modes: embers" width="440" loading="lazy"><br><code>gh yule-log --mode embers</code> | **aurora**<br><img src="images/marketing/mode-aurora.svg" alt="Motion modes: aurora" width="440" loading="lazy"><br><code>gh yule-log --mode aurora</code> |
| **vortex**<br><img src="images/marketing/mode-vortex.svg" alt="Motion modes: vortex" width="440" loading="lazy"><br><code>gh yule-log --mode vortex</code> | |

### Color palettes

| Preview | Preview |
| --- | --- |
| **fire**<br><img src="images/marketing/palette-fire.svg" alt="Color palettes: fire" width="440" loading="lazy"><br><code>gh yule-log --palette fire</code> | **github**<br><img src="images/marketing/palette-github.svg" alt="Color palettes: github" width="440" loading="lazy"><br><code>gh yule-log --palette github</code> |
| **aurora**<br><img src="images/marketing/palette-aurora.svg" alt="Color palettes: aurora" width="440" loading="lazy"><br><code>gh yule-log --palette aurora</code> | **neon**<br><img src="images/marketing/palette-neon.svg" alt="Color palettes: neon" width="440" loading="lazy"><br><code>gh yule-log --palette neon</code> |
| **ice**<br><img src="images/marketing/palette-ice.svg" alt="Color palettes: ice" width="440" loading="lazy"><br><code>gh yule-log --palette ice</code> | **amber**<br><img src="images/marketing/palette-amber.svg" alt="Color palettes: amber" width="440" loading="lazy"><br><code>gh yule-log --palette amber</code> |

### Glyph sets

| Preview | Preview |
| --- | --- |
| **ascii**<br><img src="images/marketing/glyphs-ascii.svg" alt="Glyph sets: ascii" width="440" loading="lazy"><br><code>gh yule-log --glyphs ascii</code> | **blocks**<br><img src="images/marketing/glyphs-blocks.svg" alt="Glyph sets: blocks" width="440" loading="lazy"><br><code>gh yule-log --glyphs blocks</code> |
| **sparks**<br><img src="images/marketing/glyphs-sparks.svg" alt="Glyph sets: sparks" width="440" loading="lazy"><br><code>gh yule-log --glyphs sparks</code> | |

### Controls

| Preview | Preview |
| --- | --- |
| **Low heat**<br><img src="images/marketing/control-heat-low.svg" alt="Controls: Low heat" width="440" loading="lazy"><br><code>gh yule-log --heat 25</code> | **High heat**<br><img src="images/marketing/control-heat-high.svg" alt="Controls: High heat" width="440" loading="lazy"><br><code>gh yule-log --heat 85</code> |
| **Wind / left**<br><img src="images/marketing/control-wind-left.svg" alt="Controls: Wind / left" width="440" loading="lazy"><br><code>gh yule-log --wind -3</code> | **Wind / right**<br><img src="images/marketing/control-wind-right.svg" alt="Controls: Wind / right" width="440" loading="lazy"><br><code>gh yule-log --wind 3</code> |
| **Slow burn**<br><img src="images/marketing/control-speed-slow.svg" alt="Controls: Slow burn" width="440" loading="lazy"><br><code>gh yule-log --fps 10</code> | **Fast flames**<br><img src="images/marketing/control-speed-fast.svg" alt="Controls: Fast flames" width="440" loading="lazy"><br><code>gh yule-log --fps 60</code> |
| **Take a breather**<br><img src="images/marketing/control-paused.svg" alt="Controls: Take a breather" width="440" loading="lazy"><br><code>gh yule-log</code><br>Press <kbd>Space</kbd> | **Git logs, toasted**<br><img src="images/marketing/control-ticker.svg" alt="Controls: Git logs, toasted" width="440" loading="lazy"><br><code>gh yule-log</code><br>Fictional demo commits; <kbd>i</kbd> toggles the ticker |
| **Live settings**<br><img src="images/marketing/control-status.svg" alt="Controls: Live settings" width="440" loading="lazy"><br><code>gh yule-log</code><br>Default status bar; <kbd>u</kbd> toggles it | **At your fingertips**<br><img src="images/marketing/control-help.svg" alt="Controls: At your fingertips" width="440" loading="lazy"><br><code>gh yule-log</code><br>Press <kbd>?</kbd> |
| **Just the fire**<br><img src="images/marketing/control-clean.svg" alt="Controls: Just the fire" width="440" loading="lazy"><br><code>gh yule-log --no-ticker</code><br>Press <kbd>u</kbd> | |

<!-- marketing-gallery:end -->

## Inspiration

I was surfing Netflix the other night and was astonished at how many [branded Yule logs there were](https://youtu.be/ytMdeo9Re1k?si=Fowy4F-40MmdwMcp). I figured GitHub should get in on that action! Also inspired by [@msimpson's curses-based ASCII art fire art from back in the day](https://gist.github.com/msimpson/1096950).

## License

This project is licensed under the MIT License - see the [LICENSE.md](LICENSE.md) file for details.
