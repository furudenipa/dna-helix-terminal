package main

import (
	"math"

	"github.com/gdamore/tcell/v2"
)

const (
	brailleColsPerCell = 2
	brailleRowsPerCell = 4
)

type brailleCanvas struct {
	width  int
	height int
	cells  []uint8
}

func newBrailleCanvas(width, height int) *brailleCanvas {
	return &brailleCanvas{
		width:  width,
		height: height,
		cells:  make([]uint8, width*height),
	}
}

func (c *brailleCanvas) set(x, y float64) {
	subX := int(math.Floor(x * brailleColsPerCell))
	subY := int(math.Floor(y * brailleRowsPerCell))
	if subX < 0 || subY < 0 {
		return
	}
	cellX := subX / brailleColsPerCell
	cellY := subY / brailleRowsPerCell
	if cellX < 0 || cellX >= c.width || cellY < 0 || cellY >= c.height {
		return
	}
	dotX := subX % brailleColsPerCell
	dotY := subY % brailleRowsPerCell
	c.cells[cellY*c.width+cellX] |= brailleMask(dotX, dotY)
}

func (c *brailleCanvas) draw(screen tcell.Screen, style tcell.Style) {
	for y := 0; y < c.height; y++ {
		for x := 0; x < c.width; x++ {
			mask := c.cells[y*c.width+x]
			if mask == 0 {
				continue
			}
			screen.SetContent(x, y, rune(0x2800+int(mask)), nil, style)
		}
	}
}

func brailleMask(x, y int) uint8 {
	switch {
	case x == 0 && y == 0:
		return 1 << 0
	case x == 0 && y == 1:
		return 1 << 1
	case x == 0 && y == 2:
		return 1 << 2
	case x == 0 && y == 3:
		return 1 << 6
	case x == 1 && y == 0:
		return 1 << 3
	case x == 1 && y == 1:
		return 1 << 4
	case x == 1 && y == 2:
		return 1 << 5
	case x == 1 && y == 3:
		return 1 << 7
	default:
		return 0
	}
}
