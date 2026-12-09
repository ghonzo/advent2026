// Advent of Code 2026, Day 9
package main

import (
	"fmt"

	"github.com/ghonzo/advent2026/common"
)

// Day 9: Peaceful Parlor
// Part 1 answer: 7906715229
// Part 2 answer:
func main() {
	fmt.Println("Advent of Code 2026, Day 9")
	entries := common.ReadStringsFromFile("input.txt")
	fmt.Printf("Part 1: %d\n", part1(entries))
	//fmt.Printf("Part 2: %s\n", part2(entries))
}

type trace struct {
	above, right, below, left bool
	score                     int
}

var traces = map[byte]trace{
	'#': {},
	0:   {},
	'|': {above: true, below: true, score: 2},
	'-': {left: true, right: true, score: 3},
	'F': {below: true, right: true, score: 5},
	'7': {below: true, left: true, score: 7},
	'L': {above: true, right: true, score: 11},
	'J': {above: true, left: true, score: 13},
	'.': {true, true, true, true, 0},
}

func part1(entries []string) int {
	grid := common.ArraysGridFromLines(entries)
	changed := true
	// Keep going until there are no tiles changed
	for changed {
		//fmt.Println(common.RenderGrid(grid, '.'))
		changed = false
		for p := range grid.AllPoints() {
			if grid.Get(p) != '.' {
				continue
			}
			// Collect all the possible connectors it could be
			var possible []byte
			n, _ := grid.CheckedGet(p.Add(common.N))
			e, _ := grid.CheckedGet(p.Add(common.E))
			s, _ := grid.CheckedGet(p.Add(common.S))
			w, _ := grid.CheckedGet(p.Add(common.W))
			// | connects above and below
			if traces[n].below && (e == '.' || !traces[e].left) && traces[s].above && (w == '.' || !traces[w].right) {
				possible = append(possible, '|')
			}
			// - connects above and below
			if (n == '.' || !traces[n].below) && traces[e].left && (s == '.' || !traces[s].above) && traces[w].right {
				possible = append(possible, '-')
			}
			// F connects below and right
			if (n == '.' || !traces[n].below) && traces[e].left && traces[s].above && (w == '.' || !traces[w].right) {
				possible = append(possible, 'F')
			}
			// 7 connects below and left
			if (n == '.' || !traces[n].below) && (e == '.' || !traces[e].left) && traces[s].above && traces[w].right {
				possible = append(possible, '7')
			}
			// L connects above and right
			if traces[n].below && traces[e].left && (s == '.' || !traces[s].above) && (w == '.' || !traces[w].right) {
				possible = append(possible, 'L')
			}
			// J connects above and left
			if traces[n].below && (e == '.' || !traces[e].left) && (s == '.' || !traces[s].above) && traces[w].right {
				possible = append(possible, 'J')
			}
			// If there's only one possibility, then that's it!
			if len(possible) == 1 {
				changed = true
				grid.Set(p, possible[0])
			}
		}
	}
	// Now score it
	return score(grid)
}

func score(g common.Grid) int {
	var sum int
	for p := range g.AllPoints() {
		if b, ok := traces[g.Get(p)]; ok {
			sum += b.score * (1 + p.X()*1000 + p.Y())
		}
	}
	return sum
}

func part2(entries []string) int {
	grid := common.ArraysGridFromLines(entries)
	changed := true
	// Keep going until there are no tiles changed
	for changed {
		//fmt.Println(common.RenderGrid(grid, '.'))
		changed = false
		for p := range grid.AllPoints() {
			if grid.Get(p) != '.' {
				continue
			}
			// Collect all the possible connectors it could be
			var possible []byte
			n, _ := grid.CheckedGet(p.Add(common.N))
			e, _ := grid.CheckedGet(p.Add(common.E))
			s, _ := grid.CheckedGet(p.Add(common.S))
			w, _ := grid.CheckedGet(p.Add(common.W))
			// | connects above and below
			if traces[n].below && (e == '.' || !traces[e].left) && traces[s].above && (w == '.' || !traces[w].right) {
				possible = append(possible, '|')
			}
			// - connects above and below
			if (n == '.' || !traces[n].below) && traces[e].left && (s == '.' || !traces[s].above) && traces[w].right {
				possible = append(possible, '-')
			}
			// F connects below and right
			if (n == '.' || !traces[n].below) && traces[e].left && traces[s].above && (w == '.' || !traces[w].right) {
				possible = append(possible, 'F')
			}
			// 7 connects below and left
			if (n == '.' || !traces[n].below) && (e == '.' || !traces[e].left) && traces[s].above && traces[w].right {
				possible = append(possible, '7')
			}
			// L connects above and right
			if traces[n].below && traces[e].left && (s == '.' || !traces[s].above) && (w == '.' || !traces[w].right) {
				possible = append(possible, 'L')
			}
			// J connects above and left
			if traces[n].below && (e == '.' || !traces[e].left) && (s == '.' || !traces[s].above) && traces[w].right {
				possible = append(possible, 'J')
			}
			// If there's only one possibility, then that's it!
			if len(possible) == 1 {
				changed = true
				grid.Set(p, possible[0])
			}
		}
	}
	// Now score it
	return score(grid)
}
