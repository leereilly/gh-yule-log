package main

import (
	"bytes"
	"flag"
	"io"
	"math/rand"
	"reflect"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestSettings(t *testing.T) {
	for _, tt := range []struct {
		name, theme, mode, palette, glyphs string
		args                               []string
		heat, wind, fps                    int
		ticker                             bool
	}{
		{"default", "fireplace", "classic", "fire", "ascii", nil, 65, 0, 33, true},
		{"legacy flag", "contribs", "classic", "github", "blocks", []string{"--contribs"}, 65, 0, 33, true},
		{"legacy single dash", "contribs", "classic", "github", "blocks", []string{"-contribs"}, 65, 0, 33, true},
		{"preset", "neon", "vortex", "neon", "sparks", []string{"--theme", "neon"}, 75, 0, 40, true},
		{"overrides", "neon", "embers", "ice", "ascii",
			[]string{"--heat", "30", "--theme", "neon", "--mode", "embers", "--palette", "ice", "--glyphs", "ascii", "--wind=-3", "--fps", "5", "--no-ticker"},
			30, -3, 5, false},
		{"contribs override", "contribs", "classic", "amber", "blocks",
			[]string{"--contribs", "--palette", "amber"}, 65, 0, 33, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c, err := parseSettings(tt.args, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			if themes[c.theme].name != tt.theme || modes[c.mode] != tt.mode ||
				palettes[c.palette].name != tt.palette || glyphNames[c.glyphs] != tt.glyphs ||
				c.heat != tt.heat || c.wind != tt.wind || c.fps != tt.fps || c.ticker != tt.ticker {
				t.Fatalf("unexpected settings: %+v", c)
			}
		})
	}
	for _, args := range [][]string{
		{"--theme", "unknown"}, {"--mode", "unknown"}, {"--palette", "unknown"}, {"--glyphs", "unknown"},
		{"--heat", "9"}, {"--heat", "86"}, {"--wind=-4"}, {"--wind=4"}, {"--fps", "4"}, {"--fps", "61"},
		{"--fps", "fast"}, {"--unknown"}, {"unexpected"},
	} {
		if _, err := parseSettings(args, io.Discard); err == nil {
			t.Errorf("expected an error for %v", args)
		}
	}
	var help bytes.Buffer
	if _, err := parseSettings([]string{"--help"}, &help); err != flag.ErrHelp || !strings.Contains(help.String(), "Live controls") {
		t.Fatalf("missing help: %v, %s", err, help.String())
	}
}

func TestControls(t *testing.T) {
	c, _ := parseSettings(nil, io.Discard)
	press := func(r rune) (bool, bool) {
		return c.handleKey(tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone))
	}
	for _, tt := range []struct {
		key        tcell.Key
		heat, wind int
	}{
		{tcell.KeyUp, 85, 0},
		{tcell.KeyDown, 10, 0},
		{tcell.KeyRight, 10, 3},
		{tcell.KeyLeft, 10, -3},
	} {
		for i := 0; i < 30; i++ {
			c.handleKey(tcell.NewEventKey(tt.key, 0, tcell.ModNone))
		}
		if c.heat != tt.heat || c.wind != tt.wind {
			t.Fatalf("unclamped arrow control: %+v", c)
		}
	}
	for i := 0; i < 30; i++ {
		press('+')
	}
	if c.fps != 60 {
		t.Fatal("speed must stop at 60")
	}
	for i := 0; i < 30; i++ {
		press('-')
	}
	if c.fps != 5 {
		t.Fatal("speed must stop at 5")
	}
	press('r')
	base := c
	for _, tt := range []struct {
		key   rune
		count int
	}{
		{'m', len(modes)}, {'c', len(palettes)}, {'g', len(glyphSets)}, {'t', len(themes)},
	} {
		for i := 0; i < tt.count; i++ {
			quit, reset := press(tt.key)
			if quit || (reset != (tt.key == 'm' || tt.key == 't')) {
				t.Fatalf("bad cycle result for %c", tt.key)
			}
		}
		if c.mode != base.mode || c.palette != base.palette || c.glyphs != base.glyphs || c.theme != base.theme {
			t.Fatalf("%c did not wrap around: %+v", tt.key, c)
		}
	}
	press(' ')
	press('?')
	press('i')
	press('u')
	if !c.paused || !c.help || c.ticker || !c.hideHUD {
		t.Fatalf("toggles not applied: %+v", c)
	}
	press('c')
	press('r')
	if c.custom || c.palette != base.palette || !c.paused || !c.help || c.ticker || !c.hideHUD {
		t.Fatalf("reset should restore theme but preserve UI toggles: %+v", c)
	}
	before := c
	if quit, reset := press('z'); quit || reset || c != before {
		t.Fatal("unbound keys should be ignored")
	}
	for _, ev := range []*tcell.EventKey{
		tcell.NewEventKey(tcell.KeyRune, 'q', tcell.ModNone),
		tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone),
		tcell.NewEventKey(tcell.KeyCtrlC, 0, tcell.ModNone),
	} {
		if quit, _ := c.handleKey(ev); !quit {
			t.Fatal("quit key ignored")
		}
	}
}

