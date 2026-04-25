package main

import (
	"math"
	"strings"
)

const (
	basePairsPerTurn = 10.5
	risePerBaseNM    = 0.34
	helixDiameterNM  = 2.0

	cellWidthOverHeight = 0.50
	rowsPerBasePair     = 1.0

	minorGrooveAngle = 2 * math.Pi / 3
	majorGrooveAngle = 2*math.Pi - minorGrooveAngle
)

type basePair struct {
	left  byte
	right byte
}

type sequenceWindow struct {
	record string
	offset int64
	bases  []byte
}

func (s sequenceWindow) baseAt(index int) byte {
	if len(s.bases) == 0 {
		return 'N'
	}
	if index < 0 {
		index = 0
	}
	return s.bases[index%len(s.bases)]
}

func pairForBase(base byte) basePair {
	base = normalizeBase(base)
	if base == 0 {
		base = 'N'
	}
	return basePair{
		left:  base,
		right: complementBase(base),
	}
}

func complementBase(base byte) byte {
	switch base {
	case 'A':
		return 'T'
	case 'T':
		return 'A'
	case 'G':
		return 'C'
	case 'C':
		return 'G'
	default:
		return 'N'
	}
}

func normalizeBase(base byte) byte {
	switch base {
	case 'A', 'a':
		return 'A'
	case 'T', 't':
		return 'T'
	case 'G', 'g':
		return 'G'
	case 'C', 'c':
		return 'C'
	case 'N', 'n':
		return 'N'
	default:
		return 0
	}
}

func trimRecordName(record string) string {
	if record == "" {
		return "FASTA"
	}
	fields := strings.Fields(record)
	if len(fields) == 0 {
		return "FASTA"
	}
	return fields[0]
}

type helixModel struct {
	radiusCols              float64
	targetPitchOverDiameter float64
	visualPitchOverDiameter float64
	ratioErrorPercent       float64
}

func newModel(width int) helixModel {
	pitchRows := basePairsPerTurn * rowsPerBasePair
	targetPitchOverDiameter := (basePairsPerTurn * risePerBaseNM) / helixDiameterNM
	diameterCols := pitchRows / (targetPitchOverDiameter * cellWidthOverHeight)

	maxDiameter := float64(max(6, min(width-6, 18)))
	diameterCols = math.Max(6, math.Min(maxDiameter, diameterCols))

	visualPitchOverDiameter := pitchRows / (diameterCols * cellWidthOverHeight)
	ratioErrorPercent := math.Abs(visualPitchOverDiameter-targetPitchOverDiameter) / targetPitchOverDiameter * 100
	return helixModel{
		radiusCols:              diameterCols / 2,
		targetPitchOverDiameter: targetPitchOverDiameter,
		visualPitchOverDiameter: visualPitchOverDiameter,
		ratioErrorPercent:       ratioErrorPercent,
	}
}

func strandPoint(centerX, radiusCols, theta float64) (float64, float64) {
	return centerX + radiusCols*math.Cos(theta), math.Sin(theta)
}
