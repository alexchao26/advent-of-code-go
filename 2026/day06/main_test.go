package main

import (
	"testing"
)

var example = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`

func Test_part1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name:  "example",
			input: example,
			want:  6,
		},
		{
			name:  "actual",
			input: input,
			want:  770,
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

func Test_part2(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		targetLight  int
		coordMapping map[int][2]int
		want         string
	}{
		{
			name:        "example",
			input:       example,
			targetLight: 7,
			coordMapping: map[int][2]int{
				1: {11, 20},
				2: {10, 22},
				3: {12, 20},
			},
			want: "12,22",
		},
		{
			name:        "actual",
			targetLight: 2026,
			coordMapping: map[int][2]int{
				1: {47, 30},
				2: {29, 59},
				3: {56, 35},
			},
			input: input,
			want:  "45,53",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(tt.input, tt.targetLight, tt.coordMapping); got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}
