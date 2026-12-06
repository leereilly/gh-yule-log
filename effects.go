package main

import (
	"flag"
	"fmt"
	"io"
	"math"
	"math/rand"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
)

var modes = []string{"classic", "bonfire", "embers", "aurora", "vortex"}
var glyphNames = []string{"ascii", "blocks", "sparks"}
var glyphSets = [][]rune{
	[]rune(" .:^*xsS#$"),
	{' ', '⬝', '⬝', '⯀', '⯀', '◼', '◼', '■', '■', '■'},
	[]rune(" .'+*oxO@#"),
}

type palette struct {
	name   string
	colors [4]tcell.Color
}

var palettes = []palette{
	{"fire", [4]tcell.Color{tcell.ColorMaroon, tcell.ColorRed, tcell.ColorDarkOrange, tcell.ColorYellow}},
	{"github", [4]tcell.Color{rgb(0x9be9a8), rgb(0x40c463), rgb(0x30a14e), rgb(0x216e39)}},
	{"aurora", [4]tcell.Color{rgb(0x263b80), rgb(0x7855cc), rgb(0x20c997), rgb(0xb4ffe5)}},
	{"neon", [4]tcell.Color{rgb(0x602080), rgb(0xe033bd), rgb(0x40cfff), rgb(0xffe6ff)}},
	{"ice", [4]tcell.Color{rgb(0x183b80), rgb(0x287fd1), rgb(0x65ddff), rgb(0xe0ffff)}},
	{"amber", [4]tcell.Color{rgb(0x603000), rgb(0xb85d00), rgb(0xffa000), rgb(0xffdf80)}},
}

func rgb(hex int32) tcell.Color {
	return tcell.NewRGBColor((hex>>16)&255, (hex>>8)&255, hex&255)
}

type theme struct {
	name, mode, palette, glyphs string
	heat, wind, fps             int
}

var themes = []theme{
	{"fireplace", "classic", "fire", "ascii", 65, 0, 33},
	{"campfire", "embers", "fire", "sparks", 55, 0, 25},
	{"bonfire", "bonfire", "fire", "ascii", 80, 0, 40},
	{"windy", "classic", "fire", "ascii", 70, 2, 33},
	{"aurora", "aurora", "aurora", "blocks", 60, 0, 25},
	{"neon", "vortex", "neon", "sparks", 75, 0, 40},
	{"frost", "classic", "ice", "sparks", 60, -1, 30},
	{"retro", "classic", "amber", "ascii", 65, 0, 25},
	{"contribs", "classic", "github", "blocks", 65, 0, 33},
}

type settings struct {
	theme, mode, palette, glyphs int
	heat, wind, fps              int
	paused, help, hideHUD        bool
	ticker, custom               bool
}

func indexOf(names []string, name string) int {
	for i, candidate := range names {
		if candidate == name {
			return i
		}
	}
	return -1
}

func paletteNames() []string {
	var names []string
	for _, p := range palettes {
		names = append(names, p.name)
	}
	return names
}

func themeNames() []string {
	var names []string
	for _, t := range themes {
		names = append(names, t.name)
	}
	return names
}

func (c *settings) applyTheme(i int) {
	t := themes[i]
	c.theme = i
	c.mode = indexOf(modes, t.mode)
	c.palette = indexOf(paletteNames(), t.palette)
	c.glyphs = indexOf(glyphNames, t.glyphs)
	c.heat, c.wind, c.fps = t.heat, t.wind, t.fps
	c.custom = false
}

