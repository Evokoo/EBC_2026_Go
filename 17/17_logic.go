package quest17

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

type State struct {
	pos   Coordinate
	steps int
}

func I(field Field) int {
	queue := []State{{Coordinate{0, 0}, 0}}
	seen := make(utils.Set[Coordinate])
	end := Coordinate{field.cols - 1, field.rows - 1}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if current.pos == end {
			return current.steps
		}

		if seen.Has(current.pos) {
			continue
		} else {
			seen.Add(current.pos)
		}

		for _, dir := range DIRECTIONS {
			next := Coordinate{current.pos.x + dir.x, current.pos.y + dir.y}

			if next.x < 0 || next.x >= field.cols || next.y < 0 || next.y >= field.rows || field.grid[next.y][next.x] != '#' {
				continue
			}
			queue = append(queue, State{next, current.steps + 1})
		}

	}

	panic("Path not found")

}

// ========================
// II
// ========================

func II(field Field) int {

	length := 0

	for y, row := range field.grid {
		for x, r := range row {
			if r != '#' {
				continue
			}

			edges := 4

			for _, dir := range DIRECTIONS {
				next := Coordinate{x + dir.x, y + dir.y}

				if next.x < 0 || next.x >= field.cols || next.y < 0 || next.y >= field.rows {
					continue
				}

				if field.grid[next.y][next.x] == '#' {
					edges--
				}
			}

			length += edges
		}
	}

	return length
}

// ========================
// PARSER
// ========================

type Field struct {
	grid       [][]rune
	rows, cols int
}

func parseInput(file string) Field {
	data := utils.ReadFile(file)
	field := Field{make([][]rune, 0), 0, 0}

	for _, row := range strings.Split(data, "\n") {
		if field.cols == 0 {
			field.cols = len(row)
		}
		field.rows++
		field.grid = append(field.grid, []rune(row))
	}

	return field
}
