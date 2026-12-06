// Advent of Code 2026, Day 6
package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	mapset "github.com/deckarep/golang-set/v3"
	"github.com/oleiade/lane/v2"

	"github.com/ghonzo/advent2026/common"
)

// Day 6: Obscured Airfield
// Part 1 answer: 1492
// Part 2 answer:
func main() {
	fmt.Println("Advent of Code 2026, Day 6")
	entries := common.ReadStringsFromFile("input.txt")
	fmt.Printf("Part 1: %d\n", part1(entries))
	//fmt.Printf("Part 2: %d\n", part2(entries))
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
