// Advent of Code 2026, Day 4
package main

import (
	"testing"

	"github.com/ghonzo/advent2026/common"
)

func Test_instructions(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		line string
		want int
	}{
		{"example1", "rgbrgbrgbr", 3},
		{"example2", "?rv", 2},
		{"example3", "o??v???y", 5},
		{"example4", "??bg?v??", 4},
		{"example5", "??b?????", 1},
		{"example6", "???", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := instructions(tt.line)
			if got != tt.want {
				t.Errorf("instructions() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_part2(t *testing.T) {
	type args struct {
		entries []string
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{"example", args{common.ReadStringsFromFile("testdata/example.txt")}, 16},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(tt.args.entries); got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}
