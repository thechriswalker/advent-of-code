package main

import (
	"testing"
)

// tests for the AdventOfCode 2026 day 2 solutions

type Case[T any] struct {
	In  string
	Out T
}

const example = `obbvb`

var problem1cases = []Case[int]{
	// cases here
	{example, 16},
	{"roygbv", 11},
	{"vbgyor", 30},
	{"vvvvvv", 35},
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
	{"rrybyb", 32},
	{"vrvbvg", 33},
	{"groovyyoyo", 55},
	{"roygbvroygbvroygbv", 103},
}

func TestProblem2(t *testing.T) {
	for _, c := range problem2cases {
		actual := solve2(c.In)
		if c.Out != actual {
			t.Fatalf("Expected: '%v', Actual: '%v'", c.Out, actual)
		}
	}
}
