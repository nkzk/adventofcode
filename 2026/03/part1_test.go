package main

import (
	"fmt"
	"testing"
)

func TestPart1(t *testing.T) {
	var tcs = []struct {
		input []string
		want  int
	}{
		{
			input: []string{
				"#####",
				"#####",
				"#####",
				"#####",
				"#####",
			},
			want: 30,
		},
		{
			input: []string{
				"#.#.#",
				".....",
				"#.#.#",
				".....",
				"#.#.#",
			},
			want: 5,
		},
		{
			input: []string{
				"#...#..",
				".......",
				"..#...#",
				".......",
				"#...#..",
				".......",
				"..#...#",
			},
			want: 2,
		},
	}

	for i, tc := range tcs {
		t.Run(fmt.Sprintf("part1_%d", i), func(t *testing.T) {
			got := Part1(tc.input)
			if got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}
}
