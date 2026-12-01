// Command new scaffolds days/dayNN for an Advent of Code puzzle.
//
//	go run ./cmd/new 3
package main

import (
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"text/template"
)

//go:embed templates/*.tmpl
var templates embed.FS

const (
	year    = 2026
	lastDay = 12
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./cmd/new <day>")
		os.Exit(2)
	}
	day, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid day %q\n", os.Args[1])
		os.Exit(2)
	}
	if err := scaffold(".", day); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	dir := dayDir(".", day)
	fmt.Printf("created %s\n\nnext:\n", dir)
	fmt.Printf("  1. paste your input into %s\n", filepath.Join(dir, "input.txt"))
	fmt.Printf("  2. paste the example into %s\n", filepath.Join(dir, "solution_test.go"))
	fmt.Printf("  3. go test ./%s && go run ./%s\n", dir, dir)
}

func dayDir(root string, day int) string {
	return filepath.Join(root, "days", fmt.Sprintf("day%02d", day))
}

func scaffold(root string, day int) error {
	if day < 1 || day > lastDay {
		return fmt.Errorf("day must be 1-%d, got %d", lastDay, day)
	}
	dir := dayDir(root, day)
	if _, err := os.Stat(dir); err == nil {
		return fmt.Errorf("%s already exists", dir)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	tmpl, err := template.ParseFS(templates, "templates/*.tmpl")
	if err != nil {
		return err
	}
	for _, name := range []string{"solution.go", "solution_test.go"} {
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		err = tmpl.ExecuteTemplate(f, name+".tmpl", struct{ Year, Day int }{year, day})
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(dir, "input.txt"), nil, 0o644)
}
