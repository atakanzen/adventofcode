// Day 6: https://adventofcode.com/2026/day/6
package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/atakanzen/adventofcode/2026/internal/aoc"
)

func mustAtoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

func adjacencyMap(input string) map[int][]int {
	adjacency := make(map[int][]int)
	for _, line := range aoc.Lines(input) {
		left, right, _ := strings.Cut(line, "-")
		a := mustAtoi(left)
		for s := range strings.SplitSeq(right, ",") {
			b := mustAtoi(s)
			adjacency[a] = append(adjacency[a], b)
			adjacency[b] = append(adjacency[b], a)
		}
	}
	return adjacency
}

func Part1(input string) int {
	adjacency := adjacencyMap(input)

	count := make(map[int]int, len(adjacency))
	for light, neighbours := range adjacency {
		count[light] = len(neighbours)
	}

	for len(count) > 1 {
		var ring []int
		for light, c := range count {
			if c < 4 {
				ring = append(ring, light)
			}
		}

		for _, light := range ring {
			delete(count, light)
			for _, n := range adjacency[light] {
				if _, ok := count[n]; ok {
					count[n]--
				}
			}
		}
	}

	for light := range count {
		return light
	}

	panic("no middle light!")
}

type point struct{ x, y int }

func steps(adjacency map[int][]int, start int) map[int]int {
	dist := map[int]int{start: 0}
	queue := []int{start}
	for len(queue) > 0 {
		light := queue[0]
		queue = queue[1:]
		for _, n := range adjacency[light] {
			if _, ok := dist[n]; !ok {
				dist[n] = dist[light] + 1
				queue = append(queue, n)
			}
		}
	}
	return dist
}

func layout(adjacency map[int][]int) map[int]point {
	side := int(math.Sqrt(float64(len(adjacency))))

	cornerA := 0
	for light, ns := range adjacency {
		if len(ns) == 2 {
			cornerA = light
			break
		}
	}
	fromA := steps(adjacency, cornerA)

	cornerB := 0
	for light, ns := range adjacency {
		if len(ns) == 2 && fromA[light] == side-1 {
			cornerB = light
			break
		}
	}
	fromB := steps(adjacency, cornerB)

	pos := make(map[int]point, len(adjacency))
	for light := range adjacency {
		a, b := fromA[light], fromB[light]
		pos[light] = point{(a + b - (side - 1)) / 2, (a - b + (side - 1)) / 2}
	}
	return pos
}

func locate(input string, pins map[int]point, target int) string {
	pos := layout(adjacencyMap(input))

	for _, swap := range []bool{false, true} {
		for _, sx := range []int{1, -1} {
			for _, sy := range []int{1, -1} {
				turn := func(p point) point {
					if swap {
						p.x, p.y = p.y, p.x
					}
					return point{sx * p.x, sy * p.y}
				}

				one := turn(pos[1])
				shift := point{pins[1].x - one.x, pins[1].y - one.y}
				place := func(light int) point {
					p := turn(pos[light])
					return point{p.x + shift.x, p.y + shift.y}
				}

				if place(2) == pins[2] && place(3) == pins[3] {
					p := place(target)
					return fmt.Sprintf("%d,%d", p.x, p.y)
				}
			}
		}
	}
	panic("no orientation fits the pins")
}

func Part2(input string) string {
	pins := map[int]point{1: {47, 30}, 2: {29, 59}, 3: {56, 35}}
	return locate(input, pins, 2026)
}

func main() {
	aoc.Run(Part1, Part2)
}
