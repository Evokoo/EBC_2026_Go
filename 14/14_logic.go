package quest14

import (
	"strings"

	"github.com/Evokoo/EBC_2026_Go/utils"
)

type Coordinate struct {
	x, y int
}

var DIRECTIONS = []Coordinate{
	{0, 1}, {1, 0}, {-1, 0}, {0, -1},
}

// ========================
// I
// ========================
func I(grid Grid) int {
	edges := (grid.cols + grid.rows) * 2

	queue := []Coordinate{{0, 0}}
	seen := make(utils.Set[Coordinate])

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if seen.Has(current) {
			continue
		} else {
			seen.Add(current)
		}

		for _, dir := range []Coordinate{{0, 1}, {1, 0}} {
			next := Coordinate{current.x + dir.x, current.y + dir.y}
			if next.x < 0 || next.x >= grid.cols || next.y < 0 || next.y >= grid.rows {
				continue
			}
			if grid.layout[current.y][current.x] != grid.layout[next.y][next.x] {
				edges++
			}
			queue = append(queue, next)
		}
	}

	return edges
}

// ========================
// PARSER
// ========================

type Grid struct {
	layout     [][]rune
	rows, cols int
}

func newGrid() Grid {
	return Grid{make([][]rune, 0), 0, 0}
}

func parseInput(file string) Grid {
	data := utils.ReadFile(file)
	grid := newGrid()

	for row := range strings.SplitSeq(data, "\n") {
		if grid.cols == 0 {
			grid.cols = len(row)
		}
		grid.layout = append(grid.layout, []rune(row))
		grid.rows++
	}

	return grid
}
