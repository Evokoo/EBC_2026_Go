package quest20

import (
	"strconv"
	"strings"

	"github.com/Evokoo/EBC_2026_Go/utils"
)

// ========================
// I
// ========================

func I(equations []Equation) int {
	segments := 0

	for _, equation := range equations {
		if equation.IsValid() {
			segments += equation.segments
		}
	}

	return segments
}

// ========================
// PARSER
// ========================

var SEGMENTS = map[rune]int{
	'0': 6, '1': 2, '2': 5, '3': 5, '4': 4, '5': 5, '6': 6, '7': 3, '8': 7, '9': 6, '+': 2, '-': 1, '=': 2,
}

type Equation struct {
	left, right []string
	segments    int
}

func (e Equation) IsValid() bool {
	solve := func(equation []string) int {
		a, _ := strconv.Atoi(equation[0])
		b, _ := strconv.Atoi(equation[2])

		switch equation[1] {
		case "+":
			return a + b
		case "-":
			return a - b
		default:
			panic("Invalid Operator")
		}
	}
	return solve(e.left) == solve(e.right)
}

func parseInput(file string) []Equation {
	data := utils.ReadFile(file)

	var equations []Equation

	for equation := range strings.SplitSeq(data, "\n") {
		segments := 0

		for _, char := range equation {
			if count, found := SEGMENTS[char]; found {
				segments += count
			}
		}

		parts := strings.Split(equation, "=")
		l := strings.Fields(parts[0])
		r := strings.Fields(parts[1])

		equations = append(equations, Equation{l, r, segments})
	}

	return equations
}
