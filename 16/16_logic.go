package quest16

import (
	"strings"

	"github.com/Evokoo/EBC_2026_Go/utils"
)

// ========================
// I
// ========================

func I(shelf []Shade) int {
	length := len(shelf)
	flips := 0

	for a := 0; a < length; a++ {
		if a+1 < length && shelf[a].colour == shelf[a+1].colour {
			continue
		}

		for b := length - 1; b > a+1; b-- {
			if shelf[a].colour == shelf[b].colour && b-a > 1 {

				for l, r := a+1, b; l < r; l, r = l+1, r-1 {
					shelf[l], shelf[r] = shelf[r], shelf[l]
				}

				flips++
				break
			}
		}
	}

	return flips
}

// ========================
// II && III
// ========================

func II(shelf []Shade) int {
	length := len(shelf)
	flips := 0

	for a := 0; a < length; a++ {
		if a+1 < length && shelf[a].colour == shelf[a+1].colour {
			continue
		}

		for b := length - 1; b > a+1; b-- {
			if shelf[a].colour == shelf[b].colour && b-a > 1 {
				for i := a + 1; i <= b; i++ {
					flips += shelf[i].count
				}

				for l, r := a+1, b; l < r; l, r = l+1, r-1 {
					shelf[l], shelf[r] = shelf[r], shelf[l]
				}
				break
			}
		}
	}

	return flips
}

// ========================
// PARSER
// ========================

type Shade struct {
	colour rune
	count  int
}

type Shelf []Shade

func parseInput(file string, part int) []Shade {
	data := utils.ReadFile(file)

	if part == 2 {
		data = strings.Repeat(data, 10)
	}

	if part == 3 {
		data = strings.Repeat(data, 100)
	}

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
