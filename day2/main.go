// Advent of Code 2026, Day 2
package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ghonzo/advent2026/common"
)

// Day 2: Fulminating Farmland
// Part 1 answer: 3883
// Part 2 answer: 6367
func main() {
	fmt.Println("Advent of Code 2026, Day 2")
	entries := common.ReadStringsFromFile("input.txt")
	fmt.Printf("Part 1: %d\n", part1(entries[0]))
	fmt.Printf("Part 2: %d\n", part2(entries[0]))
}

func part1(program string) int {
	var charMap = map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	pos := 0
	totalDist := 0
	for _, c := range program {
		step := charMap[c] - pos
		if step <= 0 {
			step += 6
		}
		totalDist += step
		pos = charMap[c]
	}
	return totalDist
}

// This actually worked for the real answer, but not the test cases
func part2_old(program string) int {
	totalDist := 0
	totalDist += strings.Count(program, "r") * 6
	totalDist += strings.Count(program, "o")*6 - 1
	totalDist += strings.Count(program, "y")*6 - 1
	totalDist += strings.Count(program, "g")*6 - 1
	totalDist += strings.Count(program, "b")*6 - 1
	totalDist += strings.Count(program, "v")*6 - 1
	// Now that I look at it, can't this just be len(program) * 6 - 5?
	return totalDist
}

func part2(program string) int {
	// Not the same as part1 -- we want the r's to sort first
	var charMap = map[rune]int{
		'r': 6,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	r := []rune(program)
	slices.SortFunc(r, func(a, b rune) int {
		return charMap[b] - charMap[a]
	})
	return part1(string(r))
}
