// Day 3: https://adventofcode.com/2026/day/3
package main

import (
	"github.com/atakanzen/adventofcode/2026/internal/aoc"
)

type point struct{ row, col int }

func cornersOf(grid [][]byte) []point {
	var corners []point
	for rowIndex, row := range grid {
		for col, cell := range row {
			if cell == '#' {
				corners = append(corners, point{rowIndex, col})
			}
		}
	}

	return corners
}

func countSquares(input string, rotated bool) int {
	grid := aoc.Grid(input)
	lastRow := len(grid) - 1
	corners := cornersOf(grid)

	squareCount := 0
	for i, topLeft := range corners {
		for _, topRight := range corners[i+1:] {
			rowsTravelled := topRight.row - topLeft.row
			colsTravelled := topRight.col - topLeft.col

			if !rotated && rowsTravelled != 0 {
				break
			}
			if colsTravelled < 0 {
				continue
			}

			bottomRightRow, bottomRightCol := topRight.row+colsTravelled, topRight.col-rowsTravelled
			bottomLeftRow, bottomLeftCol := topLeft.row+colsTravelled, topLeft.col-rowsTravelled
			if bottomRightRow > lastRow || bottomLeftCol < 0 {
				continue
			}

			if grid[bottomRightRow][bottomRightCol] == '#' && grid[bottomLeftRow][bottomLeftCol] == '#' {
				squareCount++
			}
		}
	}
	return squareCount
}

func Part1(input string) int {
	return countSquares(input, false)
}

func Part2(input string) int {
	return countSquares(input, true)
}

func main() {
	aoc.Run(Part1, Part2)
}
