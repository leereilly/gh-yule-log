package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"flag"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"
)

const (
	marketingWidth     = 80
	marketingHeight    = 24
	marketingCellWidth = 12
	galleryStart       = "<!-- marketing-gallery:start -->"
	galleryEnd         = "<!-- marketing-gallery:end -->"
	heroStart          = "<!-- marketing-hero:start -->"
	heroEnd            = "<!-- marketing-hero:end -->"
)

var marketingHeroThemes = []string{"fireplace", "aurora", "neon", "retro"}

const marketingHeroLog = "0000001\tSanta Claus\tjust now\tfix: check the nice list twice\n" +
	"0000002\tWorkshop Elves\t1 min ago\tfeat: wrap gifts in parallel\n" +
	"0000003\tRudolph\t2 min ago\tfix: enable nose in low visibility\n" +
	"0000004\tMrs. Claus\t5 min ago\ttest: verify cookie-to-milk ratio\n" +
	"0000005\tSleigh Ops\t8 min ago\tperf: cache chimney coordinates\n" +
	"0000006\tFrosty\t12 min ago\tfix: keep snowmen out of hot reload"

type marketingExample struct {
	ID       string   `json:"id"`
	Category string   `json:"category"`
	Title    string   `json:"title"`
	Args     []string `json:"args"`
	Keys     string   `json:"keys,omitempty"`
}

func marketingExamples() []marketingExample {
	var examples []marketingExample
	for _, t := range themes {
		examples = append(examples, marketingExample{
			ID: "theme-" + t.name, Category: "Themes", Title: t.name, Args: []string{"--theme", t.name},
		})
	}
	for _, mode := range modes {
		examples = append(examples, marketingExample{
			ID: "mode-" + mode, Category: "Motion modes", Title: mode, Args: []string{"--mode", mode},
		})
	}
	for _, p := range palettes {
		examples = append(examples, marketingExample{
			ID: "palette-" + p.name, Category: "Color palettes", Title: p.name, Args: []string{"--palette", p.name},
		})
	}
	for _, glyph := range glyphNames {
		examples = append(examples, marketingExample{
			ID: "glyphs-" + glyph, Category: "Glyph sets", Title: glyph, Args: []string{"--glyphs", glyph},
		})
	}
	for _, example := range []marketingExample{
		{ID: "heat-low", Title: "Low heat", Args: []string{"--heat", "25"}},
		{ID: "heat-high", Title: "High heat", Args: []string{"--heat", "85"}},
		{ID: "wind-left", Title: "Wind / left", Args: []string{"--wind", "-3"}},
		{ID: "wind-right", Title: "Wind / right", Args: []string{"--wind", "3"}},
		{ID: "speed-slow", Title: "Slow burn", Args: []string{"--fps", "10"}},
		{ID: "speed-fast", Title: "Fast flames", Args: []string{"--fps", "60"}},
		{ID: "paused", Title: "Take a breather", Keys: "Space"},
		{ID: "ticker", Title: "Git logs, toasted", Keys: "i"},
		{ID: "status", Title: "Live settings", Keys: "u"},
		{ID: "help", Title: "At your fingertips", Keys: "?"},
		{ID: "clean", Title: "Just the fire", Args: []string{"--no-ticker"}, Keys: "u"},
	} {
		example.ID = "control-" + example.ID
		example.Category = "Controls"
		examples = append(examples, example)
	}
	return examples
}

type marketingOptions struct {
	out, readme string
	frames, fps int
	seed        int64
}

func runMarketing(args []string, output io.Writer) error {
	options := marketingOptions{}
	fs := flag.NewFlagSet("marketing-kit", flag.ContinueOnError)
	fs.SetOutput(output)
	fs.StringVar(&options.out, "out", "images/marketing", "SVG and manifest output directory")
	fs.StringVar(&options.readme, "readme", "README.md", "README with gallery markers (empty to skip)")
	fs.IntVar(&options.frames, "frames", 96, "Frames per loop (24-240)")
	fs.IntVar(&options.fps, "fps", 24, "Export frame rate (12-60); simulation speed still follows each preset")
	fs.Int64Var(&options.seed, "seed", 42, "Deterministic simulation seed")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	if options.frames < 24 || options.frames > 240 || options.fps < 12 || options.fps > 60 || options.out == "" {
		return fmt.Errorf("frames must be 24-240, fps 12-60, and out must not be empty")
	}
	return generateMarketing(options, output)
}

