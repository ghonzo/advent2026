// Advent of Code 2026, Day 1
package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"github.com/ghonzo/advent2026/common"
)

// Day 1: Dusty Shed
// Part 1 answer: 64195560
// Part 2 answer: 294123312
func main() {
	fmt.Println("Advent of Code 2026, Day 1")
	entries := common.ReadStringsFromFile("input.txt")
	fmt.Printf("Part 1: %d\n", part1(entries))
	fmt.Printf("Part 2: %d\n", part2(entries))
}

func part1(entries []string) int {
	countMap := make(map[int]int)
	for _, line := range entries {
		id := common.Atoi(line)
		countMap[id]++
	}
	keys := slices.Collect(maps.Keys(countMap))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(countMap[b], countMap[a])
	})
	return keys[0] * keys[1] * keys[2]
}

func part2(entries []string) int {
	countMap := make(map[int]int)
	for _, line := range entries {
		id := common.Atoi(line)
		countMap[id]++
	}
	keys := slices.Collect(maps.Keys(countMap))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(countMap[a], countMap[b])
	})
	return keys[0] * keys[1] * keys[2]
}
