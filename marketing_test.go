package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestSeamlessFramesContinueForward(t *testing.T) {
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			c, err := parseSettings([]string{"--mode", mode}, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			const n, overlap = 24, 6
			samples := marketingSamples(c, n+overlap, 24, 42)
			original := append([]int(nil), samples[0]...)
			loop := seamlessFrames(samples, n, overlap)
			if !reflect.DeepEqual(loop[n-1], samples[n-1]) || !reflect.DeepEqual(loop[0], samples[n]) {
				t.Fatal("loop boundary must be consecutive forward samples, not a cut or reversal")
			}
			if !reflect.DeepEqual(loop[overlap], samples[overlap]) {
				t.Fatal("overlap must end in the unmodified original sequence")
			}
			if !reflect.DeepEqual(samples[0], original) {
				t.Fatal("loop builder changed source samples")
			}
			for i := 1; i < overlap; i++ {
				for j, v := range loop[i] {
					low, high := samples[i][j], samples[n+i][j]
					if low > high {
						low, high = high, low
					}
					if v < low || v > high {
						t.Fatal("blend overshot the source heat range")
					}
				}
			}
		})
	}
}

func TestMarketingSamplingPreservesSimulationSpeed(t *testing.T) {
	c, _ := parseSettings([]string{"--theme", "neon"}, io.Discard)
	slow := marketingSamples(c, 4, 12, 42)
	fast := marketingSamples(c, 7, 24, 42)
	for i := range slow {
		if !reflect.DeepEqual(slow[i], fast[2*i]) {
			t.Fatal("export fps changed the underlying simulation speed")
		}
	}
}

func TestMarketingCatalogCoversOptions(t *testing.T) {
	seen := map[string]bool{}
	for _, example := range marketingExamples() {
		if seen[example.ID] {
			t.Fatalf("duplicate output name %s", example.ID)
		}
		seen[example.ID] = true
		if _, err := marketingSettings(example); err != nil {
			t.Fatalf("%s: %v", example.ID, err)
		}
	}
	for prefix, names := range map[string][]string{
		"theme-": themeNames(), "mode-": modes, "palette-": paletteNames(), "glyphs-": glyphNames,
	} {
		for _, name := range names {
			if !seen[prefix+name] {
				t.Errorf("missing preview for %s%s", prefix, name)
			}
		}
	}
}