func marketingSettings(example marketingExample) (settings, error) {
	c, err := parseSettings(example.Args, io.Discard)
	if err != nil {
		return c, err
	}
	c.ticker, c.hideHUD = false, true
	switch example.ID {
	case "control-paused":
		c.paused, c.hideHUD = true, false
	case "control-ticker":
		c.ticker = true
	case "control-status":
		c.hideHUD = false
	case "control-help":
		c.help = true
	}
	return c, nil
}

// Warm up the actual simulation, then sample it at the export frame rate.
func marketingSamples(c settings, count, fps int, seed int64) [][]int {
	f := newFire(marketingWidth, marketingHeight, rand.New(rand.NewSource(seed)))
	c.paused = false
	for i := 0; i < 180; i++ {
		f.step(c)
	}
	samples := make([][]int, count)
	step := 0
	for i := range samples {
		target := i * c.fps / fps
		for step < target {
			f.step(c)
			step++
		}
		samples[i] = append([]int(nil), f.cells...)
	}
	return samples
}

// Blend a continuation of the tail into the opening, never reverse the fire.
// The last frame is samples[n-1] and the first is samples[n]: the seam is
// an ordinary simulation step. Smoothstep gives the interior splice eased ends.
func seamlessFrames(samples [][]int, n, overlap int) [][]int {
	frames := make([][]int, n)
	for i := range frames {
		frames[i] = append([]int(nil), samples[i]...)
		if i >= overlap {
			continue
		}
		t := float64(i) / float64(overlap)
		weight := t * t * (3 - 2*t)
		for j := range frames[i] {
			frames[i][j] = int(math.Round(float64(samples[n+i][j])*(1-weight) + float64(samples[i][j])*weight))
		}
	}
	return frames
}

