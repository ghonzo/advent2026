// Advent of Code 2026, Day 7
package main

import (
	"fmt"
	"math"
	"regexp"

	"gonum.org/v1/gonum/mat"

	"github.com/ghonzo/advent2026/common"
)

// Day 7: Lava Flows
// Part 1 answer: 13317,17582
// Part 2 answer: 12080,15922
func main() {
	fmt.Println("Advent of Code 2026, Day 7")
	entries := common.ReadStringsFromFile("input.txt")
	fmt.Printf("Part 1: %s\n", part1(entries))
	fmt.Printf("Part 2: %s\n", part2(entries))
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

func part2(entries []string) string {
	// Ok we're going to treat this as a system of linear equations
	// First, identify all of the locations. We will assign them column numbers next
	locationColumn := make(map[string]int)
	for _, line := range entries {
		if group := atRegex.FindStringSubmatch(line); group != nil {
			locationColumn[group[1]] = 0
		} else if group = deltaRegex.FindStringSubmatch(line); group != nil {
			locationColumn[group[1]] = 0
			locationColumn[group[4]] = 0
		} else if group = betweenRegex.FindStringSubmatch(line); group != nil {
			locationColumn[group[1]] = 0
			locationColumn[group[2]] = 0
			locationColumn[group[3]] = 0
		} else {
			panic(line)
		}
	}
	// Now give each location a unique column
	column := 0
	for k := range locationColumn {
		locationColumn[k] = column
		column++
	}
	// Now run through everything again, adding a row for each equation. We have one
	// system for x-coord, and one for y-coord.
	// ax=b, solving for x, ay=c solving for y
	a := mat.NewDense(len(entries), len(locationColumn), nil)
	b := mat.NewVecDense(len(entries), nil)
	c := mat.NewVecDense(len(entries), nil)
	for row, line := range entries {
		if group := atRegex.FindStringSubmatch(line); group != nil {
			// Just set the location to a constant
			a.Set(row, locationColumn[group[1]], 1)
			b.SetVec(row, float64(common.Atoi(group[2])))
			c.SetVec(row, float64(common.Atoi(group[3])))
		} else if group = deltaRegex.FindStringSubmatch(line); group != nil {
			// group[1] - group[4] = group[2,3]
			a.Set(row, locationColumn[group[1]], 1)
			a.Set(row, locationColumn[group[4]], -1)
			b.SetVec(row, float64(common.Atoi(group[2])))
			c.SetVec(row, float64(common.Atoi(group[3])))
		} else if group = betweenRegex.FindStringSubmatch(line); group != nil {
			// 2*group[1] - group[2] - group[3] = 0
			a.Set(row, locationColumn[group[1]], 2)
			a.Set(row, locationColumn[group[2]], -1)
			a.Set(row, locationColumn[group[3]], -1)
		} else {
			panic(line)
		}
	}
	// Magic time!
	var x, y mat.VecDense
	x.SolveVec(a, b)
	y.SolveVec(a, c)
	return fmt.Sprintf("%d,%d", int(math.Round(x.AtVec(locationColumn["X"]))), int(math.Round(y.AtVec(locationColumn["X"]))))
}

// We could now go back and solve part 1 again using what we did for part 2 ... just swap out "X" for "SHOVEL"
