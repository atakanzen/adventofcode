// Day 5: https://adventofcode.com/2026/day/5
package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/atakanzen/adventofcode/2026/internal/aoc"
)

type op string

const (
	opAppend  op = "append"
	opMult    op = "mult"
	opDiv     op = "div"
	opReplace op = "repl"
	opOct     op = "oct"
	opBksp    op = "bksp"
)

type button struct {
	Op   op
	A, B int
}

func parseButtons(input string) []button {
	var buttons []button
	for tok := range strings.FieldsSeq(input) {
		s := strings.Trim(tok, "[]")
		switch {
		case s == "oct":
			buttons = append(buttons, button{Op: opOct})
		case s == "bksp":
			buttons = append(buttons, button{Op: opBksp})
		case s[0] == '*':
			buttons = append(buttons, button{Op: opMult, A: mustAtoi(s[1:])})
		case s[0] == '/':
			buttons = append(buttons, button{Op: opDiv, A: mustAtoi(s[1:])})
		default:
			if a, b, ok := strings.Cut(s, "->"); ok {
				buttons = append(buttons, button{Op: opReplace, A: mustAtoi(a), B: mustAtoi(b)})
			} else {
				buttons = append(buttons, button{Op: opAppend, A: mustAtoi(s)})
			}
		}
	}
	return buttons
}

func mustAtoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

func apply(b button, v int) int {
	switch b.Op {
	case opAppend:
		if v == 0 {
			return b.A
		}
		return mustAtoi(strconv.Itoa(v) + strconv.Itoa(b.A))
	case opMult:
		return v * b.A
	case opDiv:
		return v / b.A
	case opReplace:
		r, err := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(v), strconv.Itoa(b.A), strconv.Itoa(b.B)))
		if err != nil {
			panic(err)
		}
		return r
	case opOct:
		r, err := strconv.Atoi(fmt.Sprintf("%o", v))
		if err != nil {
			panic(err)
		}
		return r
	case opBksp:
		return v / 10
	default:
		panic(1)
	}
}

func reachableSum(buttons []button, presses int) int {
	seen := map[int]bool{0: true}
	frontier := []int{0}
	for pressed := 0; len(frontier) > 0 && (presses < 0 || pressed < presses); pressed++ {
		var next []int
		for _, v := range frontier {
			for _, b := range buttons {
				r := apply(b, v)
				if r > 9999 && presses < 0 {
					continue
				}
				if !seen[r] {
					seen[r] = true
					next = append(next, r)
				}
			}
		}
		frontier = next
	}

	sum := 0
	for v := range seen {
		sum += v
	}
	return sum
}

func Part1(input string) int {
	return reachableSum(parseButtons(input), 3)
}

func Part2(input string) int {
	return reachableSum(parseButtons(input), -1)
}

func main() {
	aoc.Run(Part1, Part2)
}