func escapeSVG(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func svgColor(color tcell.Color) string {
	r, g, b := color.RGB()
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

func marketingCommand(example marketingExample) string {
	command := "gh yule-log"
	if len(example.Args) > 0 {
		command += " " + strings.Join(example.Args, " ")
	}
	return command
}

func svgFrame(w io.Writer, screen tcell.Screen) {
	// Explicit x positions keep the grid aligned across font fallback and
	// contribution glyphs, without embedding a platform-specific font.
	width, height := screen.Size()
	for y := 0; y < height; y++ {
		type textRun struct {
			color string
			bold  bool
			x     []string
			text  strings.Builder
		}
		var runs []*textRun
		for x := 0; x < width; x++ {
			ch, _, style, _ := screen.GetContent(x, y)
			if ch == ' ' || ch == 0 {
				continue
			}
			foreground, _, attrs := style.Decompose()
			color := svgColor(foreground)
			bold := attrs&tcell.AttrBold != 0
			var run *textRun
			for _, candidate := range runs {
				if candidate.color == color && candidate.bold == bold {
					run = candidate
					break
				}
			}
			if run == nil {
				run = &textRun{color: color, bold: bold}
				runs = append(runs, run)
			}
			run.x = append(run.x, strconv.Itoa(x*marketingCellWidth))
			run.text.WriteRune(ch)
		}
		for _, run := range runs {
			weight := ""
			if run.bold {
				weight = ` font-weight="700"`
			}
			fmt.Fprintf(w, `<text fill="%s"%s x="%s" y="%.1f">%s</text>`+"\n",
				run.color, weight, strings.Join(run.x, " "), float64(y+1)*22.5-4, escapeSVG(run.text.String()))
		}
	}
}

func frameVisibility(i, count int) (string, string) {
	if i == 0 {
		return "visible;hidden;hidden", fmt.Sprintf("0;%.8f;1", 1/float64(count))
	}
	if i == count-1 {
		return "hidden;visible;hidden", fmt.Sprintf("0;%.8f;1", float64(i)/float64(count))
	}
	return "hidden;visible;hidden;hidden", fmt.Sprintf("0;%.8f;%.8f;1",
		float64(i)/float64(count), float64(i+1)/float64(count))
}

func writeMarketingScene(b *bytes.Buffer, c settings, options marketingOptions, prefix string) error {
	overlap := options.frames / 4
	samples := marketingSamples(c, options.frames+overlap, options.fps, options.seed)
	frames := seamlessFrames(samples, options.frames, overlap)
	if c.paused {
		frames = frames[:1]
	}
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		return err
	}
	defer screen.Fini()
	screen.SetSize(marketingWidth, marketingHeight)
	f := newFire(marketingWidth, marketingHeight, rand.New(rand.NewSource(options.seed)))
	duration := float64(options.frames) / float64(options.fps)
	b.WriteString("<g font-size=\"20\">\n")
	for i, cells := range frames {
		visibility, class := "hidden", "frame"
		if i == 0 {
			visibility, class = "visible", "frame poster"
		}
		fmt.Fprintf(b, "<g id=\"%sframe-%d\" class=\"%s\" visibility=\"%s\">\n", prefix, i, class, visibility)
		if len(frames) > 1 {
			values, times := frameVisibility(i, len(frames))
			fmt.Fprintf(b, `<animate attributeName="visibility" values="%s" keyTimes="%s" dur="%.6fs" calcMode="discrete" repeatCount="indefinite"/>`+"\n",
				values, times, duration)
		}
		f.cells = cells
		f.draw(screen, c)
		if c.ticker {
			// Equal-width, repeated demo cards also wrap exactly at the loop seam.
			message := []rune("demo: add cozy flames   ")
			meta := []rune("by octocat just now     ")
			offset := i * len(message) / len(frames)
			for row, text := range [][]rune{message, meta} {
				var line strings.Builder
				for x := 0; x < marketingWidth; x++ {
					line.WriteRune(text[(offset+x)%len(text)])
				}
				drawLine(screen, marketingHeight-2+row, line.String())
			}
		}
		drawHUD(screen, c)
		svgFrame(b, screen)
		b.WriteString("</g>\n")
	}
	b.WriteString("</g>\n")
	return nil
}

func writeMarketingHeader(b *bytes.Buffer, title, description string) {
	fmt.Fprintf(b, `<svg xmlns="http://www.w3.org/2000/svg" width="3840" height="2160" viewBox="0 0 960 540" role="img" aria-labelledby="title description">
<title id="title">GitHub Yule Log / %s</title>
<desc id="description">%s. Real terminal simulation in a seamless forward-motion loop. Ticker previews use fictional demo commits. A still poster is shown when reduced motion is requested.</desc>
<style>
text { font-family: ui-monospace, "SFMono-Regular", Consolas, "Liberation Mono", monospace; }
@media (prefers-reduced-motion: reduce) {
  .frame { visibility: hidden !important; }
  .poster { visibility: visible !important; }
  .hero-theme { opacity: 0 !important; }
  .hero-poster { opacity: 1 !important; }
}
</style>
<rect width="960" height="540" fill="#000000"/>
`, escapeSVG(title), escapeSVG(description))
}

func renderMarketingSVG(example marketingExample, c settings, options marketingOptions) ([]byte, error) {
	var b bytes.Buffer
	writeMarketingHeader(&b, example.Title, marketingCommand(example))
	if err := writeMarketingScene(&b, c, options, ""); err != nil {
		return nil, err
	}
	b.WriteString("</svg>\n")
	return b.Bytes(), nil
}

// Each theme holds, then crossfades over the final quarter of its slot.
// The first theme also fades in at the end, so the complete reel wraps smoothly.
func heroOpacity(index, count int) (times, values []float64) {
	if index == 0 {
		return []float64{0, 0.75 / float64(count), 1 / float64(count), 1 - 0.25/float64(count), 1},
			[]float64{1, 1, 0, 0, 1}
	}
	times = []float64{
		0, (float64(index) - 0.25) / float64(count), float64(index) / float64(count),
		(float64(index) + 0.75) / float64(count), float64(index+1) / float64(count),
	}
	values = []float64{0, 0, 1, 1, 0}
	if index < count-1 {
		times, values = append(times, 1), append(values, 0)
	}
	return times, values
}

func svgNumbers(numbers []float64) string {
	var values []string
	for _, n := range numbers {
		values = append(values, strconv.FormatFloat(n, 'f', 8, 64))
	}
	return strings.Join(values, ";")
}

func writeMarketingHeroTicker(b *bytes.Buffer, duration float64) error {
	message, meta, ok := parseGitLogToTicker(marketingHeroLog)
	if !ok {
		return fmt.Errorf("hero has no demo commits")
	}
	columns := len([]rune(message))
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		return err
	}
	defer screen.Fini()
	screen.SetSize(columns, marketingHeight)
	drawLine(screen, marketingHeight-2, message)
	drawLine(screen, marketingHeight-1, meta)

	// One track stays readable through theme crossfades and wraps onto an identical copy.
	fmt.Fprintf(b, `<style>
@media (prefers-reduced-motion: no-preference) {
  .hero-ticker-track { animation: hero-ticker-scroll %.6fs steps(%d) infinite; }
}
@keyframes hero-ticker-scroll { to { transform: translateX(-%dpx); } }
</style>
<svg y="495" width="960" height="45" viewBox="0 495 960 45" overflow="hidden" aria-hidden="true">
<rect y="495" width="960" height="45" fill="#000000"/>
<g class="hero-ticker-track" font-size="20">
<g id="hero-ticker">
`, duration, columns, columns*marketingCellWidth)
	svgFrame(b, screen)
	b.WriteString("</g>\n")
	for x := columns; x < columns+marketingWidth; x += columns {
		fmt.Fprintf(b, `<use href="#hero-ticker" x="%d"/>`+"\n", x*marketingCellWidth)
	}
	b.WriteString("</g>\n</svg>\n")
	return nil
}

