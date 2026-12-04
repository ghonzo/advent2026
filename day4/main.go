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
	for _, barcode := range entries {
		sum += instructions(barcode)
	}
	return sum
}

// Return the minimum length of instructions to repeat to create the given barcode
func instructions(barcode string) int {
	minLength := numUniqueCharacters(barcode)
	// Take care of degenerate cases first ... all "?" or all "?" and one other character
	if minLength < 2 {
		return 1
	}
	for length := minLength; length < len(barcode); length++ {
		if isValidPattern(barcode[:length], barcode) {
			return length
		}
	}
	return len(barcode)
}

func isValidPattern(pattern, barcode string) bool {
	pl := len(pattern)
	for i := range len(pattern) {
		if !isValidInstruction(i, pl, barcode) {
			return false
		}
	}
	return true
}

var colors = []byte{'r', 'o', 'y', 'g', 'b', 'v'}

func isValidInstruction(index, patternLength int, barcode string) bool {
	b := barcode[index]
	if b != '?' {
		return isValidInstructionChar(b, index, patternLength, barcode)
	}
	for _, c := range colors {
		if isValidInstructionChar(c, index, patternLength, barcode) {
			return true
		}
	}
	return false
}

func isValidInstructionChar(b byte, index, patternLength int, barcode string) bool {
	for i := index + patternLength; i < len(barcode); i += patternLength {
		if barcode[i] != '?' && barcode[i] != b {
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
