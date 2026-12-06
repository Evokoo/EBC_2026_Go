package quest17

func Solve(file string, part int) int {
	field := parseInput(file)

	switch part {
	case 1:
		return I(field)
	case 2:
		return II(field)
	}

	panic("Invalid Quest Part")
}
