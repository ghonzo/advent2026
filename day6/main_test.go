// Advent of Code 2026, Day 6
package main

import (
	"testing"

	"github.com/ghonzo/advent2026/common"
)

func Test_part1(t *testing.T) {
	type args struct {
		entries []string
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{"example", args{common.ReadStringsFromFile("testdata/example.txt")}, 6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part1(tt.args.entries); got != tt.want {
				t.Errorf("part1() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_part2(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		entries   []string
		known     [3]coord
		unknownId int
		want      string
	}{
		{"example", common.ReadStringsFromFile("testdata/example.txt"), [3]coord{{11, 20}, {10, 22}, {12, 20}}, 7, "12,22"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part2(tt.entries, tt.known, tt.unknownId)
			if got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}
