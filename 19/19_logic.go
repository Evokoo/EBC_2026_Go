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
			a := glass.layers[0][y][x]
			b := glass.layers[1][y][x]

			colors[glass.Mix(a, b)]++
		}
	}

	return glass.Score(colors)
}

// ========================
// II
// ========================

func II(glass Glass) int {
	best := 0

	for _, permutation := range GeneratePermutations() {
		colors := make(map[byte]int)

		for x := 0; x < glass.cols; x++ {
			for y := 0; y < glass.rows; y++ {
				a := glass.layers[0][y][x]
				b := permutation[glass.layers[1][y][x]]
				colors[glass.Mix(a, b)]++
			}
		}

		best = max(best, glass.Score(colors))
	}

	return best
}

func GeneratePermutations() []map[byte]byte {
	keys := [4]byte{'1', '2', '3', '4'}
	vals := [4]byte{'M', 'C', 'Y', 'K'}
	perms := make([]map[byte]byte, 0, 24)

	var gen func(k int)
	gen = func(k int) {
		if k == 1 {
			m := make(map[byte]byte, 4)
			for i := 0; i < 4; i++ {
				m[keys[i]] = vals[i]
			}
			perms = append(perms, m)
			return
		}

		for i := 0; i < k; i++ {
			gen(k - 1)
			if k%2 == 1 {
				vals[0], vals[k-1] = vals[k-1], vals[0]
			} else {
				vals[i], vals[k-1] = vals[k-1], vals[i]
			}
		}
	}

	gen(4)
	return perms
}

// ========================
// PARSER
// ========================

type Glass struct {
	layers     [][]string
	rows, cols int
}

func (g Glass) Mix(a, b byte) byte {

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
func (g Glass) Score(colors map[byte]int) int {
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