func renderMarketingHero(options marketingOptions) ([]byte, error) {
	var b bytes.Buffer
	writeMarketingHeader(&b, "Theme showcase", "Cycling through "+strings.Join(marketingHeroThemes, ", ")+" with eased crossfades and a scrolling North Pole commit log")
	duration := float64(options.frames*len(marketingHeroThemes)) / float64(options.fps)
	for i, name := range marketingHeroThemes {
		c, err := marketingSettings(marketingExample{Args: []string{"--theme", name}})
		if err != nil {
			return nil, err
		}
		class, opacity := "hero-theme", 0
		if i == 0 {
			class, opacity = "hero-theme hero-poster", 1
		}
		times, values := heroOpacity(i, len(marketingHeroThemes))
		splines := strings.TrimSuffix(strings.Repeat("0.42 0 0.58 1;", len(times)-1), ";")
		fmt.Fprintf(&b, `<g id="theme-%s" class="%s" opacity="%d">
<animate attributeName="opacity" values="%s" keyTimes="%s" keySplines="%s" dur="%.6fs" calcMode="spline" repeatCount="indefinite"/>
`, name, class, opacity, svgNumbers(values), svgNumbers(times), splines, duration)
		if err := writeMarketingScene(&b, c, options, name+"-"); err != nil {
			return nil, err
		}
		b.WriteString("</g>\n")
	}
	if err := writeMarketingHeroTicker(&b, duration); err != nil {
		return nil, err
	}
	b.WriteString("</svg>\n")
	return b.Bytes(), nil
}

type marketingAsset struct {
	marketingExample
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
}

type marketingManifest struct {
	Version int                `json:"version"`
	Width   int                `json:"width"`
	Height  int                `json:"height"`
	Frames  int                `json:"frames"`
	FPS     int                `json:"fps"`
	Seed    int64              `json:"seed"`
	Assets  []marketingAsset   `json:"assets"`
	Hero    marketingHeroAsset `json:"hero"`
}

type marketingHeroAsset struct {
	File   string   `json:"file"`
	SHA256 string   `json:"sha256"`
	Themes []string `json:"themes"`
	Frames int      `json:"frames"`
}

func replaceGallery(readme, gallery string) (string, error) {
	return replaceMarketingSection(readme, gallery, galleryStart, galleryEnd)
}

func replaceMarketingSection(readme, content, startMarker, endMarker string) (string, error) {
	start, end := strings.Index(readme, startMarker), strings.Index(readme, endMarker)
	if strings.Count(readme, startMarker) != 1 || strings.Count(readme, endMarker) != 1 || end < start {
		return "", fmt.Errorf("README must contain exactly one ordered pair of %s and %s", startMarker, endMarker)
	}
	return readme[:start+len(startMarker)] + "\n\n" + content + "\n" + readme[end:], nil
}

