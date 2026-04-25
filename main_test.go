package main

import (
	"math"
	"strings"
	"testing"
)

func TestModelMatchesBDNARatio(t *testing.T) {
	model := newModel(80)
	target := (basePairsPerTurn * risePerBaseNM) / helixDiameterNM

	if math.Abs(model.targetPitchOverDiameter-target) > 0.0001 {
		t.Fatalf("target ratio = %.4f, want %.4f", model.targetPitchOverDiameter, target)
	}
	if model.ratioErrorPercent > 0.1 {
		t.Fatalf("visual pitch/diameter ratio error = %.3f%%, want <= 0.1%%", model.ratioErrorPercent)
	}
}

func TestStrandsAreOppositePhase(t *testing.T) {
	centerX := 40.0
	radius := 6.0
	for _, theta := range []float64{0, math.Pi / 4, math.Pi / 2, math.Pi, 1.7 * math.Pi} {
		xA, zA := strandPoint(centerX, radius, theta)
		xB, zB := strandPoint(centerX, radius, theta+math.Pi)

		if math.Abs((xA+xB)/2-centerX) > 0.0001 {
			t.Fatalf("strand midpoint = %.4f, want center %.4f", (xA+xB)/2, centerX)
		}
		if math.Abs(zA+zB) > 0.0001 {
			t.Fatalf("strand depth values are not opposite: %.4f %.4f", zA, zB)
		}
	}
}

func TestGrooveAnglesAreAsymmetric(t *testing.T) {
	minorDeg := minorGrooveAngle * 180 / math.Pi
	majorDeg := majorGrooveAngle * 180 / math.Pi

	if math.Abs(minorDeg-120) > 0.0001 {
		t.Fatalf("minor groove angle = %.4f, want 120", minorDeg)
	}
	if math.Abs(majorDeg-240) > 0.0001 {
		t.Fatalf("major groove angle = %.4f, want 240", majorDeg)
	}
}

func TestReadSequenceWindowFromFASTA(t *testing.T) {
	fasta := strings.NewReader(">chr1 first\nacgtNNxx\n>chr2 second\nTTGGCCAA\n")
	window, err := readSequenceWindowFrom(fasta, "chr2", 2, 4)
	if err != nil {
		t.Fatal(err)
	}

	if window.record != "chr2 second" {
		t.Fatalf("record = %q, want chr2 second", window.record)
	}
	if got := string(window.bases); got != "GGCC" {
		t.Fatalf("bases = %q, want GGCC", got)
	}
}

func TestReadSequenceWindowUsesFirstRecordByDefault(t *testing.T) {
	fasta := strings.NewReader(">chr1 first\nacgtNNxx\n>chr2 second\nTTGGCCAA\n")
	window, err := readSequenceWindowFrom(fasta, "", 0, 8)
	if err != nil {
		t.Fatal(err)
	}

	if got := string(window.bases); got != "ACGTNN" {
		t.Fatalf("bases = %q, want ACGTNN", got)
	}
}

func TestSequenceWindowScrollsByBasePair(t *testing.T) {
	window := sequenceWindow{bases: []byte("ACGT")}

	if got := string([]byte{
		window.baseAt(0),
		window.baseAt(1),
		window.baseAt(2),
	}); got != "ACG" {
		t.Fatalf("initial visible bases = %q, want ACG", got)
	}
	if got := string([]byte{
		window.baseAt(1),
		window.baseAt(2),
		window.baseAt(3),
	}); got != "CGT" {
		t.Fatalf("visible bases after one scroll = %q, want CGT", got)
	}
}

func TestAnimationSpeedIsGentle(t *testing.T) {
	basePairsPerSecond := scrollBasePairsPerFrame / frameInterval.Seconds()
	secondsPerTurn := basePairsPerTurn / basePairsPerSecond

	if math.Abs(basePairsPerSecond-1.6667) > 0.01 {
		t.Fatalf("scroll speed = %.4f bp/s, want about 1.6667", basePairsPerSecond)
	}
	if math.Abs(secondsPerTurn-6.3) > 0.1 {
		t.Fatalf("scroll seconds per turn = %.4f, want about 6.3", secondsPerTurn)
	}
}

func TestPairForBaseUsesComplement(t *testing.T) {
	tests := map[byte]basePair{
		'A': {left: 'A', right: 'T'},
		'T': {left: 'T', right: 'A'},
		'G': {left: 'G', right: 'C'},
		'C': {left: 'C', right: 'G'},
		'N': {left: 'N', right: 'N'},
	}

	for base, want := range tests {
		if got := pairForBase(base); got != want {
			t.Fatalf("pairForBase(%q) = %#v, want %#v", base, got, want)
		}
	}
}

func TestBrailleMaskUsesUnicodeDotOrder(t *testing.T) {
	tests := []struct {
		x, y int
		want uint8
	}{
		{x: 0, y: 0, want: 1 << 0},
		{x: 0, y: 1, want: 1 << 1},
		{x: 0, y: 2, want: 1 << 2},
		{x: 0, y: 3, want: 1 << 6},
		{x: 1, y: 0, want: 1 << 3},
		{x: 1, y: 1, want: 1 << 4},
		{x: 1, y: 2, want: 1 << 5},
		{x: 1, y: 3, want: 1 << 7},
		{x: 2, y: 0, want: 0},
		{x: 0, y: 4, want: 0},
	}

	for _, tt := range tests {
		if got := brailleMask(tt.x, tt.y); got != tt.want {
			t.Fatalf("brailleMask(%d, %d) = %08b, want %08b", tt.x, tt.y, got, tt.want)
		}
	}
}

func TestBrailleCanvasSetFloorsToSubcell(t *testing.T) {
	canvas := newBrailleCanvas(2, 2)

	canvas.set(0.49, 0.24)
	if got, want := canvas.cells[0], uint8(1<<0); got != want {
		t.Fatalf("cell 0 = %08b, want %08b", got, want)
	}

	canvas.set(0.50, 0.25)
	if got, want := canvas.cells[0], uint8(1<<0|1<<4); got != want {
		t.Fatalf("cell 0 after second point = %08b, want %08b", got, want)
	}

	canvas.set(0.99, 0.99)
	if got, want := canvas.cells[0], uint8(1<<0|1<<4|1<<7); got != want {
		t.Fatalf("cell 0 after lower-right point = %08b, want %08b", got, want)
	}

	canvas.set(1.00, 0)
	if got, want := canvas.cells[1], uint8(1<<0); got != want {
		t.Fatalf("cell 1 = %08b, want %08b", got, want)
	}
}

func TestBrailleCanvasSetIgnoresOutOfBoundsPoints(t *testing.T) {
	canvas := newBrailleCanvas(1, 1)

	canvas.set(-0.01, 0)
	canvas.set(0, -0.01)
	canvas.set(1, 0)
	canvas.set(0, 1)

	if got := canvas.cells[0]; got != 0 {
		t.Fatalf("cell = %08b, want empty", got)
	}
}
