package main

import (
	"sort"

	"github.com/thechriswalker/advent-of-code/aoc"
)

func main() {
	aoc.Run(2026, 1, solve1, solve2)
}

// Implement Solution to Problem 1
func solve1(input string) int {
	kvs := sortedList(input, false)
	return kvs[0].k * kvs[1].k * kvs[2].k
}

type kv struct {
	k int
	v int
}

func sortedList(input string, asc bool) []kv {
	list := aoc.ToIntSlice(input, '\n')
	m := map[int]int{}
	for _, v := range list {
		m[v]++
	}
	kvs := make([]kv, 0, len(m))
	for k, v := range m {
		kvs = append(kvs, kv{k, v})
	}
	if asc {
		sort.Slice(kvs, func(i, j int) bool {
			return kvs[i].v < kvs[j].v
		})
	} else {
		sort.Slice(kvs, func(i, j int) bool {
			return kvs[i].v > kvs[j].v
		})
	}
	return kvs
}

// Implement Solution to Problem 2
func solve2(input string) int {
	// 3 least common numbers.
	kvs := sortedList(input, true)
	return kvs[0].k * kvs[1].k * kvs[2].k
}
