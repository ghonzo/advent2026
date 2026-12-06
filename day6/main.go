// Advent of Code 2026, Day 6
package main

import (
	"fmt"
	"strings"

	mapset "github.com/deckarep/golang-set/v3"
	"github.com/oleiade/lane/v2"

	"github.com/ghonzo/advent2026/common"
)

// Day 6: Obscured Airfield
// Part 1 answer: 1492
// Part 2 answer: 46,48
func main() {
	fmt.Println("Advent of Code 2026, Day 6")
	entries := common.ReadStringsFromFile("input.txt")
	fmt.Printf("Part 1: %d\n", part1(entries))
	fmt.Printf("Part 2: %s\n", part2(entries, [3]coord{{47, 30}, {29, 59}, {56, 35}}, 2026))
}

type Light struct {
	id        int
	connected mapset.Set[int]
}

func (l *Light) IsEdge() bool {
	return l.connected.Cardinality() < 4
}

func part1(entries []string) int {
	lightMap := make(map[int]*Light)
	for _, line := range entries {
		parts := strings.Split(line, "-")
		leftId := common.Atoi(parts[0])
		leftLight := lightMap[leftId]
		if leftLight == nil {
			leftLight = &Light{id: leftId, connected: mapset.NewThreadUnsafeSet[int]()}
			lightMap[leftId] = leftLight
		}
		for _, rightStr := range strings.Split(parts[1], ",") {
			rightId := common.Atoi(rightStr)
			rightLight := lightMap[rightId]
			leftLight.connected.Add(rightId)
			if rightLight == nil {
				rightLight = &Light{id: rightId, connected: mapset.NewThreadUnsafeSet[int](leftId)}
				lightMap[rightId] = rightLight
			} else {
				rightLight.connected.Add(leftId)
			}
		}
	}
	var maxDistToEdge, maxDistToEdgeId int
	for id, light := range lightMap {
		distToEdge := findDistToEdge(light, lightMap)
		if distToEdge > maxDistToEdge {
			maxDistToEdge = distToEdge
			maxDistToEdgeId = id
		}
	}
	return maxDistToEdgeId
}

func findDistToEdge(light *Light, lightMap map[int]*Light) int {
	if light.IsEdge() {
		return 0
	}
	visited := mapset.NewThreadUnsafeSet[int]()
	pq := lane.NewMinPriorityQueue[*Light, int]()
	pq.Push(light, 0)
	for !pq.Empty() {
		curLight, dist, _ := pq.Pop()
		if curLight.IsEdge() {
			return dist
		}
		visited.Add(curLight.id)
		curLight.connected.Each(func(id int) bool {
			if visited.Add(id) {
				pq.Push(lightMap[id], dist+1)
			}
			return false
		})
	}
	panic("no edge found")
}

type coord struct {
	x, y int
}

func part2(entries []string, known [3]coord, unknownId int) string {
	lightMap := make(map[int]*Light)
	for _, line := range entries {
		parts := strings.Split(line, "-")
		leftId := common.Atoi(parts[0])
		leftLight := lightMap[leftId]
		if leftLight == nil {
			leftLight = &Light{id: leftId, connected: mapset.NewThreadUnsafeSet[int]()}
			lightMap[leftId] = leftLight
		}
		for _, rightStr := range strings.Split(parts[1], ",") {
			rightId := common.Atoi(rightStr)
			rightLight := lightMap[rightId]
			leftLight.connected.Add(rightId)
			if rightLight == nil {
				rightLight = &Light{id: rightId, connected: mapset.NewThreadUnsafeSet[int](leftId)}
				lightMap[rightId] = rightLight
			} else {
				rightLight.connected.Add(leftId)
			}
		}
	}
	type corner struct {
		light       *Light
		knownDist   [3]int
		unknownDist int
	}
	var corners []corner
	// Let's find the corners and the distances to the four points (three known, one we are trying to find)
	for _, light := range lightMap {
		if light.connected.Cardinality() == 2 {
			corners = append(corners, corner{light: light, knownDist: [3]int{
				findDistToPoint(light, lightMap[1], lightMap),
				findDistToPoint(light, lightMap[2], lightMap),
				findDistToPoint(light, lightMap[3], lightMap)},
				unknownDist: findDistToPoint(light, lightMap[unknownId], lightMap)})
		}
	}
	// First we find the side length of our square. The four corner distnaces
	// to any interior point will be 4*side
	var side int
	for _, c := range corners {
		side += c.knownDist[0]
	}
	side /= 4
	// Let's call corner 0 the origin. Find an adjacent corner (either corners[1] or [2])
	var c0, c1 corner
	c0 = corners[0]
	if c0.knownDist[0]+corners[1].knownDist[0] != 2*side {
		c1 = corners[1]
	} else {
		// corners[1] was actually opposite, so use corners[2]
		c1 = corners[2]
	}
	// Now we can convert to coordinates
	var knownCoord [3]coord
	for i := range 3 {
		knownCoord[i] = coord{(side + c0.knownDist[i] - c1.knownDist[i]) / 2, (c0.knownDist[i] + c1.knownDist[i] - side) / 2}
	}
	unknownCoord := coord{(side + c0.unknownDist - c1.unknownDist) / 2, (c0.unknownDist + c1.unknownDist - side) / 2}
	// Finally, there are 8 different ways the grid can be rotated or swapped. Try them until one works
	for _, swap := range []bool{false, true} {
		for _, sx := range []int{1, -1} {
			for _, sy := range []int{1, -1} {
				apply := func(c coord) coord {
					if swap {
						c = coord{c.y, c.x}
					}
					return coord{sx * c.x, sy * c.y}
				}
				shift := coord{known[0].x - apply(knownCoord[0]).x, known[0].y - apply(knownCoord[0]).y}
				toReal := func(c coord) coord {
					a := apply(c)
					return coord{a.x + shift.x, a.y + shift.y}
				}
				// Let's see if it works!
				if toReal(knownCoord[1]) == known[1] && toReal(knownCoord[2]) == known[2] {
					// We found it
					solution := toReal(unknownCoord)
					return fmt.Sprintf("%d,%d", solution.x, solution.y)
				}
			}
		}
	}
	return "unknown"
}

func findDistToPoint(src, dest *Light, lightMap map[int]*Light) int {
	visited := mapset.NewThreadUnsafeSet[int]()
	pq := lane.NewMinPriorityQueue[*Light, int]()
	pq.Push(src, 0)
	for !pq.Empty() {
		curLight, dist, _ := pq.Pop()
		if curLight == dest {
			return dist
		}
		visited.Add(curLight.id)
		curLight.connected.Each(func(id int) bool {
			if visited.Add(id) {
				pq.Push(lightMap[id], dist+1)
			}
			return false
		})
	}
	panic("no path found")
}
