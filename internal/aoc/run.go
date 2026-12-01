package aoc

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// Run reads input.txt next to the caller's source file (falling back to the
// working directory), runs both parts and prints their answers with timings.
func Run[T any](part1, part2 func(string) T) {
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
	return "input.txt"
}

func run[T any](w io.Writer, path string, part1, part2 func(string) T) error {
	input, err := ReadInput(path)
	if err != nil || input == "" {
		return fmt.Errorf("input.txt missing or empty at %s — paste your puzzle input", path)
	}
	for i, part := range []func(string) T{part1, part2} {
		start := time.Now()
		answer := part(input)
		fmt.Fprintf(w, "Part %d: %v (%s)\n", i+1, answer, time.Since(start))
	}
	return nil
}
