# Advent of Code 2026 — Go

Solutions for [Advent of Code 2026](https://adventofcode.com/2026) (12 days).

## Layout

```
cmd/new/        scaffolds a new day from templates
internal/aoc/   input helpers (ReadInput, Lines, Ints, Grid) and Run
days/dayNN/
  solution.go       Part1, Part2 and main
  solution_test.go  example tests, real-input tests, benchmarks
  input.txt         your puzzle input (gitignored)
```

## Daily workflow

```sh
go run ./cmd/new 3                 # creates days/day03
# paste your input into days/day03/input.txt
# paste the example + expected answers into days/day03/solution_test.go
go test ./days/day03               # example tests (skipped until an example is pasted)
go run ./days/day03                # prints both answers with timings
```

After an answer is accepted, set `answer1`/`answer2` in `solution_test.go` so
later refactors can't silently break it. Benchmarks:

```sh
go test -bench . ./days/day03
```

Parts return `int`; change the signature (and the test constants) when a
puzzle wants a string.

## Inputs

Puzzle inputs are not committed — the AoC author asks that they stay private.
`input.txt` files are gitignored, and tests that need them skip when they are
missing, so `go test ./...` passes on a fresh clone.
