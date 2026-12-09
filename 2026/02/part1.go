package main

const path = "roygbv"

var index = map[string]int{
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

func Part1(input []string) int {
	var sum int
	position := 0

	for _, program := range input {
		for _, waypoint := range program {
			sum += distance(index[string(waypoint)], index[string(path[position])])
			position = index[string(waypoint)]
		}
	}

	return sum
}
