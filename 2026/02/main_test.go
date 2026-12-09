package main

import (
	"testing"
)

func Test(t *testing.T) {
	var tcs = []struct {
		input string
		want  int
	}{
		{
			input: "vbgyor",
			want:  30,
		},
		{
			input: "roygbv",
			want:  11,
		},
		{
			input: "vvvvvv",
			want:  35,
		},
	}

	for _, tc := range tcs {
		t.Run("part 1_"+tc.input, func(t *testing.T) {
			got := Part1([]string{tc.input})
			if got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}

		})

	}
	var tcs2 = []struct {
		input string
		want  int
	}{
		{
			input: "vrvbvg",
			want:  33,
		},
		{
			input: "groovyyoyo",
			want:  55,
		},
		{
			input: "roygbvroygbvroygbv",
			want:  103,
		},
	}

	for _, tc := range tcs2 {
		t.Run("part 2_"+tc.input, func(t *testing.T) {
			got := Part2([]string{tc.input})
			if got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}

		})

	}

}
