package quest16

func Solve(file string, part int) int {
	shelf := parseInput(file, part)

	switch part {
	case 1:
		return I(shelf)
	case 2, 3:
		return II(shelf)
	}

	panic("Invalid quest part")
}
