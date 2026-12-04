package main

import (
	"testing"
)

var example1 = `#...#
.....
.....
.....
#...#`

var example5 = `#.#.#
.....
#.#.#
.....
#.#.#`

var example30 = `#####
#####
#####
#####
#####`

func Test_part1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name:  "example1",
			input: example1,
			want:  1,
		},
		{
			name:  "example5",
			input: example5,
			want:  5,
		},
		{
			name:  "example30",
			input: example30,
			want:  30,
		},
		{
			name:  "actual",
			input: input,
			want:  374,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part1(tt.input); got != tt.want {
				t.Errorf("part1() = %v, want %v", got, tt.want)
			}
		})
	}
}

var examplePart2_1_a = `.#...
....#
.....
#....
...#.`
var examplePart2_1_b = `..#..
.....
#...#
.....
..#..`
var examplePart2_6 = `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`
var examplePart2_196 = `#######
#######
#######
#######
#######
#######
#######`

func Test_part2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name:  "example1",
			input: example1,
			want:  1,
		},
		{
			name:  "examplePart2_1_a",
			input: examplePart2_1_a,
			want:  1,
		},
		{
			name:  "examplePart2_1_b",
			input: examplePart2_1_b,
			want:  1,
		},
		{
			name:  "examplePart2_6",
			input: examplePart2_6,
			want:  6,
		},
		{
			name:  "examplePart2_196",
			input: examplePart2_196,
			want:  196,
		},
		{
			name:  "actual",
			input: input,
			want:  1920,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(tt.input); got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}
