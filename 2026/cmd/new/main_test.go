package main

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScaffoldCreatesDay(t *testing.T) {
	root := t.TempDir()
	if err := scaffold(root, 3); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "days", "day03")

	input, err := os.ReadFile(filepath.Join(dir, "input.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if len(input) != 0 {
		t.Errorf("input.txt = %q, want empty", input)
	}

	fset := token.NewFileSet()
	sol, err := parser.ParseFile(fset, filepath.Join(dir, "solution.go"), nil, 0)
	if err != nil {
		t.Fatalf("solution.go does not parse: %v", err)
	}
	for _, name := range []string{"Part1", "Part2", "main"} {
		if sol.Scope.Lookup(name) == nil {
			t.Errorf("solution.go does not declare %s", name)
		}
	}
	if _, err := parser.ParseFile(fset, filepath.Join(dir, "solution_test.go"), nil, 0); err != nil {
		t.Fatalf("solution_test.go does not parse: %v", err)
	}
}

func TestScaffoldRejectsOutOfRange(t *testing.T) {
	for _, day := range []int{0, 13} {
		if err := scaffold(t.TempDir(), day); err == nil {
			t.Errorf("scaffold(day %d) = nil, want error", day)
		}
	}
}

func TestScaffoldRefusesExisting(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "days", "day03")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	sol := filepath.Join(dir, "solution.go")
	if err := os.WriteFile(sol, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := scaffold(root, 3); err == nil {
		t.Error("scaffold on existing day = nil, want error")
	}
	if got, _ := os.ReadFile(sol); string(got) != "keep" {
		t.Errorf("solution.go = %q, want it untouched", got)
	}
}

func TestScaffoldUsesYear(t *testing.T) {
	root := t.TempDir()
	if err := scaffold(root, 3); err != nil {
		t.Fatal(err)
	}
	sol, err := os.ReadFile(filepath.Join(root, "days", "day03", "solution.go"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "https://adventofcode.com/2026/day/3"; !strings.Contains(string(sol), want) {
		t.Errorf("solution.go missing %q:\n%s", want, sol)
	}
}
