// Advent of Code 2026, Day 8
package main

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/ghonzo/advent2026/common"
)

// Day 8: Word Pass
// Part 1 answer: hfcwjvcpqhvwjpqh
// Part 2 answer: cwjppcvhfcwjhqhf
func main() {
	fmt.Println("Advent of Code 2026, Day 8")
	entries := common.ReadStringsFromFile("input.txt")
	fmt.Printf("Part 1: %s\n", part1(entries))
	fmt.Printf("Part 2: %s\n", part2(entries))
}

func part1(entries []string) string {
	seed := strings.Split(entries[0], ": ")[1]
	start := common.Atoi(strings.Split(entries[1], ": ")[1])
	length := common.Atoi(strings.Split(entries[2], ": ")[1])
	str := []byte(seed)
	for step := 1; len(str) < start+length; step++ {
		str = append(str, str[step-1:step-1+step]...)
		slices.Reverse(str[len(str)-step:])
	}
	return string(str[start-1 : start-1+length])
}

func part2(entries []string) string {
	seed := strings.Split(entries[0], ": ")[1]
	start := common.Atoi(strings.Split(entries[1], ": ")[1])
	length := common.Atoi(strings.Split(entries[2], ": ")[1])
	var sb strings.Builder
	for i := start + 100000000000000; i < start+100000000000000+length; i++ {
		sb.WriteByte(letterInPos(i, seed))
	}
	return sb.String()
}

func letterInPos(i int, s string) byte {
	for i > len(s) {
		offset := i - len(s)
		n := int(math.Round(math.Sqrt(float64(2 * offset))))
		tri := n * (n + 1) / 2
		i = n + tri - offset
	}
	return s[i-1]
}

// We could go back and redo part1 like part2
