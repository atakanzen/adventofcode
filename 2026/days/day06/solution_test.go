package main

import (
	"testing"

	"github.com/atakanzen/adventofcode/2026/internal/aoc"
)

// Paste the puzzle's example and its expected answers here.
const example = `
7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`
const example2 = example

const exampleWant1, exampleWant2 = 6, "12,22" // 12,22

// Fill these in after submitting, so refactors can't silently break them.
const answer1, answer2 = 1245, "0"

func TestPart1Example(t *testing.T) {
	if example == "" {
		t.Skip("paste the example into example")
	}
	if got := Part1(aoc.Example(example)); got != exampleWant1 {
		t.Errorf("Part1(example) = %v, want %v", got, exampleWant1)
	}
}

func TestPart2Example(t *testing.T) {
	if example2 == "" {
		t.Skip("paste the example into example")
	}
	pins := map[int]point{1: {11, 20}, 2: {10, 22}, 3: {12, 20}}
	if got := locate(aoc.Example(example2), pins, 7); got != exampleWant2 {
		t.Errorf("Part2(example) = %v, want %v", got, exampleWant2)
	}
}

func readInput(tb testing.TB) string {
	tb.Helper()
	input, err := aoc.ReadInput("input.txt")
	if err != nil || input == "" {
		tb.Skip("no puzzle input in input.txt")
	}
	return input
}

func TestPart1Input(t *testing.T) {
	got := Part1(readInput(t))
	if answer1 == 0 {
		t.Logf("Part1 = %v (set answer1 once submitted)", got)
	} else if got != answer1 {
		t.Errorf("Part1 = %v, want %v", got, answer1)
	}
}

func TestPart2Input(t *testing.T) {
	got := Part2(readInput(t))
	if answer2 == "0" {
		t.Logf("Part2 = %v (set answer2 once submitted)", got)
	} else if got != answer2 {
		t.Errorf("Part2 = %v, want %v", got, answer2)
	}
}

func BenchmarkPart1(b *testing.B) {
	input := readInput(b)
	for b.Loop() {
		Part1(input)
	}
}

func BenchmarkPart2(b *testing.B) {
	input := readInput(b)
	for b.Loop() {
		Part2(input)
	}
}
