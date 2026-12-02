// Day 2: https://adventofcode.com/2026/day/2
package main

import (
	"strings"

	"github.com/atakanzen/adventofcode/2026/internal/aoc"
)

const waypoints = "roygbv"
const n = len(waypoints)

func Part1(input string) int {
	total, currPosition := 0, 0
	for i := range len(input) {
		target := strings.IndexByte(waypoints, input[i])
		total += (target-currPosition+n-1)%n + 1
		currPosition = target
	}
	return total
}

func Part2(input string) int {
	var counts [n]int
	for i := range len(input) {
		counts[strings.IndexByte(waypoints, input[i])]++
	}

	total, currPosition := 0, 0
	for range len(input) {
		for step := range n {
			if potentialTarget := (currPosition - step + n) % n; counts[potentialTarget] > 0 {
				counts[potentialTarget]--
				currPosition = potentialTarget
				total += n - step
				break
			}
		}
	}
	return total
}

func main() {
	aoc.Run(Part1, Part2)
}
