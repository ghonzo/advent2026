// Advent of Code 2026, Day 9
package main

import (
	"testing"

	"github.com/ghonzo/advent2026/common"
)

func Test_part1(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		entries []string
		want    int
	}{
		{"example", common.ReadStringsFromFile("testdata/example.txt"), 290521},
		{"example2", common.ReadStringsFromFile("testdata/example2.txt"), 1853455},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part1(tt.entries)
			if got != tt.want {
				t.Errorf("part1() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_part2(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		entries []string
		want    int
	}{
		{"example", common.ReadStringsFromFile("testdata/example.txt"), 662985},
		{"example2", common.ReadStringsFromFile("testdata/example2.txt"), 2663193},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part2(tt.entries)
			if got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}
