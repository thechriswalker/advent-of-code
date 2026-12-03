package main

import (
	"github.com/thechriswalker/advent-of-code/aoc"
)

func main() {
	aoc.Run(2026, 3, solve1, solve2)
}

// Implement Solution to Problem 1
func solve1(input string) int {
	g := aoc.CreateFixedByteGridFromString(input, '.')

	// aoc.PrintByteGridC(g, map[byte]aoc.Color{
	// 	'#': aoc.BoldGreen,
	// })

	_, _, maxx, maxy := g.Bounds()

	count := 0
	aoc.IterateByteGridv(g, func(p aoc.V2, b byte) {
		if b == '#' {
			count += checkSquareSquaresAt(g, maxx, maxy, p)
		}
	})

	return count
}

func squareAt(g aoc.ByteGrid, p, v aoc.V2) bool {
	// assume p is '#' already.
	// we move v and check, then rotate v right-hand, and check again, rotate, check. done.
	n := p.Add(v)
	if b, _ := g.Atv(n); b != '#' {
		return false
	}
	v = v.RotateRight()
	n = n.Add(v)
	if b, _ := g.Atv(n); b != '#' {
		return false
	}
	v = v.RotateRight()
	n = n.Add(v)
	if b, _ := g.Atv(n); b != '#' {
		return false
	}
	return true
}

func checkSquareSquaresAt(g aoc.ByteGrid, maxx, maxy int, p aoc.V2) int {
	found := 0
	// what is the largest square to the right and below.
	dx := maxx - p.X
	dy := maxy - p.Y
	// squares must be at least 1.
	d := min(dx, dy)
	for i := 1; i <= d; i++ {
		if squareAt(g, p, aoc.Vec2(i, 0)) {
			found++
			if aoc.IsDebug() {
				aoc.PrintByteGridFunc(g, func(x, y int, b byte) aoc.Color {
					// there are 4 points to color
					if b != '#' {
						return aoc.BoldBlack
					}
					if x == p.X && (y == p.Y || y == p.Y+i) {
						return aoc.BoldRed
					}
					if x == p.X+i && (y == p.Y || y == p.Y+i) {
						return aoc.BoldRed
					}
					return aoc.BoldGreen
				})
			}
		}
	}
	return found
}

func checkRotatedSquareSquaresAt(g aoc.ByteGrid, maxx, maxy int, p aoc.V2) int {
	// start with the suqare ones.
	found := 0
	// what is the largest square to the right and below.
	dx := maxx - p.X
	dy := maxy - p.Y
	// square squares start at 1
	// rotated squares must be at least +2 on a side.
	// but we have to consider the maximum size which could be the full diagonal.
	d := max(dx, dy)
	for i := 1; i <= d; i++ {
		// i = max grid size for this square.
		// the points are p, and multiples of x = +1, y = i-1 to x = i-1, y = 1
		for j := 0; j < i; j++ {
			// this is the amount of Y that we introduce to the vector.
			v := aoc.Vec2(i-j, j)
			if squareAt(g, p, v) {
				found++
			}
		}
	}
	return found
}

// Implement Solution to Problem 2
func solve2(input string) int {
	g := aoc.CreateFixedByteGridFromString(input, '.')
	_, _, maxx, maxy := g.Bounds()
	count := 0
	aoc.IterateByteGridv(g, func(p aoc.V2, b byte) {
		if b == '#' {
			count += checkRotatedSquareSquaresAt(g, maxx, maxy, p)
		}
	})
	return count
}
