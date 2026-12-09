// Advent of Code 2026, Day 9
package main

import (
	"fmt"
	"iter"
	"time"

	mapset "github.com/deckarep/golang-set/v3"

	"github.com/ghonzo/advent2026/common"
)

// Day 9: Peaceful Parlor
// Part 1 answer: 7906715229
// Part 2 answer: 8701865606
func main() {
	fmt.Println("Advent of Code 2026, Day 9")
	entries := common.ReadStringsFromFile("input.txt")
	start := time.Now()
	fmt.Printf("Part 1: %d (%s)\n", part1(entries), time.Since(start))
	start = time.Now()
	fmt.Printf("Part 2: %d (%s)\n", part2(entries), time.Since(start))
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
	partiallyRepair(grid)
	// Now score it
	return score(grid)
}

// Only repair the spaces that are 100% certain
func partiallyRepair(grid common.Grid) {
	changed := true
	// Keep going until there are no tiles changed
	for changed {
		changed = false
		for p := range grid.AllPoints() {
			if grid.Get(p) != '.' {
				continue
			}
			// Collect all the possible connectors it could be
			possible := findPossible(grid, p)
			// If there's only one possibility, then that's it!
			if len(possible) == 1 {
				changed = true
				grid.Set(p, possible[0])
			}
		}
	}
}

func findPossible(grid common.Grid, p common.Point) []byte {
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
	return possible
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
	solve(grid)
	return score(grid)
}

func solve(grid common.Grid) {
	// Some optimizations
	partiallyRepair(grid)
	spacesToFill := grid.Size().X()*grid.Size().Y() - common.Count(grid, '#')
	solveRecur(grid, spacesToFill, common.Point{})
}

func solveRecur(grid common.Grid, spacesToFill int, startingPoint common.Point) bool {
	for p := range pointsFrom(grid, startingPoint) {
		if grid.Get(p) != '.' {
			continue
		}
		// Collect all the possible connectors it could be
		possible := findPossible(grid, p)
		// Go through the possibilities to see if any work
		for _, b := range possible {
			grid.Set(p, b)
			if !closedLoop(grid, p, spacesToFill) && solveRecur(grid, spacesToFill, p) {
				// wow got it
				return true
			}
		}
		// Nope
		grid.Set(p, '.')
		return false
	}
	return true
}

func pointsFrom(g common.Grid, p common.Point) iter.Seq[common.Point] {
	return func(yield func(common.Point) bool) {
		size := g.Size()
		for y := p.Y(); y < size.Y(); y++ {
			var startX int
			if y == p.Y() {
				startX = p.X()
			}
			for x := startX; x < size.X(); x++ {
				if !yield(common.NewPoint(x, y)) {
					return
				}
			}
		}
	}
}

func closedLoop(grid common.Grid, p common.Point, spacesToFill int) bool {
	visited := mapset.NewThreadUnsafeSet(p)
	b := grid.Get(p)
	var dir common.Point
	if traces[b].above {
		dir = common.N
	} else if traces[b].right {
		dir = common.E
	} else {
		dir = common.S
	}
	for {
		p = p.Add(dir)
		b = grid.Get(p)
		if b == '.' {
			return false
		}
		if !visited.Add(p) {
			// See if we have visited every point. If so return false
			return spacesToFill > visited.Cardinality()
		}
		if traces[b].above && dir != common.S {
			dir = common.N
		} else if traces[b].right && dir != common.W {
			dir = common.E
		} else if traces[b].below && dir != common.N {
			dir = common.S
		} else if traces[b].left && dir != common.E {
			dir = common.W
		} else {
			panic("bad place")
		}
	}
}
