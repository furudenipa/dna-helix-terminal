package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/gdamore/tcell/v2"
)

const (
	defaultFASTAPath   = "testdata/sample.fna"
	defaultFASTARecord = ""
	sequenceWindowSize = 10000

	frameInterval           = 90 * time.Millisecond
	scrollBasePairsPerFrame = 0.15
	rotationRadiansPerFrame = 0.035
)

type appConfig struct {
	animate bool
	frames  int
	groove  bool
	fasta   string
	record  string
	offset  int64
	window  int
}

func main() {
	config := parseFlags()

	sequence, err := readSequenceWindow(config.fasta, config.record, config.offset, config.window)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read FASTA: %v\n", err)
		os.Exit(1)
	}

	if err := run(config, sequence); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func parseFlags() appConfig {
	config := appConfig{}
	flag.BoolVar(&config.animate, "animate", true, "scroll along the DNA sequence")
	flag.IntVar(&config.frames, "frames", 0, "number of frames before exiting; 0 runs until q/esc/ctrl-c")
	flag.BoolVar(&config.groove, "groove", false, "show asymmetric major/minor groove geometry")
	flag.StringVar(&config.fasta, "fasta", defaultFASTAPath, "path to a FASTA or FASTA.gz file")
	flag.StringVar(&config.record, "record", defaultFASTARecord, "FASTA record header substring to use; empty uses the first record")
	flag.Int64Var(&config.offset, "offset", 0, "0-based base offset inside the selected FASTA record")
	flag.IntVar(&config.window, "window", sequenceWindowSize, "number of bases to read from the selected FASTA record")
	flag.Parse()
	return config
}

func run(config appConfig, sequence sequenceWindow) error {
	screen, err := tcell.NewScreen()
	if err != nil {
		return fmt.Errorf("create screen: %w", err)
	}
	if err := screen.Init(); err != nil {
		return fmt.Errorf("init screen: %w", err)
	}
	defer screen.Fini()

	screen.HideCursor()
	ticker := time.NewTicker(frameInterval)
	defer ticker.Stop()

	events := make(chan tcell.Event, 8)
	go func() {
		for {
			events <- screen.PollEvent()
		}
	}()

	frame := 0
	for {
		scroll := 0.0
		phase := 0.0
		if config.animate {
			scroll = float64(frame) * scrollBasePairsPerFrame
			phase = float64(frame) * rotationRadiansPerFrame
		}
		draw(screen, scroll, phase, config.groove, sequence)
		frame++

		if config.frames > 0 && frame >= config.frames {
			return nil
		}

		select {
		case event := <-events:
			switch ev := event.(type) {
			case *tcell.EventKey:
				if ev.Key() == tcell.KeyEscape || ev.Key() == tcell.KeyCtrlC || ev.Rune() == 'q' {
					return nil
				}
			case *tcell.EventResize:
				screen.Sync()
			}
		case <-ticker.C:
		}
	}
}
