package main

import (
	"testing"
)

var example = `roygbv`

func Test_part1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name:  "example",
			input: "roygbv",
			want:  11,
		},
		{
			name:  "example",
			input: "vbgyor",
			want:  30,
		},
		{
			name:  "example",
			input: "vvvvvv",
			want:  35,
		},
		{
			name:  "actual",
			input: input,
			want:  3268,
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
		name  string
		input string
		want  int
	}{
		{
			name:  "example",
			input: "vrvbvg",
			want:  33,
		},
		{
			name:  "example",
			input: "groovyyoyo",
			want:  55,
		},
		{
			name:  "example",
			input: "roygbvroygbvroygbv",
			want:  103,
		},
		{
			name:  "actual",
			input: input,
			want:  5575,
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
