package main

import (
	"testing"
)

// tests for the AdventOfCode 2026 day 4 solutions

type Case[T any] struct {
	In  string
	Out T
}

const example = `rgbrgbrgbr`

var problem1cases = []Case[int]{
	// cases here
	{example, 3},
	{"?rv", 2},
	{"o??v???y", 5},
	{`??bg?v??`, 4},
	{`??b?????`, 1},
	{`??????`, 1},
}

func TestProblem1(t *testing.T) {
	for _, c := range problem1cases {
		actual := solve1(c.In)
		if c.Out != actual {
			t.Fatalf("Expected: '%v', Actual: '%v'", c.Out, actual)
		}
	}
}

var problem2cases = []Case[int]{
	// cases here
	{`rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r`, 16},
}

func TestProblem2(t *testing.T) {
	for _, c := range problem2cases {
		actual := solve2(c.In)
		if c.Out != actual {
			t.Fatalf("Expected: '%v', Actual: '%v'", c.Out, actual)
		}
	}
}