func TestMarketingSVGAnimationAndPoster(t *testing.T) {
	for _, id := range []string{"theme-aurora", "control-paused", "control-ticker", "control-help"} {
		t.Run(id, func(t *testing.T) {
			var example marketingExample
			for _, candidate := range marketingExamples() {
				if candidate.ID == id {
					example = candidate
				}
			}
			c, err := marketingSettings(example)
			if err != nil {
				t.Fatal(err)
			}
			options := marketingOptions{frames: 24, fps: 12, seed: 42}
			data, err := renderMarketingSVG(example, c, options)
			if err != nil {
				t.Fatal(err)
			}
			again, err := renderMarketingSVG(example, c, options)
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("SVG generation is not deterministic")
			}
			if !bytes.Contains(data, []byte("prefers-reduced-motion")) {
				t.Fatal("missing reduced-motion fallback")
			}
			decoder := xml.NewDecoder(bytes.NewReader(data))
			animations, posters := 0, 0
			depth, frameDepth, backgrounds, terminalText := 0, 0, 0, 0
			var timelines [][]float64
			var visibility [][]string
			for {
				token, err := decoder.Token()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatalf("invalid SVG XML: %v", err)
				}
				if _, ok := token.(xml.EndElement); ok {
					if depth == frameDepth {
						frameDepth = 0
					}
					depth--
					continue
				}
				element, ok := token.(xml.StartElement)
				if !ok {
					continue
				}
				depth++
				attrs := map[string]string{}
				for _, attr := range element.Attr {
					attrs[attr.Name.Local] = attr.Value
				}
				switch element.Name.Local {
				case "g":
					if strings.HasPrefix(attrs["id"], "frame-") {
						frameDepth = depth
					}
				case "linearGradient", "radialGradient", "circle", "path":
					t.Fatal("terminal previews must not contain decorative artwork")
				case "rect":
					backgrounds++
					if attrs["fill"] != "#000000" || attrs["width"] != "960" || attrs["height"] != "540" ||
						attrs["rx"] != "" || attrs["stroke"] != "" {
						t.Fatal("expected only a full-canvas black terminal background")
					}
				case "text":
					if frameDepth == 0 {
						t.Fatal("visible captions must not appear outside terminal frames")
					}
					terminalText++
					y, err := strconv.ParseFloat(attrs["y"], 64)
					if err != nil || y <= 0 || y > 536 {
						t.Fatal("terminal row is outside the canvas")
					}
					for _, position := range strings.Fields(attrs["x"]) {
						x, err := strconv.Atoi(position)
						if err != nil || x < 0 || x > 948 || x%12 != 0 {
							t.Fatal("terminal column is outside the grid")
						}
					}
				}
				if element.Name.Local == "g" && attrs["class"] == "frame poster" && attrs["visibility"] == "visible" {
					posters++
				}
				if element.Name.Local != "animate" {
					continue
				}
				animations++
				if attrs["attributeName"] != "visibility" || attrs["repeatCount"] != "indefinite" ||
					attrs["calcMode"] != "discrete" || attrs["dur"] != "2.000000s" {
					t.Fatalf("unexpected animation attributes: %v", attrs)
				}
				var times []float64
				for _, text := range strings.Split(attrs["keyTimes"], ";") {
					n, err := strconv.ParseFloat(text, 64)
					if err != nil {
						t.Fatal(err)
					}
					if len(times) > 0 && n <= times[len(times)-1] {
						t.Fatal("keyTimes must be strictly increasing")
					}
					times = append(times, n)
				}
				values := strings.Split(attrs["values"], ";")
				if len(values) != len(times) || times[0] != 0 || times[len(times)-1] != 1 {
					t.Fatal("invalid visibility timeline")
				}
				timelines = append(timelines, times)
				visibility = append(visibility, values)
			}
			if posters != 1 || (c.paused && animations != 0) || (!c.paused && animations != options.frames) {
				t.Fatalf("unexpected poster/animation count: %d/%d", posters, animations)
			}
			if backgrounds != 1 || terminalText == 0 {
				t.Fatal("expected terminal output on a single black background")
			}
			// Every frame interval, including either side of the wrap, has one
			// visible frame: no stack of bright frames and no blank flash.
			for i := 0; i < options.frames && !c.paused; i++ {
				at := (float64(i) + 0.5) / float64(options.frames)
				visible := 0
				for j, times := range timelines {
					value := visibility[j][0]
					for k, time := range times {
						if time <= at {
							value = visibility[j][k]
						}
					}
					if value == "visible" {
						visible++
					}
				}
				if visible != 1 {
					t.Fatalf("%d frames visible at time %f", visible, at)
				}
			}
		})
	}
}

func TestMarketingGalleryReplacement(t *testing.T) {
	before := "keep this\n" + galleryStart + "\nold\n" + galleryEnd + "\nand this\n"
	replaced, err := replaceGallery(before, "new gallery\n")
	if err != nil || replaced != "keep this\n"+galleryStart+"\n\nnew gallery\n\n"+galleryEnd+"\nand this\n" {
		t.Fatalf("unexpected README update: %v, %q", err, replaced)
	}
	again, _ := replaceGallery(replaced, "new gallery\n")
	if again != replaced {
		t.Fatal("README update is not idempotent")
	}
	for _, text := range []string{"", galleryEnd + galleryStart, galleryStart + galleryStart + galleryEnd} {
		if _, err := replaceGallery(text, "new"); err == nil {
			t.Fatal("malformed markers should not overwrite README content")
		}
	}
}

