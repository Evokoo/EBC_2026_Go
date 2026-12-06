package quest17_test

import (
	"fmt"

	. "github.com/Evokoo/EBC_2026_Go/17"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type Test struct {
	file   string
	part   int
	target int
}

var tests = []Test{
	// {part: 1, file: "inputs/example_I.txt", target: 21},
	// {part: 1, file: "inputs/input_I.txt", target: 154},
	{part: 2, file: "inputs/example_II.txt", target: 94},
	{part: 2, file: "inputs/input_II.txt", target: 6200},
	// {part: 3, file: "inputs/example_III.txt", target: -1},
	// {part: 3, file: "inputs/input_III.txt", target: -1},
}

var _ = Describe("EBC_2026_Go - 17", func() {
	for _, test := range tests {
		msg := fmt.Sprintf("Testing Part %d with %s", test.part, test.file)
		It(msg, func() {
			result := Solve(test.file, test.part)
			Expect(result).To(Equal((test.target)))
		})
	}
})
