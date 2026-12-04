// Day 4: https://adventofcode.com/2026/day/4
package main

import (
	"strings"

	"github.com/atakanzen/adventofcode/2026/internal/aoc"
)

func minInstructions(barcode string) int {
	buf := make([]byte, len(barcode))

nextK:
	for k := 1; ; k++ {
		slots := buf[:k]
		clear(slots)
		for i := range len(barcode) {
			color := barcode[i]
			if color == '?' {
				continue
			}

			slot := i % k
			switch slots[slot] {
			case 0:
				slots[slot] = color
			case color:
			default:
				continue nextK
			}
		}

		return k
	}
}

func Part1(input string) int {
	instructions := 0
	barcodes := aoc.Lines(input)

	for _, barcode := range barcodes {
		instructions += minInstructions(barcode)
	}

	return instructions
}

func Part2(input string) int {
	lines := aoc.Lines(input)
	barcode := strings.Join(lines, "")

	return minInstructions(barcode)
}

func main() {
	aoc.Run(Part1, Part2)
}
