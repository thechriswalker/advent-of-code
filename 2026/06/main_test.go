package main

import (
	"testing"

	"github.com/thechriswalker/advent-of-code/aoc"
)

// tests for the AdventOfCode 2026 day 6 solutions

type Case[T any] struct {
	In  string
	Out T
}

const example = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`

var problem1cases = []Case[int]{
	// cases here
	{example, 6},
}

func TestProblem1(t *testing.T) {
	for _, c := range problem1cases {
		actual := solve1(c.In)
		if c.Out != actual {
			t.Fatalf("Expected: '%v', Actual: '%v'", c.Out, actual)
		}
	}
}

var problem2cases = []Case[string]{
	// cases here
	//{example, "12,22"},
}

func TestProblem2(t *testing.T) {
	knownCoordinates = map[int]aoc.V2{
		1: aoc.Vec2(11, 20),
		2: aoc.Vec2(10, 22),
		3: aoc.Vec2(12, 20),
	}
	unknownID = 7
	for _, c := range problem2cases {
		actual := solve2(c.In)
		if c.Out != actual {
			t.Fatalf("Expected: '%v', Actual: '%v'", c.Out, actual)
		}
	}
}