func TestHeroCrossfadesWrapContinuously(t *testing.T) {
	count := len(marketingHeroThemes)
	for i := 0; i < count; i++ {
		times, values := heroOpacity(i, count)
		if times[0] != 0 || times[len(times)-1] != 1 || values[0] != values[len(values)-1] {
			t.Fatal("hero opacity jumps at the loop boundary")
		}
		for j := 1; j < len(times); j++ {
			if times[j] <= times[j-1] {
				t.Fatal("hero keyTimes must be strictly increasing")
			}
		}
	}
	opacity := func(theme int, at float64) float64 {
		times, values := heroOpacity(theme, count)
		for i := 1; i < len(times); i++ {
			if at <= times[i] {
				progress := (at - times[i-1]) / (times[i] - times[i-1])
				return values[i-1] + (values[i]-values[i-1])*progress
			}
		}
		return values[len(values)-1]
	}
	for i := 0; i < count; i++ {
		// At the center of every transition, including last-to-first,
		// exactly the adjacent pair is present with equal weight.
		at := (float64(i) + 0.875) / float64(count)
		for j := 0; j < count; j++ {
			want := 0.0
			if j == i || j == (i+1)%count {
				want = 0.5
			}
			if got := opacity(j, at); got != want {
				t.Fatalf("transition %d: theme %d opacity = %f, want %f", i, j, got, want)
			}
		}
	}
}

func TestMarketingHero(t *testing.T) {
	options := marketingOptions{frames: 24, fps: 12, seed: 42}
	data, err := renderMarketingHero(options)
	if err != nil {
		t.Fatal(err)
	}
	again, err := renderMarketingHero(options)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("hero output must be reproducible")
	}
	decoder := xml.NewDecoder(bytes.NewReader(data))
	ids := map[string]bool{}
	themeAnimations, frameAnimations := 0, 0
	var ticker struct {
		Rows []struct {
			X    string `xml:"x,attr"`
			Y    string `xml:"y,attr"`
			Fill string `xml:"fill,attr"`
			Text string `xml:",chardata"`
		} `xml:"text"`
	}
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("invalid hero SVG: %v", err)
		}
		element, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		attrs := map[string]string{}
		for _, attr := range element.Attr {
			attrs[attr.Name.Local] = attr.Value
		}
		if id := attrs["id"]; id != "" {
			if ids[id] {
				t.Fatalf("duplicate SVG id: %s", id)
			}
			ids[id] = true
		}
		if attrs["id"] == "hero-ticker" {
			if err := decoder.DecodeElement(&ticker, &element); err != nil {
				t.Fatal(err)
			}
		}
		if element.Name.Local != "animate" {
			continue
		}
		if attrs["repeatCount"] != "indefinite" {
			t.Fatal("hero animations must loop")
		}
		switch attrs["attributeName"] {
		case "opacity":
			themeAnimations++
			if attrs["dur"] != "8.000000s" || attrs["calcMode"] != "spline" ||
				len(strings.Split(attrs["keySplines"], ";")) != len(strings.Split(attrs["keyTimes"], ";"))-1 {
				t.Fatal("invalid hero crossfade timing")
			}
		case "visibility":
			frameAnimations++
			if attrs["dur"] != "2.000000s" {
				t.Fatal("hero changed a theme's playback speed")
			}
		}
	}
	for _, theme := range marketingHeroThemes {
		if !ids["theme-"+theme] || !ids[theme+"-frame-0"] {
			t.Fatalf("hero is missing %s", theme)
		}
	}
	if themeAnimations != len(marketingHeroThemes) || frameAnimations != options.frames*len(marketingHeroThemes) {
		t.Fatal("hero is missing animation tracks")
	}
	if len(ticker.Rows) != 2 || ticker.Rows[0].Y != "513.5" || ticker.Rows[1].Y != "536.0" {
		t.Fatal("hero must retain both commit ticker rows")
	}
	var lines [2]string
	for i, row := range ticker.Rows {
		positions := strings.Fields(row.X)
		if row.Fill != "#ffffff" || len(positions) != len(row.Text) {
			t.Fatal("ticker must use readable text on the terminal grid")
		}
		var line strings.Builder
		for j, position := range positions {
			x, err := strconv.Atoi(position)
			if err != nil || x%12 != 0 || x/12 < line.Len() {
				t.Fatalf("invalid ticker position %q", position)
			}
			line.WriteString(strings.Repeat(" ", x/12-line.Len()))
			line.WriteByte(row.Text[j])
		}
		lines[i] = line.String()
	}
	for _, commit := range []struct{ subject, author string }{
		{"fix: check the nice list twice", "Santa Claus"},
		{"feat: wrap gifts in parallel", "Workshop Elves"},
		{"fix: enable nose in low visibility", "Rudolph"},
	} {
		at := strings.Index(lines[0], commit.subject)
		if at < 0 || at >= len(lines[1]) || !strings.HasPrefix(lines[1][at:], "by "+commit.author+" ") {
			t.Errorf("hero must show %q above its author %s", commit.subject, commit.author)
		}
	}
	if !bytes.Contains(data, []byte(".hero-poster { opacity: 1 !important; }")) {
		t.Fatal("hero must have a single reduced-motion poster")
	}
}

