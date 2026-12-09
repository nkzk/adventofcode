package main

import "sort"

func distance(a, b int) int {
	distance := a - b
	if distance <= 0 {
		distance += 6
	}
	return distance
}

func Part2(input []string) int {
	var sum int
	position := 0

	program := []byte(input[0])
	sort.Slice(program, func(i, j int) bool {
		return distance(index[string(program[i])], position) >
			distance(index[string(program[j])], position)
	})

	for _, waypoint := range program {
		destination := index[string(waypoint)]
		sum += distance(destination, position)
		position = destination
	}

	return sum
}
