package main

import (
	"slices"
	"strings"

	"github.com/thechriswalker/advent-of-code/aoc"
)

func main() {
	aoc.Run(2026, 2, solve1, solve2)
}

const (
	r uint8 = iota
	o
	y
	g
	b
	v
	MAX
)

func distance(a, b uint8) int {
	if b <= a {
		b += MAX
	}
	return int(b - a)
}

func parseProgram(input string) []uint8 {
	input = strings.TrimSpace(input)
	program := make([]uint8, 0, len(input))
	for _, c := range input {
		switch c {
		case 'r':
			program = append(program, r)
		case 'o':
			program = append(program, o)
		case 'y':
			program = append(program, y)
		case 'g':
			program = append(program, g)
		case 'b':
			program = append(program, b)
		case 'v':
			program = append(program, v)
		default:
			return program
		}
	}
	return program
}

func walkProgram(prog []uint8) int {
	d := 0
	pos := uint8(r)
	for _, instruction := range prog {
		d += distance(pos, instruction)
		pos = instruction
	}
	return d
}

// Implement Solution to Problem 1
func solve1(input string) int {
	//	aoc.Debugf("Input: %s", input)
	program := parseProgram(input)
	//	aoc.Debugf("Program: %v", program)
	return walkProgram(program)
}

// Implement Solution to Problem 2
func solve2(input string) int {
	prog := parseProgram(input)

	// we need to sort the program by distance, r's first, then v, then b,...

	order := map[uint8]int{
		r: 0,
		v: 1,
		b: 2,
		g: 3,
		y: 4,
		o: 5,
	}

	cmp := func(a, b uint8) int {
		aa, bb := order[a], order[b]
		return aa - bb
	}
	slices.SortFunc(prog, cmp)

	return walkProgram(prog)
}