func parseSettings(args []string, output io.Writer) (settings, error) {
	c := settings{ticker: true}
	fs := flag.NewFlagSet("gh yule-log", flag.ContinueOnError)
	fs.SetOutput(output)
	themeName := fs.String("theme", "fireplace", "Preset: "+strings.Join(themeNames(), ", "))
	modeName := fs.String("mode", "", "Motion override: "+strings.Join(modes, ", "))
	paletteName := fs.String("palette", "", "Color override: "+strings.Join(paletteNames(), ", "))
	glyphName := fs.String("glyphs", "", "Glyph override: "+strings.Join(glyphNames, ", "))
	contribs := fs.Bool("contribs", false, "Use the contribs theme (alias for --theme contribs)")
	heat := fs.Int("heat", 65, "Heat override (10-85)")
	wind := fs.Int("wind", 0, "Wind override (-3 left to 3 right)")
	fps := fs.Int("fps", 33, "Animation speed override (5-60 frames/sec)")
	noTicker := fs.Bool("no-ticker", false, "Hide the git ticker")
	fs.Usage = func() {
		fmt.Fprintln(output, "Usage: gh yule-log [options]\nLive controls: m motion, c colors, t theme, g glyphs, arrows heat/wind,\n+/- speed, Space pause, i ticker, u HUD, ? help, r reset theme, q quit.")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return c, err
	}
	if fs.NArg() != 0 {
		return c, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	if *contribs {
		*themeName = "contribs"
	}
	ti := indexOf(themeNames(), *themeName)
	if ti < 0 {
		return c, fmt.Errorf("unknown theme %q (choose %s)", *themeName, strings.Join(themeNames(), ", "))
	}
	c.applyTheme(ti)
	for _, option := range []struct {
		name, value string
		names       []string
		target      *int
	}{
		{"mode", *modeName, modes, &c.mode},
		{"palette", *paletteName, paletteNames(), &c.palette},
		{"glyphs", *glyphName, glyphNames, &c.glyphs},
	} {
		if option.value == "" {
			continue
		}
		i := indexOf(option.names, option.value)
		if i < 0 {
			return c, fmt.Errorf("unknown %s %q (choose %s)", option.name, option.value, strings.Join(option.names, ", "))
		}
		*option.target = i
		c.custom = true
	}
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "heat":
			c.heat, c.custom = *heat, true
		case "wind":
			c.wind, c.custom = *wind, true
		case "fps":
			c.fps, c.custom = *fps, true
		}
	})
	if c.heat < 10 || c.heat > 85 || c.wind < -3 || c.wind > 3 || c.fps < 5 || c.fps > 60 {
		return c, fmt.Errorf("heat must be 10-85, wind -3 to 3, and fps 5-60")
	}
	c.ticker = !*noTicker
	return c, nil
}

func clamp(v, low, high int) int {
	if v < low {
		return low
	}
	if v > high {
		return high
	}
	return v
}

func (c settings) delay() time.Duration {
	return time.Second / time.Duration(c.fps)
}

// handleKey returns whether to quit and whether the simulation needs clearing.
func (c *settings) handleKey(ev *tcell.EventKey) (bool, bool) {
	switch ev.Key() {
	case tcell.KeyEscape, tcell.KeyCtrlC:
		return true, false
	case tcell.KeyUp:
		c.heat = clamp(c.heat+5, 10, 85)
	case tcell.KeyDown:
		c.heat = clamp(c.heat-5, 10, 85)
	case tcell.KeyLeft:
		c.wind = clamp(c.wind-1, -3, 3)
	case tcell.KeyRight:
		c.wind = clamp(c.wind+1, -3, 3)
	case tcell.KeyRune:
		switch ev.Rune() {
		case 'q', 'Q':
			return true, false
		case 'm':
			c.mode = (c.mode + 1) % len(modes)
			c.custom = true
			return false, true
		case 'c':
			c.palette = (c.palette + 1) % len(palettes)
		case 'g':
			c.glyphs = (c.glyphs + 1) % len(glyphSets)
		case 't':
			c.applyTheme((c.theme + 1) % len(themes))
			return false, true
		case 'r':
			c.applyTheme(c.theme)
			return false, true
		case '+', '=':
			c.fps = clamp(c.fps+5, 5, 60)
		case '-', '_':
			c.fps = clamp(c.fps-5, 5, 60)
		case ' ':
			c.paused = !c.paused
			return false, false
		case '?', 'h':
			c.help = !c.help
			return false, false
		case 'i':
			c.ticker = !c.ticker
			return false, false
		case 'u':
			c.hideHUD = !c.hideHUD
			return false, false
		default:
			return false, false
		}
	default:
		return false, false
	}
	c.custom = true
	return false, false
}

type fire struct {
	width, height int
	cells, next   []int
	frame         int
	rng           *rand.Rand
}

func newFire(width, height int, rng *rand.Rand) *fire {
	return &fire{width: width, height: height, cells: make([]int, width*height), next: make([]int, width*height), rng: rng}
}

func (f *fire) sample(x, y int) int {
	if y < 0 || y >= f.height {
		return 0
	}
	x = ((x % f.width) + f.width) % f.width
	return f.cells[y*f.width+x]
}

