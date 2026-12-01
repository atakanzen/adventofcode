package aoc

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// Run reads input.txt next to the caller's source file (or the working
// directory, for -trimpath builds), runs both parts and prints their answers
// with timings.
func Run[A, B any](part1 func(string) A, part2 func(string) B) {
	_, file, _, _ := runtime.Caller(1)
	if err := run(os.Stdout, inputPath(file), part1, part2); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func inputPath(callerFile string) string {
	p := filepath.Join(filepath.Dir(callerFile), "input.txt")
	if _, err := os.Stat(p); err == nil {
		return p
	}
	// Builds with -trimpath record module-relative source paths.
	if _, err := os.Stat("input.txt"); err == nil {
		return "input.txt"
	}
	return p
}

func run[A, B any](w io.Writer, path string, part1 func(string) A, part2 func(string) B) error {
	input, err := ReadInput(path)
	if err != nil || input == "" {
		return fmt.Errorf("input.txt missing or empty at %s — paste your puzzle input", path)
	}
	timed(w, 1, func() any { return part1(input) })
	timed(w, 2, func() any { return part2(input) })
	return nil
}

func timed(w io.Writer, part int, solve func() any) {
	start := time.Now()
	answer := solve()
	fmt.Fprintf(w, "Part %d: %v (%s)\n", part, answer, time.Since(start))
}
