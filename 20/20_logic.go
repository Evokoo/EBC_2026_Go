package quest20

import (
	"strconv"
	"strings"

	"github.com/Evokoo/EBC_2026_Go/utils"
)

// ========================
// I && II
// ========================

func I(equations []Equation, base int) int {
	segments := 0

	for _, equation := range equations {
		if equation.IsValid(base) {
			segments += equation.segments
		}
	}

	if base == 10 {
		return segments
	}

	newBase := strconv.FormatInt(int64(segments), base)
	result, _ := strconv.Atoi(newBase)

	return result
}

// ========================
// PARSER
// ========================

var SEGMENTS = map[rune]int{
	'0': 6,
	'1': 2,
	'2': 5,
	'3': 5,
	'4': 4,
	'5': 5,
	'6': 6,
	'7': 3,
	'8': 7,
	'9': 6,
	'A': 6,
	'+': 2,
	'-': 1,
	'=': 2,
}

type Equation struct {
	left, right []string
	segments    int
}

func (e Equation) IsValid(base int) bool {
	return EquationSolver(e.left, base) == EquationSolver(e.right, base)
}

func EquationSolver(equation []string, base int) int {
	a, _ := strconv.ParseInt(equation[0], base, 0)
	b, _ := strconv.ParseInt(equation[2], base, 0)

	switch equation[1] {
	case "+":
		return int(a + b)
	case "-":
		return int(a - b)
	default:
		panic("Invalid Operator")
	}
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
