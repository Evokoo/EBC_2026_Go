package quest19

import (
	"cmp"
	"slices"
	"strings"

	"github.com/Evokoo/EBC_2026_Go/utils"
)

// ========================
// I
// ========================

func I(glass Glass) int {
	colors := make(map[byte]int)

	for x := 0; x < glass.cols; x++ {
		for y := 0; y < glass.rows; y++ {
			colors[glass.Mix(x, y)]++
		}
	}

	values := make([]int, 0, len(colors))
	for _, value := range colors {
		values = append(values, value)
	}

	slices.SortFunc(values, func(a, b int) int {
		return cmp.Compare(b, a)
	})

	result := 1

	for i := 0; i < 3; i++ {
		result *= values[i]
	}

	return result
}

// ========================
// PARSER
// ========================

type Glass struct {
	layers     [][]string
	rows, cols int
}

func (g Glass) Mix(x, y int) byte {
	a := g.layers[0][y][x]
	b := g.layers[1][y][x]

	if a == b {
		return a
	}

	if a == 'K' || b == 'K' {
		return 'K'
	}

	if a == 'C' && b == 'M' || a == 'M' && b == 'C' {
		return 'B'
	}

	if a == 'C' && b == 'Y' || a == 'Y' && b == 'C' {
		return 'G'
	}

	if a == 'M' && b == 'Y' || a == 'Y' && b == 'M' {
		return 'R'
	}

	panic("Invalid combination")
}

func parseInput(file string) Glass {
	data := utils.ReadFile(file)

	result := Glass{make([][]string, 0), 0, 0}

	for layer := range strings.SplitSeq(data, "\n\n") {
		lines := strings.Split(layer, "\n")

		if result.cols == 0 {
			result.cols = len(lines[0])
		}

		if result.rows == 0 {
			result.rows = len(lines)
		}

		result.layers = append(result.layers, lines)
	}

	return result
}
