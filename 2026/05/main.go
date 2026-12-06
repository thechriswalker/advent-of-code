package main

import (
	"bufio"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/thechriswalker/advent-of-code/aoc"
)

func main() {
	aoc.Run(2026, 5, solve1, solve2)
}

type Button interface {
	Apply(display int) int
	String() string
}

type AppendButton struct {
	n int
}

func (b *AppendButton) Apply(display int) int {
	return display*10 + b.n
}

func (b *AppendButton) String() string {
	return fmt.Sprintf("[%d]", b.n)
}

type MultiplyButton struct {
	n int
}

func (b *MultiplyButton) Apply(display int) int {
	return display * b.n
}

func (b *MultiplyButton) String() string {
	return fmt.Sprintf("[*%d]", b.n)
}

type DivideButton struct {
	n int
}

func (b *DivideButton) Apply(display int) int {
	return display / b.n
}

func (b *DivideButton) String() string {
	return fmt.Sprintf("[/%d]", b.n)
}

type ReplaceButton struct {
	old, new       int
	oldStr, newStr string
}

func (b *ReplaceButton) Apply(display int) int {
	str := strconv.Itoa(display)
	if b.oldStr == "" {
		b.oldStr = strconv.Itoa(b.old)
		b.newStr = strconv.Itoa(b.new)
	}
	str = strings.ReplaceAll(str, b.oldStr, b.newStr)
	n, err := strconv.Atoi(str)
	if err != nil {
		panic(err)
	}
	return n
}

func (b *ReplaceButton) String() string {
	return fmt.Sprintf("[%d->%d]", b.old, b.new)
}

type OctalButton struct{}

func (b *OctalButton) Apply(display int) int {
	// convert the int to octal string, then parse as base 10.
	str := strconv.FormatInt(int64(display), 8)
	n, err := strconv.Atoi(str)
	if err != nil {
		panic(err)
	}
	return n
}

func (b *OctalButton) String() string {
	return "[oct]"
}

type BackspaceButton struct{}

func (b *BackspaceButton) Apply(display int) int {
	return display / 10
}

func (b *BackspaceButton) String() string {
	return "[bksp]"
}

func parseButtons(input string) []Button {
	buttons := []Button{}
	scanner := bufio.NewScanner(strings.NewReader(input))
	scanner.Split(bufio.ScanWords)
	for scanner.Scan() {
		word := scanner.Text()
		if word[0] != '[' || word[len(word)-1] != ']' {
			fmt.Printf("invalid word: %q\n", word)
			continue
		}
		button := parseButton(word[1 : len(word)-1])
		buttons = append(buttons, button)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	return buttons
}

func parseButton(input string) Button {
	aoc.Debugf("parsing button: %q", input)
	switch input[0] {
	case '/':
		n, err := strconv.Atoi(input[1:])
		if err != nil {
			panic(err)
		}
		return &DivideButton{n: n}
	case '*':
		n, err := strconv.Atoi(input[1:])
		if err != nil {
			panic(err)
		}
		return &MultiplyButton{n: n}
	case 'o':
		return &OctalButton{}
	case 'b':
		return &BackspaceButton{}
	default:
		if len(input) > 1 {
			// x->y
			x, err := strconv.Atoi(input[:1])
			if err != nil {
				panic(err)
			}
			y, err := strconv.Atoi(input[3:])
			if err != nil {
				panic(err)
			}
			return &ReplaceButton{old: x, new: y}
		}
		n, err := strconv.Atoi(input)
		if err != nil {
			panic(err)
		}
		return &AppendButton{n: n}
	}
}

// Implement Solution to Problem 1
func solve1(input string) int {
	buttons := parseButtons(input)

	aoc.Debugf("buttons: %v", buttons)
	// find the number of unique numbers that can be displayed by pressing up to 3 buttons.
	// so we do depth three search, keeping the set of unique numbers each time.
	total := map[int]bool{}
	curr := map[int]bool{0: true}
	// instead of depth 3, we go here until no new numbers are added.
	for i := 0; i < 3; i++ {
		next := map[int]bool{}
		for _, b := range buttons {
			for d := range curr {
				n := b.Apply(d)
				//aoc.Debugf("applying button: %s to %d = %d", b.String(), d, n)
				if !total[n] {
					next[n] = true
				}
			}
		}
		if len(next) == 0 {
			break
		}
		curr = next
		for n := range curr {
			total[n] = true
		}
	}

	if aoc.IsDebug() {
		s := []int{}
		for n := range total {
			s = append(s, n)
		}
		sort.Ints(s)
		aoc.Debugf("seen: %v", s)
	}

	sum := 0
	for n := range total {
		sum += n
	}

	return sum
}

// Implement Solution to Problem 2
func solve2(input string) int {
	buttons := parseButtons(input)

	aoc.Debugf("buttons: %v", buttons)
	// find the number of unique numbers that can be displayed by pressing up to 3 buttons.
	// so we do depth three search, keeping the set of unique numbers each time.
	total := map[int]bool{}
	curr := map[int]bool{0: true}
	// instead of depth 3, we go here until no new numbers are added.
	for {
		next := map[int]bool{}
		for _, b := range buttons {
			for d := range curr {
				n := b.Apply(d)
				if n >= 10000 {
					// if n > 4 digits, we ignore it.
					continue
				}
				//aoc.Debugf("applying button: %s to %d = %d", b.String(), d, n)
				if !total[n] {
					next[n] = true
				}
			}
		}
		if len(next) == 0 {
			break
		}
		curr = next
		for n := range curr {
			total[n] = true
		}
	}

	if aoc.IsDebug() {
		s := []int{}
		for n := range total {
			s = append(s, n)
		}
		sort.Ints(s)
		aoc.Debugf("seen: %v", s)
	}

	sum := 0
	for n := range total {
		sum += n
	}

	return sum
}
