package quest19

func Solve(file string, part int) int {
	glass := parseInput(file)

	switch part {
	case 1:
		return I(glass)
	case 2:
		return II(glass)
	}

	panic("Invalid Quest Part")
}
