// Advent of Code 2026, Day 4
package main

import (
	"fmt"
	"strings"

	"github.com/ghonzo/advent2026/common"
)

// Day 4: Perilous Pier
// Part 1 answer: 8101
// Part 2 answer: 1628
func main() {
	fmt.Println("Advent of Code 2026, Day 4")
	entries := common.ReadStringsFromFile("input.txt")
	fmt.Printf("Part 1: %d\n", part1(entries))
	fmt.Printf("Part 2: %d\n", part2(entries))
}

func part1(entries []string) int {
	sum := 0
	for _, line := range entries {
		sum += instructions(line)
	}
	return sum
}

func instructions(line string) int {
	// Take care of easy cases first ... all "?" or all "?" and one other character
	minSize := numUniqueCharacters(line)
	if minSize < 2 {
		return 1
	}
	for size := minSize; size < len(line); size++ {
		if matches(line[:size], line) {
			return size
		}
	}
	return len(line)
}

func matches(pattern, line string) bool {
	pl := len(pattern)
	for i := range len(pattern) {
		if !fits(i, pl, line) {
			return false
		}
	}
	return true
}

var colors = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func fits(index, size int, line string) bool {
	r := rune(line[index])
	if r != '?' {
		return fitsRune(r, index, size, line)
	}
	for _, c := range colors {
		if fitsRune(c, index, size, line) {
			return true
		}
	}
	return false
}

func fitsRune(r rune, index, size int, line string) bool {
	for i := index + size; i < len(line); i += size {
		if line[i] != '?' && rune(line[i]) != r {
			return false
		}
	}
	return true
}

func numUniqueCharacters(line string) int {
	seen := make(map[rune]bool)
	for _, r := range line {
		if r != '?' {
			seen[r] = true
		}
	}
	return len(seen)
}

func part2(entries []string) int {
	return instructions(strings.Join(entries, ""))
}
