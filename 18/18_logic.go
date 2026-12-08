package quest18

import (
	"strconv"
	"strings"

	"github.com/Evokoo/EBC_2026_Go/utils"
)

// ========================
// I & II
// ========================

func I(mould Mould) int {
	total := 0

	for y := 0; y < mould.maxY; y++ {
		var a *Coordinate
		var b *Coordinate

		for x := 0; x < mould.maxX; x++ {
			point := Coordinate{x, y}

			if mould.blocks.Has(point) {
				if a == nil {
					a = &point
				} else {
					b = &point
					total += b.x - a.x - 1
					a = b
				}
			}
		}
	}

	return total + len(mould.blocks)
}

// ========================
// PARSER
// ========================

type Coordinate struct {
	x, y int
}

type Mould struct {
	blocks     utils.Set[Coordinate]
	maxX, maxY int
}

func parseInput(file string) Mould {
	data := utils.ReadFile(file)

	mould := Mould{
		blocks: make(utils.Set[Coordinate]),
		maxX:   0,
		maxY:   0,
	}

	for line := range strings.SplitSeq(data, "\n") {
		values := utils.QuickMatch(line, `\d+`)

		x, _ := strconv.Atoi(values[0])
		y, _ := strconv.Atoi(values[1])
		w := 1

		if len(values) == 3 {
			w, _ = strconv.Atoi(values[2])
		}

		for row := 0; row < y; row++ {
			for width := 0; width < w; width++ {
				mould.blocks.Add(Coordinate{x + width, row})
			}
		}

		mould.maxX = max(mould.maxX, x+1)
		mould.maxY = max(mould.maxY, y+1)
	}

	return mould
}
