package main

import (
	"fmt"
	"testing"
)

func TestPart2(t *testing.T) {
	var tcs = []struct {
		input []string
		want  int
	}{
		{
			input: []string{""},
			want:  0,
		},
		{
			input: []string{""},
			want:  0,
		},
		{
			input: []string{""},
			want:  0,
		},
	}

	for i, tc := range tcs {
		t.Run(fmt.Sprintf("part 2_%d", i), func(t *testing.T) {
			got := Part2(tc.input)
			if got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}
}
