// Package aoc holds shared helpers for reading and parsing puzzle input.
package aoc

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// ReadInput returns the file contents with trailing newlines removed.
// Leading whitespace is kept because some puzzles depend on it.
func ReadInput(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read input: %w", err)
	}
	return strings.TrimRight(string(b), "\r\n"), nil
}

// Example strips the newlines that surround an example pasted into a raw
// string literal, so it reaches the solution shaped like ReadInput's output.
func Example(s string) string {
	return strings.TrimRight(strings.TrimLeft(s, "\r\n"), "\r\n")
}

// Lines splits s on newlines, dropping any carriage returns.
func Lines(s string) []string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSuffix(l, "\r")
	}
	return lines
}

var intRe = regexp.MustCompile(`-?\d+`)

// Ints extracts every integer in s. A '-' directly before digits is read as a
// sign, so ranges like "1-2" yield 1 and -2.
func Ints(s string) []int {
	matches := intRe.FindAllString(s, -1)
	nums := make([]int, len(matches))
	for i, m := range matches {
		nums[i], _ = strconv.Atoi(m)
	}
	return nums
}

// Grid returns s as rows of bytes.
func Grid(s string) [][]byte {
	lines := Lines(s)
	grid := make([][]byte, len(lines))
	for i, l := range lines {
		grid[i] = []byte(l)
	}
	return grid
}
