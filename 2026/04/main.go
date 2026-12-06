package main

import (
	"strings"
	"slices"

	"github.com/thechriswalker/advent-of-code/aoc"
)

func main() {
	aoc.Run(2026, 4, solve1, solve2)
}

// Implement Solution to Problem 1
func solve1(input string) int {
	total := 0
	aoc.MapLines(input, func(line string) error {
		 total += minInstructionsForBarcode(strings.TrimSpace(line))
		 return nil
		})
		return total
}

// Implement Solution to Problem 2
func solve2(input string) int {
	barcode := strings.ReplaceAll(input, "\n", "")
	return minInstructionsForBarcode(barcode)
}

func minInstructionsForBarcode(barcode string) int {
	// turn the barcode into a slice of runes.
	barcodeRunes := []rune(barcode)
	uniqueRunes := make(map[rune]bool)
	for _, r := range barcodeRunes {
		if r != '?'{
		uniqueRunes[r] = true
	}}

	if len(uniqueRunes) <= 1 {
		return 1
	}

	unq := make([]rune, 0, len(uniqueRunes))
	for r := range uniqueRunes {
		unq = append(unq, r)
	}

	// the barcode could contain repeating patterns.
	// we need to walk the barcode an see at each step whether it repeats to the end.
	for i := 1; i < len(barcodeRunes); i++ {
		if canRepeat(barcodeRunes, i, unq) {
			return i
		}
	}
	return len(barcode)
}


func canRepeat(barcode []rune, l int, unq []rune) bool {
   pattern := slices.Clone(barcode[:l])
   
   aoc.Debugf("testing pattern: %v against barcode: %v", string(pattern), string(barcode))


   for i := l; i < len(barcode); i++ {
	x := i%l
	aoc.Debugf("testing char: %c against code: %c at pos %d", pattern[x], barcode[i], i)
	if barcode[i] == pattern[x] {
		continue; // we are OK the pattern repeats.
	}
	// pattern has a ?, we could fix that.
	if pattern[x] == '?' {
		// we could replace the ? with the current char to get a match.
		pattern[x] = barcode[i]
		aoc.Debugf("replaced ? with %c at pos %d", barcode[i], x)
		continue;
	}
	if barcode[i] == '?' {
		// that's fine - any char will do.
		continue;
	}
	aoc.Debugf("cannot repeat the pattern. returning false")
	return false; // we cannot repeat the pattern.
   }
	return true;

}