func marketingGallery(examples []marketingExample, dir string) string {
	var b strings.Builder
	category := ""
	column := 0
	for _, example := range examples {
		if example.Category != category {
			if column%2 != 0 {
				b.WriteString(" |\n")
			}
			fmt.Fprintf(&b, "\n### %s\n\n| Preview | Preview |\n| --- | --- |\n", example.Category)
			category, column = example.Category, 0
		}
		path := (&url.URL{Path: filepath.ToSlash(filepath.Join(dir, example.ID+".svg"))}).EscapedPath()
		if column%2 == 0 {
			b.WriteString("|")
		}
		fmt.Fprintf(&b, " **%s**<br><img src=\"%s\" alt=\"%s: %s\" width=\"440\" loading=\"lazy\"><br><code>%s</code>",
			example.Title, path, example.Category, example.Title, marketingCommand(example))
		if example.Keys != "" {
			if example.ID == "control-ticker" {
				b.WriteString("<br>Fictional demo commits; <kbd>i</kbd> toggles the ticker")
			} else if example.ID == "control-status" {
				b.WriteString("<br>Default status bar; <kbd>u</kbd> toggles it")
			} else {
				fmt.Fprintf(&b, "<br>Press <kbd>%s</kbd>", example.Keys)
			}
		}
		b.WriteString(" |")
		column++
		if column%2 == 0 {
			b.WriteByte('\n')
		}
	}
	if column%2 != 0 {
		b.WriteString(" |\n")
	}
	return b.String()
}

func generateMarketing(options marketingOptions, output io.Writer) error {
	examples := marketingExamples()
	var updatedReadme string
	if options.readme != "" {
		readme, err := os.ReadFile(options.readme)
		if err != nil {
			return err
		}
		readmePath, err := filepath.Abs(options.readme)
		if err != nil {
			return err
		}
		outPath, err := filepath.Abs(options.out)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(filepath.Dir(readmePath), outPath)
		if err != nil {
			return err
		}
		updatedReadme, err = replaceGallery(string(readme), marketingGallery(examples, relative))
		if err != nil {
			return err
		}
		if strings.Contains(updatedReadme, heroStart) || strings.Contains(updatedReadme, heroEnd) {
			path := (&url.URL{Path: filepath.ToSlash(filepath.Join(relative, "hero.svg"))}).EscapedPath()
			hero := fmt.Sprintf("![Terminal flames cycling through %s above a scrolling North Pole commit log](%s)\n",
				strings.Join(marketingHeroThemes, ", "), path)
			updatedReadme, err = replaceMarketingSection(updatedReadme, hero, heroStart, heroEnd)
			if err != nil {
				return err
			}
		}
	}
	if err := os.MkdirAll(options.out, 0755); err != nil {
		return err
	}
	manifest := marketingManifest{Version: 1, Width: 3840, Height: 2160, Frames: options.frames, FPS: options.fps, Seed: options.seed}
	for _, example := range examples {
		c, err := marketingSettings(example)
		if err != nil {
			return err
		}
		data, err := renderMarketingSVG(example, c, options)
		if err != nil {
			return err
		}
		filename := example.ID + ".svg"
		if err := os.WriteFile(filepath.Join(options.out, filename), data, 0644); err != nil {
			return err
		}
		manifest.Assets = append(manifest.Assets, marketingAsset{
			marketingExample: example, File: filename, SHA256: fmt.Sprintf("%x", sha256.Sum256(data)),
		})
		fmt.Fprintf(output, "%s (%d KiB)\n", filename, (len(data)+1023)/1024)
	}
	hero, err := renderMarketingHero(options)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(options.out, "hero.svg"), hero, 0644); err != nil {
		return err
	}
	manifest.Hero = marketingHeroAsset{
		File: "hero.svg", SHA256: fmt.Sprintf("%x", sha256.Sum256(hero)),
		Themes: marketingHeroThemes, Frames: options.frames * len(marketingHeroThemes),
	}
	fmt.Fprintf(output, "hero.svg (%d KiB, %.2fs showcase)\n", (len(hero)+1023)/1024,
		float64(manifest.Hero.Frames)/float64(options.fps))
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(options.out, "manifest.json"), append(data, '\n'), 0644); err != nil {
		return err
	}
	if options.readme != "" {
		if err := os.WriteFile(options.readme, []byte(updatedReadme), 0644); err != nil {
			return err
		}
	}
	fmt.Fprintf(output, "Generated %d previews plus hero.svg, %.2fs theme loops at %d export fps; manifest: %s\n",
		len(examples), float64(options.frames)/float64(options.fps), options.fps, filepath.Join(options.out, "manifest.json"))
	return nil
}
