package aoc

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReadInputTrimsTrailingNewlinesOnly(t *testing.T) {
	p := writeFile(t, t.TempDir(), "input.txt", "  a\r\nb\n\n")
	got, err := ReadInput(p)
	if err != nil {
		t.Fatal(err)
	}
	if want := "  a\r\nb"; got != want {
		t.Errorf("ReadInput = %q, want %q", got, want)
	}
}

func TestLines(t *testing.T) {
	got := Lines("a\r\nb")
	if want := []string{"a", "b"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Lines = %q, want %q", got, want)
	}
}

func TestInts(t *testing.T) {
	got := Ints("x=-3, y=12 z7")
	if want := []int{-3, 12, 7}; !reflect.DeepEqual(got, want) {
		t.Errorf("Ints = %v, want %v", got, want)
	}
}

func TestGrid(t *testing.T) {
	got := Grid("ab\ncd")
	if want := [][]byte{[]byte("ab"), []byte("cd")}; !reflect.DeepEqual(got, want) {
		t.Errorf("Grid = %q, want %q", got, want)
	}
}

func TestInputPathPrefersCallerDir(t *testing.T) {
	withInput := t.TempDir()
	want := writeFile(t, withInput, "input.txt", "x")
	if got := inputPath(filepath.Join(withInput, "solution.go")); got != want {
		t.Errorf("inputPath = %q, want %q", got, want)
	}
}

func TestInputPathMissingEverywhereNamesCallerDir(t *testing.T) {
	t.Chdir(t.TempDir())
	dir := t.TempDir()
	want := filepath.Join(dir, "input.txt")
	if got := inputPath(filepath.Join(dir, "solution.go")); got != want {
		t.Errorf("inputPath = %q, want %q", got, want)
	}
}

func TestInputPathFallsBackToWorkingDir(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFile(t, ".", "input.txt", "x")
	if got := inputPath("example.com/mod/days/day01/solution.go"); got != "input.txt" {
		t.Errorf("inputPath = %q, want %q", got, "input.txt")
	}
}

func TestExampleTrimsSurroundingNewlines(t *testing.T) {
	got := Example("\n  a\nb\n")
	if want := "  a\nb"; got != want {
		t.Errorf("Example = %q, want %q", got, want)
	}
}

func TestRunAllowsDifferentPartTypes(t *testing.T) {
	p := writeFile(t, t.TempDir(), "input.txt", "5")
	var buf bytes.Buffer
	if err := run(&buf, p, func(s string) int { return len(s) }, func(s string) string { return s + "!" }); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "Part 2: 5!") {
		t.Errorf("output %q missing %q", buf.String(), "Part 2: 5!")
	}
}

func TestRunPrintsBothParts(t *testing.T) {
	p := writeFile(t, t.TempDir(), "input.txt", "5")
	var buf bytes.Buffer
	if err := run(&buf, p, func(s string) int { return len(s) }, func(s string) int { return len(s) }); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"Part 1: 1", "Part 2: 1"} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q missing %q", out, want)
		}
	}
}

func TestRunEmptyInputErrors(t *testing.T) {
	dir := t.TempDir()
	paths := map[string]string{
		"empty":   writeFile(t, dir, "input.txt", "\n"),
		"missing": filepath.Join(dir, "nope.txt"),
	}
	id := func(s string) string { return s }
	for name, p := range paths {
		err := run(&bytes.Buffer{}, p, id, id)
		if err == nil || !strings.Contains(err.Error(), "paste your puzzle input") {
			t.Errorf("%s: err = %v, want message containing %q", name, err, "paste your puzzle input")
		}
	}
}
