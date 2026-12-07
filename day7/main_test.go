// Advent of Code 2026, Day 7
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
		want    string
	}{
		{"example", common.ReadStringsFromFile("testdata/example.txt"), "10185,13797"},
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
