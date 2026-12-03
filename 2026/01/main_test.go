package main

import (
	"testing"
)

// tests for the AdventOfCode 2026 day 1 solutions

type Case[T any] struct {
	In  string
	Out T
}

const example = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

var problem1cases = []Case[int]{
	// cases here
	{example, 186276},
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
	{example, 193050},
}

func TestProblem2(t *testing.T) {
	for _, c := range problem2cases {
		actual := solve2(c.In)
		if c.Out != actual {
			t.Fatalf("Expected: '%v', Actual: '%v'", c.Out, actual)
		}
	}
}
