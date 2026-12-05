// Advent of Code 2026, Day 5
package main

import (
	"fmt"
	"strconv"
	"strings"

	mapset "github.com/deckarep/golang-set/v3"

	"github.com/ghonzo/advent2026/common"
)

// Day 5: Rhythmic Factory
// Part 1 answer: 23815
// Part 2 answer: 38437889
func main() {
	fmt.Println("Advent of Code 2026, Day 5")
	entries := common.ReadStringsFromFile("input.txt")
	fmt.Printf("Part 1: %d\n", part1(entries))
	fmt.Printf("Part 2: %d\n", part2(entries))
}

type Button func(input int) int

func part1(entries []string) int {
	var buttons []Button
	for bStr := range strings.FieldsSeq(entries[0]) {
		buttons = append(buttons, parseButton(bStr))
	}
	answers := mapset.NewThreadUnsafeSet(0)
	addAnswers(0, buttons, answers, 3)
	var sum int
	for answer := range answers.Iter() {
		sum += answer
	}
	return sum
}

func parseButton(bStr string) Button {
	// string first and last char
	s := bStr[1 : len(bStr)-1]
	switch {
	case s[0] == '*':
		return func(input int) int {
			return input * common.Atoi(s[1:])
		}
	case s[0] == '/':
		return func(input int) int {
			return input / common.Atoi(s[1:])
		}
	case s == "oct":
		return func(input int) int {
			return common.Atoi(fmt.Sprintf("%o", input))
		}
	case s == "bksp":
		return func(input int) int {
			return input / 10
		}
	case strings.Contains(s, "->"):
		return func(input int) int {
			return common.Atoi(strings.ReplaceAll(strconv.Itoa(input), s[0:1], s[3:]))
		}
	default:
		return func(input int) int {
			return input*10 + common.Atoi(s)
		}
	}
}

func addAnswers(input int, buttons []Button, answers mapset.Set[int], depth int) {
	for _, button := range buttons {
		answer := button(input)
		answers.Add(answer)
		if depth > 1 {
			addAnswers(answer, buttons, answers, depth-1)
		}
	}
}

func part2(entries []string) int {
	var buttons []Button
	for bStr := range strings.FieldsSeq(entries[0]) {
		buttons = append(buttons, parseButton(bStr))
	}
	answers := mapset.NewThreadUnsafeSet[int]()
	addAllAnswers(0, buttons, answers, mapset.NewThreadUnsafeSet[int]())
	var sum int
	for answer := range answers.Iter() {
		sum += answer
	}
	return sum
}

func addAllAnswers(input int, buttons []Button, answers mapset.Set[int], seen mapset.Set[int]) {
	if seen.Contains(input) {
		return
	}
	seen.Add(input)
	answers.Add(input)
	for _, button := range buttons {
		answer := button(input)
		if len(strconv.Itoa(answer)) < 5 {
			addAllAnswers(answer, buttons, answers, seen)
		}
	}
}
