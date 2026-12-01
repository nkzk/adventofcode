package main

import (
	"log"
	"maps"
	"slices"
	"sort"
	"strconv"
)

func Part2(input []string) int {
	counts := map[int]int{}

	for _, line := range input {
		number, err := strconv.Atoi(line)
		if err != nil {
			log.Fatalf("failed to convert %q to int: %v", line, err)
		}

		counts[number] += 1
	}

	numbers := slices.Collect(maps.Keys(counts))
	sort.Slice(numbers, func(i, j int) bool {
		// just flip this 1
		if counts[numbers[i]] < counts[numbers[j]] {
			return true
		}
		return false
	})

	sum := 1
	for _, number := range numbers[:3] {
		sum *= number
	}

	return sum
}
