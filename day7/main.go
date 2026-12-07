// Advent of Code 2026, Day 7
package main

import (
	"fmt"
	"regexp"

	"github.com/ghonzo/advent2026/common"
)

// Day 7: Lava Flows
// Part 1 answer: 13317,17582
// Part 2 answer:
func main() {
	fmt.Println("Advent of Code 2026, Day 7")
	entries := common.ReadStringsFromFile("input.txt")
	fmt.Printf("Part 1: %s\n", part1(entries))
	//fmt.Printf("Part 2: %s\n", part2(entries))
}

type location func() common.Point

var atRegex = regexp.MustCompile(`(\S+) is at (\d+),(\d+)`)
var deltaRegex = regexp.MustCompile(`(\S+) is \+?(-?\d+),\+?(-?\d+) from (\S+)`)
var betweenRegex = regexp.MustCompile(`(\S+) is between (\S+) and (\S+)`)

func part1(entries []string) string {
	instructionMap := make(map[string]location)
	for _, line := range entries {
		if group := atRegex.FindStringSubmatch(line); group != nil {
			instructionMap[group[1]] = func() common.Point {
				return common.NewPoint(common.Atoi(group[2]), common.Atoi(group[3]))
			}
		} else if group = deltaRegex.FindStringSubmatch(line); group != nil {
			instructionMap[group[1]] = func() common.Point {
				return instructionMap[group[4]]().Add(common.NewPoint(common.Atoi(group[2]), common.Atoi(group[3])))
			}
		} else if group = betweenRegex.FindStringSubmatch(line); group != nil {
			instructionMap[group[1]] = func() common.Point {
				p1 := instructionMap[group[2]]()
				p2 := instructionMap[group[3]]()
				return common.NewPoint((p1.X()+p2.X())/2, (p1.Y()+p2.Y())/2)
			}
		} else {
			panic(line)
		}
	}
	p := instructionMap["SHOVEL"]()
	return fmt.Sprintf("%d,%d", p.X(), p.Y())
}
