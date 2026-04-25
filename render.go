package main

import (
	"fmt"
	"math"

	"github.com/gdamore/tcell/v2"
)

func draw(screen tcell.Screen, scroll, phase float64, groove bool, sequence sequenceWindow) {
	width, height := screen.Size()
	screen.Clear()

	if width < 14 || height < 9 {
		drawText(screen, 1, 1, "terminal is too small", tcell.StyleDefault.Foreground(tcell.ColorWhite))
		screen.Show()
		return
	}

	model := newModel(width)
	strandOffset := math.Pi
	if groove {
		strandOffset = minorGrooveAngle
	}
	centerX := float64(width-1) / 2
	top := 1
	bottom := height - 3
	axisRows := bottom - top + 1
	firstBase := int(math.Floor(float64(-axisRows) / 2))
	lastBase := int(math.Ceil(float64(axisRows)/rowsPerBasePair)) + 2

	back := newBrailleCanvas(width, height)
	front := newBrailleCanvas(width, height)
	for i := firstBase; i <= lastBase; i++ {
		for sample := 0; sample < 8; sample++ {
			baseIndex := float64(i) + float64(sample)/8
			y := float64(top) + baseIndex*rowsPerBasePair
			if y < float64(top)-1 || y > float64(bottom)+1 {
				continue
			}

			sequencePosition := scroll + baseIndex
			theta := sequencePosition/basePairsPerTurn*2*math.Pi + phase
			xA, zA := strandPoint(centerX, model.radiusCols, theta)
			xB, zB := strandPoint(centerX, model.radiusCols, theta+strandOffset)

			if zA < 0 {
				back.set(xA, y)
			} else {
				front.set(xA, y)
			}
			if zB < 0 {
				back.set(xB, y)
			} else {
				front.set(xB, y)
			}
		}
	}

	railStyle := tcell.StyleDefault.Foreground(tcell.ColorWhite)
	back.draw(screen, railStyle)

	for row := top; row <= bottom; row++ {
		sequencePosition := scroll + float64(row-top)
		sequenceIndex := int(math.Floor(sequencePosition))
		theta := sequencePosition/basePairsPerTurn*2*math.Pi + phase
		xA, _ := strandPoint(centerX, model.radiusCols, theta)
		xB, _ := strandPoint(centerX, model.radiusCols, theta+strandOffset)
		drawBasePair(screen, row, int(math.Round(xA)), int(math.Round(xB)), pairForBase(sequence.baseAt(sequenceIndex)))
	}

	front.draw(screen, railStyle.Bold(true))

	info := fmt.Sprintf(
		"%s @%d  B-DNA %.1f bp/turn %.2f nm/bp diameter %.1f nm  q: quit",
		trimRecordName(sequence.record),
		sequence.offset+int64(math.Floor(scroll)),
		basePairsPerTurn,
		risePerBaseNM,
		helixDiameterNM,
	)
	if groove {
		info = fmt.Sprintf(
			"%s @%d  B-DNA grooves minor %.0fdeg major %.0fdeg  q: quit",
			trimRecordName(sequence.record),
			sequence.offset+int64(math.Floor(scroll)),
			minorGrooveAngle*180/math.Pi,
			majorGrooveAngle*180/math.Pi,
		)
	}
	drawText(screen, 1, height-1, trimToWidth(info, width-2), tcell.StyleDefault.Foreground(tcell.ColorGray))
	screen.Show()
}

func drawBasePair(screen tcell.Screen, y, xA, xB int, pair basePair) {
	if xA > xB {
		xA, xB = xB, xA
		pair.left, pair.right = pair.right, pair.left
	}
	if xB-xA < 2 {
		return
	}

	mid := (xA + xB) / 2
	for x := xA + 1; x < xB; x++ {
		ch := '━'
		color := colorForBase(pair.left)
		if x > mid {
			color = colorForBase(pair.right)
		}
		if x == mid {
			ch = '·'
		}
		screen.SetContent(x, y, ch, nil, tcell.StyleDefault.Foreground(color))
	}
}

func colorForBase(base byte) tcell.Color {
	switch base {
	case 'A':
		return tcell.ColorLightSkyBlue
	case 'T':
		return tcell.ColorLightPink
	case 'G':
		return tcell.ColorLightGreen
	case 'C':
		return tcell.ColorLightGoldenrodYellow
	default:
		return tcell.ColorGray
	}
}

func drawText(screen tcell.Screen, x, y int, text string, style tcell.Style) {
	for _, r := range text {
		screen.SetContent(x, y, r, nil, style)
		x++
	}
}

func trimToWidth(text string, width int) string {
	runes := []rune(text)
	if len(runes) <= width {
		return text
	}
	return string(runes[:width])
}