func TestMarketingGeneration(t *testing.T) {
	dir := t.TempDir()
	readme := filepath.Join(dir, "README.md")
	if err := os.WriteFile(readme, []byte("intro\n"+heroStart+"\nold hero\n"+heroEnd+"\n"+galleryStart+"\n"+galleryEnd+"\noutro\n"), 0644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "media")
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	relativeOut, err := filepath.Rel(cwd, out)
	if err != nil {
		t.Fatal(err)
	}
	if err := runMarketing([]string{"--out", relativeOut, "--readme", readme, "--frames", "24", "--fps", "12"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(out, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest marketingManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	gallery, err := os.ReadFile(readme)
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest.Assets) != len(marketingExamples()) {
		t.Fatal("manifest is missing assets")
	}
	for _, asset := range manifest.Assets {
		data, err := os.ReadFile(filepath.Join(out, asset.File))
		if err != nil {
			t.Fatal(err)
		}
		if fmt.Sprintf("%x", sha256.Sum256(data)) != asset.SHA256 {
			t.Errorf("wrong checksum for %s", asset.ID)
		}
		if !bytes.Contains(gallery, []byte(`src="media/`+asset.File+`"`)) {
			t.Errorf("README is missing %s", asset.File)
		}
	}
	hero, err := os.ReadFile(filepath.Join(out, manifest.Hero.File))
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(hero)) != manifest.Hero.SHA256 ||
		manifest.Hero.Frames != manifest.Frames*len(marketingHeroThemes) ||
		!reflect.DeepEqual(manifest.Hero.Themes, marketingHeroThemes) {
		t.Fatal("hero manifest does not describe the generated reel")
	}
	if !bytes.Contains(gallery, []byte("(media/hero.svg)")) || bytes.Contains(gallery, []byte("old hero")) {
		t.Fatal("README opening animation was not updated")
	}
	if !bytes.HasPrefix(gallery, []byte("intro\n")) || !bytes.HasSuffix(gallery, []byte("\noutro\n")) {
		t.Fatal("generation overwrote non-gallery content")
	}
}

func TestMarketingFlagErrors(t *testing.T) {
	for _, args := range [][]string{
		{"--frames", "23"}, {"--frames", "241"}, {"--fps", "11"}, {"--fps", "61"},
		{"--out", ""}, {"unexpected"}, {"--unknown"},
	} {
		if err := runMarketing(args, io.Discard); err == nil {
			t.Errorf("expected error for %v", args)
		}
	}
	if err := runMarketing([]string{"--help"}, io.Discard); err != flag.ErrHelp {
		t.Fatalf("expected help, got %v", err)
	}
}
