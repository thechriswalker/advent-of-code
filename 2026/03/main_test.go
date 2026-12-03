package main

import (
	"testing"
)

// tests for the AdventOfCode 2026 day 3 solutions

type Case[T any] struct {
	In  string
	Out T
}

var problem1cases = []Case[int]{
	// cases here
	{`#...#
.....
.....
.....
#...#`, 1},
	{`.#..#
.....
.....
.#..#
.....`, 1},
	{`.....
.....
.##..
.##..
.....`, 1},
	{`#.###
.##.#
##.##
.#.#.
.##.#`, 1},
	{`#..#
.##.
.##.
#..#`, 2},
	{`#...#
.....
..#.#
.....
#.#.#`, 2},
	{`#...#..
.......
..#...#
.......
#...#..
.......
..#...#`, 2},
	{`.##..
.##.#
.....
#.##.
..##.`, 2},
	{`#.#.#
.....
#.#.#
.....
#.#.#`, 5},
	{`#####
#####
#####
#####
#####`, 30},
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
	{`#...#
.....
.....
.....
#...#`, 1},
	{`.#...
....#
.....
#....
...#.`, 1},
	{`..#..
.....
#...#
.....
..#..`, 1},
	{`....#..
.......
#......
.......
......#
.......
..#....`, 1},
	{`#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`, 6},
	{`..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`, 6},
	{`#.###
.##.#
##.##
.#.#.
.##.#`, 5},
	{`#######
#######
#######
#######
#######
#######
#######`, 196},
}

func TestProblem2(t *testing.T) {
	for _, c := range problem2cases {
		actual := solve2(c.In)
		if c.Out != actual {
			t.Fatalf("Expected: '%v', Actual: '%v'", c.Out, actual)
		}
	}
}
