package quest14

import (
	"fmt"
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

	seen := make(utils.Set[Coordinate])

	edges := make(utils.Set[Coordinate])

	for y, line := range grid.layout {

		for x, r := range line {

			current := r

			for _, dir := range DIRECTIONS {

				next := Coordinate{dir.x + x, dir.y + y}

				if (next.x < 0 || next.x >= grid.cols || next.y < 0 || next.y >= grid.rows || grid.layout[next.y][next.x] != current) && !seen.Has(next) {

					edges.Add(next)

				}

			}

			seen.Add(Coordinate{x, y})

		}

	}

	fmt.Println(len(edges))

	return 0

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
