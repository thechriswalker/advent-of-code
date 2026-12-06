package main

import (
	"testing"
)

// tests for the AdventOfCode 2026 day 5 solutions

type Case[T any] struct {
	In  string
	Out T
}

const example = `[9] [*9] [/2] [1->9] [oct] [bksp]`

var problem1cases = []Case[int]{
	// cases here
	{example, 4268},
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
	{example, 35332647},
}

func TestProblem2(t *testing.T) {
	for _, c := range problem2cases {
		actual := solve2(c.In)
		if c.Out != actual {
			t.Fatalf("Expected: '%v', Actual: '%v'", c.Out, actual)
		}
	}
}
