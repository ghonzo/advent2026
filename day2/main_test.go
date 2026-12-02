// Advent of Code 2026, Day 2
package main

import (
	"testing"
)

func Test_part1(t *testing.T) {
	type args struct {
		program string
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{"example1", args{"obbvb"}, 16},
		{"example2", args{"roygbv"}, 11},
		{"example3", args{"vbgyor"}, 30},
		{"example4", args{"vvvvvv"}, 35},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part1(tt.args.program); got != tt.want {
				t.Errorf("part1() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_part2(t *testing.T) {
	type args struct {
		program string
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{"example1", args{"rybryb"}, 32},
		{"example2", args{"vrvbvg"}, 33},
		{"example3", args{"groovyyoyo"}, 55},
		{"example4", args{"roygbvroygbvroygbv"}, 103},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(tt.args.program); got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}
