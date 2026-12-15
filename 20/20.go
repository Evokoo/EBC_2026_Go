package quest20

func Solve(file string, part int) int {
	equations := parseInput(file)

	switch part {
	case 1:
		return I(equations)
	case 2:
		return 0
	case 3:
		return 0
	}

	panic("Invalid Quest Part")
}
