package main

import (
	"testing"
)

var example = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func Test_dustyShed(t *testing.T) {
	tests := []struct {
		name  string
		input string
		part  int
		want  int
	}{
		{
			name:  "example",
			part:  1,
			input: example,
			want:  186276,
		},
		{
			name:  "actual",
			part:  1,
			input: input,
			want:  51261734,
		},
		{
			name:  "example part 2",
			part:  2,
			input: example,
			want:  193050,
		},
		{
			name:  "actual part 2",
			part:  2,
			input: input,
			want:  317759715,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := dustyShed(tt.input, tt.part); got != tt.want {
				t.Errorf("dustyShed() = %v, want %v", got, tt.want)
			}
		})
	}
}
