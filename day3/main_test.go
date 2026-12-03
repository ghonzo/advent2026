// Advent of Code 2026, Day 3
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
		{"example1", args{common.ReadStringsFromFile("testdata/example1.txt")}, 1},
		{"example2", args{common.ReadStringsFromFile("testdata/example2.txt")}, 1},
		{"example3", args{common.ReadStringsFromFile("testdata/example3.txt")}, 1},
		{"example4", args{common.ReadStringsFromFile("testdata/example4.txt")}, 1},
		{"example5", args{common.ReadStringsFromFile("testdata/example5.txt")}, 2},
		{"example6", args{common.ReadStringsFromFile("testdata/example6.txt")}, 2},
		{"example7", args{common.ReadStringsFromFile("testdata/example7.txt")}, 2},
		{"example8", args{common.ReadStringsFromFile("testdata/example8.txt")}, 2},
		{"example9", args{common.ReadStringsFromFile("testdata/example9.txt")}, 5},
		{"example10", args{common.ReadStringsFromFile("testdata/example10.txt")}, 30},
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
	type args struct {
		entries []string
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{"example1", args{common.ReadStringsFromFile("testdata/part2-example1.txt")}, 1},
		{"example2", args{common.ReadStringsFromFile("testdata/part2-example2.txt")}, 1},
		{"example3", args{common.ReadStringsFromFile("testdata/part2-example3.txt")}, 1},
		{"example4", args{common.ReadStringsFromFile("testdata/part2-example4.txt")}, 1},
		{"example5", args{common.ReadStringsFromFile("testdata/part2-example5.txt")}, 6},
		{"example6", args{common.ReadStringsFromFile("testdata/part2-example6.txt")}, 6},
		{"example7", args{common.ReadStringsFromFile("testdata/part2-example7.txt")}, 5},
		{"example8", args{common.ReadStringsFromFile("testdata/part2-example8.txt")}, 196},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(tt.args.entries); got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}