func TestModesAndSmallScreens(t *testing.T) {
	outputs := make(map[string][]int)
	for mode, name := range modes {
		t.Run(name, func(t *testing.T) {
			for _, size := range [][2]int{{0, 0}, {1, 1}, {1, 8}, {8, 1}, {80, 24}} {
				for _, wind := range []int{-3, 0, 3} {
					c, _ := parseSettings(nil, io.Discard)
					c.mode, c.wind = mode, wind
					f := newFire(size[0], size[1], rand.New(rand.NewSource(42)))
					total := 0
					for frame := 0; frame < 120; frame++ {
						f.step(c)
						for _, v := range f.cells {
							if v < 0 || v > 85 {
								t.Fatalf("out-of-range heat %d", v)
							}
							total += v
						}
					}
					if size[0]*size[1] > 0 && total == 0 {
						t.Fatalf("blank animation at %v, wind %d", size, wind)
					}
					if size == [2]int{80, 24} && wind == 0 {
						outputs[name] = append([]int(nil), f.cells...)
						before := append([]int(nil), f.cells...)
						c.paused = true
						f.step(c)
						if !reflect.DeepEqual(before, f.cells) || f.frame != 120 {
							t.Fatal("pause advanced the simulation")
						}
					}
				}
			}
		})
	}
	for i, a := range modes {
		for _, b := range modes[i+1:] {
			if reflect.DeepEqual(outputs[a], outputs[b]) {
				t.Errorf("%s and %s have identical motion", a, b)
			}
		}
	}
}

func TestHeatAndWindAffectEveryMode(t *testing.T) {
	for i, name := range modes {
		run := func(heat, wind int) []int {
			c, _ := parseSettings(nil, io.Discard)
			c.mode, c.heat, c.wind = i, heat, wind
			f := newFire(60, 20, rand.New(rand.NewSource(7)))
			for frame := 0; frame < 80; frame++ {
				f.step(c)
			}
			return f.cells
		}
		base := run(65, 0)
		if reflect.DeepEqual(base, run(65, 3)) || reflect.DeepEqual(base, run(10, 0)) {
			t.Errorf("%s ignores heat or wind", name)
		}
	}
}

func TestThemeRenderingAndHelp(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	defer s.Fini()
	for _, size := range [][2]int{{1, 1}, {3, 2}, {100, 30}} {
		s.SetSize(size[0], size[1])
		for i, preset := range themes {
			c, err := parseSettings([]string{"--theme", preset.name}, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			f := newFire(size[0], size[1], rand.New(rand.NewSource(42)))
			for frame := 0; frame < 30; frame++ {
				f.step(c)
			}
			f.draw(s, c)
			c.help = true
			drawHUD(s, c)
			s.Show()
			ch, _, _, _ := s.GetContent(0, 0)
			if ch != '?' {
				t.Fatalf("missing help hint for theme %d", i)
			}
			c.help, c.hideHUD = false, true
			f.draw(s, c)
			drawHUD(s, c)
			ch, _, style, _ := s.GetContent(0, 0)
			v := f.cells[0]
			if ch != glyphSets[c.glyphs][clamp(v, 0, 9)] {
				t.Fatalf("overlay was not cleared for %s", preset.name)
			}
			foreground, background, _ := style.Decompose()
			level := 0
			if v > 15 {
				level = 3
			} else if v > 9 {
				level = 2
			} else if v > 4 {
				level = 1
			}
			if foreground != palettes[c.palette].colors[level] || background != tcell.ColorBlack {
				t.Fatalf("incorrect palette for %s", preset.name)
			}
		}
	}
}
