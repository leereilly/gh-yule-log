package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
)

// parseGitLogToTicker converts `git log` output into two long strings:
// one for commit messages and one for "by AUTHOR REL_TIME" meta lines.
func parseGitLogToTicker(logOutput string) (string, string, bool) {
	lines := strings.Split(strings.TrimSpace(logOutput), "\n")
	var msgSegs, metaSegs []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 4)
		if len(parts) != 4 {
			continue
		}
		_, author, relTime, subject := parts[0], parts[1], parts[2], parts[3]
		message := subject
		meta := "by " + author + " " + relTime
		// Fixed card width so message/meta line up as columns.
		// Use rune counts so multi-byte characters don't break alignment.
		msgRunes := []rune(message)
		metaRunes := []rune(meta)
		segmentWidth := len(msgRunes)
		if len(metaRunes) > segmentWidth {
			segmentWidth = len(metaRunes)
		}
		segmentWidth += 4
		msgSegs = append(msgSegs, padRight(message, segmentWidth))
		metaSegs = append(metaSegs, padRight(meta, segmentWidth))
	}
	if len(msgSegs) == 0 {
		return "", "", false
	}
	return strings.Join(msgSegs, ""), strings.Join(metaSegs, ""), true
}

func padRight(s string, n int) string {
	rs := []rune(s)
	if len(rs) >= n {
		return s
	}
	return s + strings.Repeat(" ", n-len(rs))
}

// buildGitTickerText runs git log and returns the scrolling texts.
func buildGitTickerText(maxCommits int) (string, string, bool) {
	args := []string{
		"log",
		"-n", strconv.Itoa(maxCommits),
		"--pretty=format:%h%x09%an%x09%ar%x09%s",
	}
	cmd := exec.Command("git", args...)
	if dir := os.Getenv("YULE_LOG_GIT_DIR"); dir != "" {
		cmd.Dir = dir
	}
	out, err := cmd.Output()
	if err != nil {
		return "", "", false
	}
	return parseGitLogToTicker(string(out))
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "marketing-kit" {
		if err := runMarketing(os.Args[2:], os.Stderr); err != nil && err != flag.ErrHelp {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		return
	}
	config, err := parseSettings(os.Args[1:], os.Stderr)
	if err != nil {
		if err == flag.ErrHelp {
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	s, err := tcell.NewScreen()
	if err != nil {
		log.Fatalf("creating screen: %v", err)
	}
	if err := s.Init(); err != nil {
		log.Fatalf("initializing screen: %v", err)
	}
	defer s.Fini()

	s.Clear()
	s.HideCursor()

	width, height := s.Size()
	if width <= 0 || height <= 0 {
		return
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	flames := newFire(width, height, rng)
	msgText, metaText, haveTicker := buildGitTickerText(20)
	msgRunes, metaRunes := []rune(msgText), []rune(metaText)
	tickerOffset := 0
	events := make(chan tcell.Event, 10)
	done := make(chan struct{})
	defer close(done)
	go func() {
		for {
			ev := s.PollEvent()
			if ev == nil {
				return
			}
			select {
			case events <- ev:
			case <-done:
				return
			}
		}
	}()

	clock := time.NewTicker(config.delay())
	defer clock.Stop()
	hudTimer := time.NewTimer(5 * time.Second)
	defer hudTimer.Stop()
	render := func() {
		flames.draw(s, config)
		if haveTicker && config.ticker && height >= 2 {
			for x := 0; x < width; x++ {
				style := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack)
				s.SetContent(x, height-2, msgRunes[(tickerOffset+x)%len(msgRunes)], nil, style)
				s.SetContent(x, height-1, metaRunes[(tickerOffset+x)%len(metaRunes)], nil, style)
			}
		}
		drawHUD(s, config)
		s.Show()
	}
	flames.step(config)
	render()

	for {
		select {
		case <-hudTimer.C:
			config.hideHUD = true
		case ev := <-events:
			switch ev := ev.(type) {
			case *tcell.EventKey:
				oldFPS := config.fps
				quit, reset := config.handleKey(ev)
				if quit {
					return
				}
				if reset {
					flames = newFire(width, height, rng)
				}
				if config.fps != oldFPS {
					clock.Reset(config.delay())
				}
			case *tcell.EventResize:
				width, height = s.Size()
				if width <= 0 || height <= 0 {
					return
				}
				flames = newFire(width, height, rng)
				s.Sync()
			}
		case <-clock.C:
			if !config.paused {
				flames.step(config)
				if haveTicker && config.ticker && flames.frame%4 == 0 {
					tickerOffset = (tickerOffset + 1) % len(msgRunes)
				}
			}
		}
		render()
	}
}
