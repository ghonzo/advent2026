// Advent of Code 2026, Day 3
package main

import (
	"fmt"

	"github.com/ghonzo/advent2026/common"
)

// Day 3: Foggy Forest
// Part 1 answer: 277
// Part 2 answer: 1103
func main() {
	fmt.Println("Advent of Code 2026, Day 3")
	entries := common.ReadStringsFromFile("input.txt")
	fmt.Printf("Part 1: %d\n", part1(entries))
	fmt.Printf("Part 2: %d\n", part2(entries))
}

func part1(entries []string) int {
	grid := common.ArraysGridFromLines(entries)
	squares := 0
	// Pick a starting point
	for topLeftX := 0; topLeftX < grid.Size().X()-1; topLeftX++ {
		for topLeftY := 0; topLeftY < grid.Size().Y()-1; topLeftY++ {
			topLeft := common.NewPoint(topLeftX, topLeftY)
			if grid.Get(topLeft) == '#' {
				// Now we search out from here
				for size := 1; size < grid.Size().X()-topLeftX && size < grid.Size().Y()-topLeftY; size++ {
					if grid.Get(common.NewPoint(topLeftX+size, topLeftY)) == '#' &&
						grid.Get(common.NewPoint(topLeftX, topLeftY+size)) == '#' &&
						grid.Get(common.NewPoint(topLeftX+size, topLeftY+size)) == '#' {
						squares++
					}
				}
			}
		}
	}
	return squares
}

func part2(entries []string) int {
	grid := common.ArraysGridFromLines(entries)
	squares := 0
	// Pick a starting point
	for topLeftX := 0; topLeftX < grid.Size().X()-1; topLeftX++ {
		for topLeftY := 0; topLeftY < grid.Size().Y()-1; topLeftY++ {
			topLeft := common.NewPoint(topLeftX, topLeftY)
			if grid.Get(topLeft) == '#' {
				// This size loop is sloppy ... we could cut down the search space if we cared
				for size := 1; size < grid.Size().X() && size < grid.Size().Y(); size++ {
					for delta := 0; delta < size; delta++ {
						if get(grid, topLeftX+size-delta, topLeftY+delta) == '#' &&
							get(grid, topLeftX+size-delta*2, topLeftY+size) == '#' &&
							get(grid, topLeftX-delta, topLeftY+size-delta) == '#' {
							squares++
						}
					}
				}
			}
		}
	}
	return squares
}

// Just return 0 if we are out of bounds
func get(grid common.Grid, x, y int) byte {
	v, _ := grid.CheckedGet(common.NewPoint(x, y))
	return v
}
