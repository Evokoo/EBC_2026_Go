package quest16

import (
	"github.com/Evokoo/EBC_2026_Go/utils"
)

// ========================
// I
// ========================

func I(shelf []Shade) int {
	length := len(shelf)
	moves := 0

	for a := 0; a < length; a++ {
		if a+1 < length && shelf[a].colour == shelf[a+1].colour {
			continue
		}

		for b := length - 1; b > a+1; b-- {
			if shelf[a].colour == shelf[b].colour && b-a > 1 {

				for l, r := a+1, b; l < r; l, r = l+1, r-1 {
					shelf[l], shelf[r] = shelf[r], shelf[l]
				}

				moves++
				break
			}
		}
	}

	return moves
}

// ========================
// PARSER
// ========================

type Shade struct {
	colour rune
	count  int
}

type Shelf []Shade

func parseInput(file string) []Shade {
	data := utils.ReadFile(file)

	var shelf []Shade
	shade := Shade{colour: rune(data[0]), count: 1}

	for _, char := range data[1:] {
		if char == shade.colour {
			shade.count++
		} else {
			shelf = append(shelf, shade)
			shade = Shade{colour: char, count: 1}
		}
	}

	shelf = append(shelf, shade)
	return shelf
}