func (f *fire) step(c settings) {
	if f.width == 0 || f.height == 0 || c.paused {
		return
	}
	mode := modes[c.mode]
	sources := clamp(f.width*c.heat/(9*65), 1, f.width)
	if mode == "bonfire" {
		sources = clamp(sources*3, 1, f.width)
	}
	for i := 0; i < sources; i++ {
		x := f.rng.Intn(f.width)
		if mode == "bonfire" {
			x = (x + f.rng.Intn(f.width)) / 2
		}
		f.cells[(f.height-1)*f.width+x] = c.heat
		if mode == "embers" && f.rng.Intn(3) == 0 {
			y := f.rng.Intn(f.height)
			f.cells[y*f.width+x] = c.heat / 2
		}
	}
	for y := 0; y < f.height; y++ {
		for x := 0; x < f.width; x++ {
			drift := c.wind
			if mode == "vortex" {
				drift += int(math.Round(2 * math.Sin(float64(y)*0.3-float64(f.frame)*0.12)))
			}
			sx := x - drift
			v := (f.sample(x, y) + f.sample(sx+1, y) + f.sample(sx, y+1) + f.sample(sx+1, y+1)) / 4
			switch mode {
			case "bonfire":
				v = (f.sample(x, y) + 2*f.sample(sx, y+1) + f.sample(sx, y+2)) / 4
			case "embers":
				v = f.sample(sx, y+1) - 2
				if y == f.height-1 {
					v = f.sample(x, y) - 3
				}
			case "aurora":
				phase := float64(x)*0.15 + math.Sin(float64(y)*0.12+float64(f.frame)*0.025)*2 - float64(f.frame)*0.04
				phase -= float64(c.wind*f.frame) * 0.015
				ribbon := math.Pow((math.Sin(phase)+1)/2, 6)
				envelope := 0.2 + 0.8*math.Sin(math.Pi*float64(y+1)/float64(f.height+1))
				v = int(float64(c.heat) * 0.45 * ribbon * envelope)
			}
			f.next[y*f.width+x] = clamp(v, 0, 85)
		}
	}
	f.cells, f.next = f.next, f.cells
	f.frame++
}

func (f *fire) draw(s tcell.Screen, c settings) {
	var styles [4]tcell.Style
	for i, color := range palettes[c.palette].colors {
		styles[i] = tcell.StyleDefault.Background(tcell.ColorBlack).Foreground(color)
	}
	styles[3] = styles[3].Bold(c.palette != 1)
	chars := glyphSets[c.glyphs]
	for y := 0; y < f.height; y++ {
		for x := 0; x < f.width; x++ {
			v := f.cells[y*f.width+x]
			level := 0
			switch {
			case v > 15:
				level = 3
			case v > 9:
				level = 2
			case v > 4:
				level = 1
			}
			s.SetContent(x, y, chars[clamp(v, 0, len(chars)-1)], nil, styles[level])
		}
	}
}

func drawLine(s tcell.Screen, y int, text string) {
	width, height := s.Size()
	if y < 0 || y >= height {
		return
	}
	runes := []rune(text)
	style := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack)
	for x := 0; x < width; x++ {
		ch := ' '
		if x < len(runes) {
			ch = runes[x]
		}
		s.SetContent(x, y, ch, nil, style)
	}
}

func drawHUD(s tcell.Screen, c settings) {
	if !c.hideHUD {
		name := themes[c.theme].name
		if c.custom {
			name += "*"
		}
		state := ""
		if c.paused {
			state = " PAUSED"
		}
		drawLine(s, 0, fmt.Sprintf("? help | %s %s/%s heat:%d wind:%+d fps:%d%s | q quit",
			name, modes[c.mode], palettes[c.palette].name, c.heat, c.wind, c.fps, state))
	}
	if c.help {
		for i, line := range []string{
			"YULE LOG CONTROLS",
			"m motion   c colors   t theme   g glyphs",
			"Up/Down heat   Left/Right wind   +/- speed",
			"Space pause   i git ticker   u status bar",
			"r reset theme   h/? help   q/Esc/Ctrl-C quit",
			"Modes: " + strings.Join(modes, ", "),
			"Colors: " + strings.Join(paletteNames(), ", "),
			"Theme * means customized. Try --help for startup flags.",
		} {
			drawLine(s, i+1, line)
		}
	}
}
