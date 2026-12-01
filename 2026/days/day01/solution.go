// Day 1: https://adventofcode.com/2026/day/1
package main

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/atakanzen/adventofcode/2026/internal/aoc"
)

type idCount struct{ id, count int }

func idsByCount(input string) []idCount {
	counts := make(map[int]int)
	for line := range strings.Lines(input) {
		id, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			panic(err)
		}
		counts[id]++
	}

	ids := make([]idCount, 0, len(counts))
	for id, n := range counts {
		ids = append(ids, idCount{id, n})
	}

	slices.SortFunc(ids, func(a, b idCount) int {
		return cmp.Or(cmp.Compare(b.count, a.count), cmp.Compare(a.id, b.id))
	})

	return ids
}

func product(ids []idCount) int {
	p := 1
	for _, c := range ids {
		p *= c.id
	}
	return p
}

func Part1(input string) int {
	ids := idsByCount(input)
	mostUsedThreeLabelIDs := ids[:3]

	return product(mostUsedThreeLabelIDs)
}

func Part2(input string) int {
	ids := idsByCount(input)
	leastUsedThreeLabelIDs := ids[len(ids)-3:]

	return product(leastUsedThreeLabelIDs)
}

func main() {
	aoc.Run(Part1, Part2)
}
